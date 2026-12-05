package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"math/big"
	"slices"
	"strings"
	"time"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"

	"github.com/google/uuid"
	"github.com/rivo/uniseg"
)

func (s *Service) StartSync(ctx context.Context, actor, id string, incremental bool) error {
	if s.YT.Key == "" {
		return model.Fail(503, "youtubeConfig")
	}
	var previous repo.Giveaway
	started := s.seconds()
	err := s.db.Atomic(ctx, func(q repo.Queries) error {
		e, err := q.Giveaway(ctx, id)
		if err != nil {
			return missing(err)
		}
		if e.Stage != "open" || e.SyncState == "running" {
			return model.Fail(409, "stage")
		}
		previous = e
		_, err = q.SetSync(ctx, repo.SetSyncParams{ID: id, SyncState: "running", SyncAt: started, VideoTitle: e.VideoTitle, VideoImage: e.VideoImage})
		if err != nil {
			return err
		}
		return audit(ctx, q, actor, "sync.start", id, started)
	})
	if err != nil {
		return err
	}
	s.wg.Go(func() {
		job, stop := context.WithTimeout(s.ctx, 25*time.Minute)
		defer stop()
		err := s.syncComments(job, actor, previous, started, incremental)
		if err == nil {
			return
		}
		var business *model.Error
		key := "internal"
		if errors.As(err, &business) {
			key = business.Key
		} else if job.Err() != nil {
			key = "syncInterrupted"
		} else {
			slog.Error("comment sync failed", "giveaway", id, "error", err)
		}
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if failure := s.db.Atomic(cleanup, func(q repo.Queries) error {
			current, err := q.Giveaway(cleanup, id)
			if err != nil {
				return err
			}
			if current.SyncState != "running" || current.SyncAt != started {
				return nil
			}
			_, err = q.SetSync(cleanup, repo.SetSyncParams{ID: id, SyncState: "failed", SyncError: key, SyncAt: started,
				SyncCount: current.SyncCount, VideoTitle: previous.VideoTitle, VideoImage: previous.VideoImage})
			if err != nil {
				return err
			}
			return audit(cleanup, q, actor, "sync.failed", id, s.seconds())
		}); failure != nil {
			slog.Error("could not save comment sync status", "giveaway", id, "error", failure)
		}
	})
	return nil
}

func (s *Service) syncComments(ctx context.Context, actor string, e repo.Giveaway, started int64, incremental bool) error {
	var rules model.Rules
	if err := json.Unmarshal([]byte(e.Config), &rules); err != nil {
		return err
	}
	video, err := s.YT.Video(ctx, e.VideoID)
	if err != nil {
		return err
	}
	collected := map[string]repo.AddCommentParams{}
	var since time.Time
	if incremental && !rules.Replies && e.SyncState == "success" && started < e.EndsAt && e.SyncAt > s.now().Add(-retention).Unix() {
		since = time.Unix(e.SyncAt, 0).Add(-time.Hour)
		existing, err := s.db.PreviewComments(ctx, repo.PreviewCommentsParams{GiveawayID: e.ID, Pattern: "%", MaxItems: 250001})
		if err != nil {
			return err
		}
		for _, row := range existing {
			if row.PublishedAt >= since.Unix() || row.RecordedAt <= s.now().Add(-retention).Unix() {
				continue
			}
			reason := row.Exclusion
			if reason == "duplicate" || reason == "history" {
				reason = ""
			}
			collected[row.CommentID] = repo.AddCommentParams{GiveawayID: e.ID, CommentID: row.CommentID,
				Author: row.Author, ChannelHash: row.ChannelHash, Body: row.Body, PublishedAt: row.PublishedAt,
				UpdatedAt: row.UpdatedAt, RecordedAt: row.RecordedAt, Exclusion: reason}
		}
	}
	excluded := map[string]bool{}
	for _, channel := range rules.ExcludedChannels {
		excluded[channel] = true
	}
	var scanned int64
	err = s.YT.Comments(ctx, e.VideoID, rules.Replies, since, func(c YouTubeComment) error {
		scanned++
		if scanned%50 == 0 {
			if err := s.db.UpdateSyncCount(ctx, repo.UpdateSyncCountParams{ID: e.ID, SyncCount: scanned}); err != nil {
				return err
			}
		}
		if c.ID == "" {
			return nil
		}
		reason := ""
		switch {
		case c.Channel == "":
			reason = "unknown"
		case c.Published.Unix() < e.StartsAt || c.Published.Unix() >= e.EndsAt:
			reason = "time"
		case rules.ExcludeOwner && c.Channel == video.Channel:
			reason = "owner"
		case excluded[c.Channel]:
			reason = "excluded"
		case rules.Keyword != "" && !strings.Contains(strings.ToLower(c.Text), strings.ToLower(rules.Keyword)):
			reason = "keyword"
		}
		collected[c.ID] = repo.AddCommentParams{GiveawayID: e.ID, CommentID: c.ID, Author: c.Author,
			ChannelHash: s.fingerprint("channel", c.Channel), Body: c.Text, PublishedAt: c.Published.Unix(),
			UpdatedAt: c.Updated.Unix(), RecordedAt: started, Exclusion: reason}
		return nil
	})
	if err != nil {
		return err
	}
	historical := map[string]bool{}
	if rules.History {
		list, err := s.db.AllWinners(ctx)
		if err != nil {
			return err
		}
		for _, w := range list {
			if w.GiveawayID == e.ID ||
				(rules.HistoryEvent != "" && w.GiveawayID != rules.HistoryEvent) ||
				w.DrawnAt < rules.HistoryFrom || (rules.HistoryTo > 0 && w.DrawnAt >= rules.HistoryTo) {
				continue
			}
			historical[w.ChannelHash] = true
		}
	}
	ids := make([]string, 0, len(collected))
	for id := range collected {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b string) int {
		left, right := collected[a].PublishedAt, collected[b].PublishedAt
		if left < right {
			return -1
		}
		if left > right {
			return 1
		}
		return strings.Compare(a, b)
	})
	eligible := map[string]bool{}
	return s.db.Atomic(ctx, func(q repo.Queries) error {
		clear(eligible)
		var retained int64
		current, err := q.Giveaway(ctx, e.ID)
		if err != nil {
			return err
		}
		if current.Stage != "open" || current.SyncState != "running" || current.SyncAt != started {
			return model.Fail(409, "stage")
		}
		if err := q.DeleteComments(ctx, e.ID); err != nil {
			return err
		}
		for _, id := range ids {
			row := collected[id]
			retained++
			if row.Exclusion == "" {
				switch {
				case historical[row.ChannelHash]:
					row.Exclusion = "history"
				case eligible[row.ChannelHash]:
					row.Exclusion = "duplicate"
				default:
					eligible[row.ChannelHash] = true
				}
			}
			if err := q.AddComment(ctx, row); err != nil {
				return err
			}
		}
		_, err = q.SetSync(ctx, repo.SetSyncParams{ID: e.ID, SyncState: "success", SyncAt: started, SyncCount: retained,
			EligibleCount: int64(len(eligible)), VideoTitle: video.Title, VideoImage: video.Image})
		if err != nil {
			return err
		}
		return audit(ctx, q, actor, "sync.success", e.ID, s.seconds())
	})
}

func (s *Service) Comments(ctx context.Context, id, search string, page int64) ([]model.Comment, error) {
	if page < 1 || page > 100000 || len(search) > 300 {
		return nil, model.Fail(400, "invalid")
	}
	rows, err := s.db.PreviewComments(ctx, repo.PreviewCommentsParams{GiveawayID: id, Pattern: "%" + strings.ToLower(search) + "%", MaxItems: 51, SkipItems: (page - 1) * 50})
	out := make([]model.Comment, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.Comment{ID: row.CommentID, Author: row.Author, Body: row.Body, PublishedAt: row.PublishedAt, Exclusion: row.Exclusion})
	}
	return out, err
}

func Mask(name string) string {
	graphemes := uniseg.NewGraphemes(strings.TrimSpace(name))
	parts := []string{}
	for graphemes.Next() {
		parts = append(parts, graphemes.Str())
	}
	switch len(parts) {
	case 0, 1:
		return "*"
	case 2:
		return parts[0] + "*"
	case 3:
		return parts[0] + "*" + parts[2]
	case 4:
		return parts[0] + "**" + parts[3]
	default:
		return parts[0] + parts[1] + "****" + parts[len(parts)-2] + parts[len(parts)-1]
	}
}

func sample(pool []repo.Comment, count int64) ([]repo.Comment, error) {
	if count > int64(len(pool)) {
		return nil, model.Fail(409, "noCandidates")
	}
	for i := range int(count) {
		offset, err := rand.Int(rand.Reader, big.NewInt(int64(len(pool)-i)))
		if err != nil {
			return nil, err
		}
		j := i + int(offset.Int64())
		pool[i], pool[j] = pool[j], pool[i]
	}
	return pool[:count], nil
}

func (s *Service) ExecuteDraw(ctx context.Context, actor, id string) error {
	return s.db.Atomic(ctx, func(q repo.Queries) error {
		e, err := q.Giveaway(ctx, id)
		if err != nil {
			return missing(err)
		}
		now := s.seconds()
		if e.Stage == "drawn" || e.Stage == "published" {
			return nil
		}
		if eventStatus(e, now) != "ended" || (e.DrawAt > 0 && now < e.DrawAt) || (e.ClaimBy > 0 && now >= e.ClaimBy) {
			return model.Fail(409, "stage")
		}
		if e.SyncState != "success" || e.SyncAt < e.EndsAt || e.SyncAt <= s.now().Add(-retention).Unix() {
			return model.Fail(409, "needsSync")
		}
		awards, err := q.Awards(ctx)
		if err != nil {
			return err
		}
		pool, err := q.Candidates(ctx, id)
		if err != nil {
			return err
		}
		var rules model.Rules
		if err := json.Unmarshal([]byte(e.Config), &rules); err != nil {
			return err
		}
		count := int64(0)
		required := map[string]int64{}
		selected := gatherAwards(awards)[id]
		for _, award := range selected {
			if !award.Enabled || (award.Expiry > 0 && award.Expiry <= max(e.ClaimBy, now)) {
				return model.Fail(409, "invalidPrize")
			}
			if award.Kind == "code" {
				required[award.PrizeID] += award.Quantity
			}
			count += award.Quantity
		}
		if count == 0 || (!rules.Multiple && count > int64(len(pool))) {
			return model.Fail(409, "noCandidates")
		}
		for prize, n := range required {
			if _, err := stock(ctx, q, prize, n, max(e.ClaimBy, now)); err != nil {
				return err
			}
		}
		digest := sha256.New()
		for _, row := range pool {
			digest.Write([]byte(row.ChannelHash + "\n"))
		}
		if err := setStage(ctx, q, id, "open", "drawn", now); err != nil {
			return err
		}
		if err := q.AddDraw(ctx, repo.AddDrawParams{GiveawayID: id, Actor: actor, CreatedAt: now, Candidates: int64(len(pool)),
			PoolDigest: hex.EncodeToString(digest.Sum(nil))}); err != nil {
			return err
		}
		position := int64(0)
		for _, award := range selected {
			eligible := pool
			if rules.Multiple {
				eligible = slices.Clone(pool)
			}
			chosen, err := sample(eligible, award.Quantity)
			if err != nil {
				return err
			}
			for _, person := range chosen {
				if err := q.AddWinner(ctx, repo.AddWinnerParams{ID: uuid.NewString(), GiveawayID: id, AwardID: award.ID, PrizeID: award.PrizeID,
					AwardName: award.Name, PrizeName: award.PrizeName, PrizeImage: award.PrizeImage, Kind: award.Kind,
					Instructions: award.Instructions, PrizeExpiry: award.Expiry, Secret: award.Secret, ChannelHash: person.ChannelHash,
					Author: person.Author, MaskedName: Mask(person.Author), CommentID: person.CommentID,
					CommentBody: person.Body, CommentPublishedAt: person.PublishedAt, Position: position, DrawnAt: now}); err != nil {
					return err
				}
				position++
			}
			if !rules.Multiple {
				pool = pool[award.Quantity:]
			}
		}
		return audit(ctx, q, actor, "draw.execute", id, now)
	})
}

func (s *Service) PublishResults(ctx context.Context, actor, id string) error {
	return s.db.Atomic(ctx, func(q repo.Queries) error {
		e, err := q.Giveaway(ctx, id)
		if err != nil {
			return missing(err)
		}
		if e.Stage == "published" {
			return nil
		}
		now := s.seconds()
		if e.Stage != "drawn" || (e.ClaimBy > 0 && now >= e.ClaimBy) {
			return model.Fail(409, "stage")
		}
		winners, err := q.GiveawayWinners(ctx, id)
		if err != nil {
			return err
		}
		byPrize := map[string][]string{}
		for _, w := range winners {
			if w.PrizeExpiry > 0 && w.PrizeExpiry <= now {
				return model.Fail(409, "expired")
			}
			if w.Kind == "code" {
				byPrize[w.PrizeID] = append(byPrize[w.PrizeID], w.ID)
			}
		}
		prizes := make([]string, 0, len(byPrize))
		for key := range byPrize {
			prizes = append(prizes, key)
		}
		slices.Sort(prizes)
		for _, prize := range prizes {
			ids, err := stock(ctx, q, prize, int64(len(byPrize[prize])), max(e.ClaimBy, now))
			if err != nil {
				return err
			}
			for i, winner := range byPrize[prize] {
				if err := reserve(ctx, q, ids[i], winner); err != nil {
					return err
				}
			}
		}
		if err := setStage(ctx, q, id, "drawn", "published", now); err != nil {
			return err
		}
		return audit(ctx, q, actor, "draw.publish", id, now)
	})
}

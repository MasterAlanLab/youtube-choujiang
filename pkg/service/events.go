package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"

	"github.com/google/uuid"
)

var slugFormat = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func eventStatus(e repo.Giveaway, now int64) string {
	switch e.Stage {
	case "open":
		if now < e.StartsAt {
			return "scheduled"
		}
		if now < e.EndsAt {
			return "active"
		}
		return "ended"
	case "published":
		if e.ClaimBy > 0 && now >= e.ClaimBy {
			return "completed"
		}
	}
	return e.Stage
}

func event(row repo.Giveaway, awards []repo.AwardsRow, now int64) model.Event {
	out := model.Event{
		Slug: row.Slug, Title: row.Title, Organizer: row.Organizer, Cover: row.Cover, Summary: row.Summary,
		Description: row.Description, Rules: row.Rules, Video: row.VideoID, VideoTitle: row.VideoTitle, VideoImage: row.VideoImage,
		Zone: row.Timezone, Start: row.StartsAt, End: row.EndsAt, DrawAt: row.DrawAt, ClaimBy: row.ClaimBy, Now: now,
		Status: eventStatus(row, now), Awards: []model.Award{},
	}
	for _, award := range awards {
		out.Awards = append(out.Awards, model.Award{Name: award.Name, Prize: award.Prize, Quantity: award.Quantity})
		out.Slots += award.Quantity
	}
	return out
}

func gatherAwards(rows []repo.AwardsRow) map[string][]repo.AwardsRow {
	group := map[string][]repo.AwardsRow{}
	for _, row := range rows {
		group[row.GiveawayID] = append(group[row.GiveawayID], row)
	}
	return group
}

func (s *Service) SaveEvent(ctx context.Context, actor, id string, input model.EventInput) (string, error) {
	input.Slug = strings.TrimSpace(input.Slug)
	input.Title = strings.TrimSpace(input.Title)
	input.Organizer = strings.TrimSpace(input.Organizer)
	if input.Organizer == "" {
		input.Organizer = s.Config.Operator
	}
	if input.Title == "" || len(input.Title) > 240 || len(input.Slug) > 100 || !slugFormat.MatchString(input.Slug) ||
		!safeURL(input.Cover) || len(input.Awards) == 0 || len(input.Awards) > 30 {
		return "", model.Fail(400, "invalid")
	}
	video, err := VideoID(input.Video)
	if err != nil {
		return "", err
	}
	if input.Zone == "" {
		input.Zone = "Asia/Shanghai"
	}
	if _, err := time.LoadLocation(input.Zone); err != nil || input.Zone == "Local" {
		return "", model.Fail(400, "badDates")
	}
	if input.Start <= 0 || input.End <= input.Start || (input.DrawAt != 0 && input.DrawAt < input.End) ||
		(input.ClaimBy != 0 && input.ClaimBy <= max(input.DrawAt, input.End)) ||
		input.Config.HistoryFrom < 0 || input.Config.HistoryTo < 0 ||
		(input.Config.HistoryTo > 0 && input.Config.HistoryTo <= input.Config.HistoryFrom) {
		return "", model.Fail(400, "badDates")
	}
	if len(input.Config.ExcludedChannels) > 500 {
		return "", model.Fail(400, "invalid")
	}
	for _, channel := range input.Config.ExcludedChannels {
		if !channelID.MatchString(channel) {
			return "", model.Fail(400, "invalid")
		}
	}
	var count int64
	for i, award := range input.Awards {
		award.Name = strings.TrimSpace(award.Name)
		award.Prize = strings.TrimSpace(award.Prize)
		if award.Quantity <= 0 || award.Quantity > 500 || award.Name == "" || len(award.Name) > 200 ||
			award.Prize == "" || len(award.Prize) > 500 {
			return "", model.Fail(400, "invalid")
		}
		input.Awards[i] = award
		count += award.Quantity
	}
	if count > 500 {
		return "", model.Fail(400, "invalid")
	}
	settings, err := json.Marshal(input.Config)
	if err != nil {
		return "", err
	}
	creating := id == ""
	if creating {
		id = uuid.NewString()
	}
	now := s.seconds()
	err = s.db.Atomic(ctx, func(q repo.Queries) error {
		var err error
		if creating {
			err = q.CreateGiveaway(ctx, repo.CreateGiveawayParams{ID: id, Slug: input.Slug, Title: input.Title, Organizer: input.Organizer,
				Cover: input.Cover, Summary: input.Summary, Description: input.Description, Rules: input.Rules, VideoID: video,
				Timezone: input.Zone, StartsAt: input.Start, EndsAt: input.End, DrawAt: input.DrawAt, ClaimBy: input.ClaimBy,
				Config: string(settings), Visible: input.Visible, CreatedAt: now, UpdatedAt: now})
		} else {
			var n int64
			n, err = q.UpdateGiveaway(ctx, repo.UpdateGiveawayParams{ID: id, Slug: input.Slug, Title: input.Title, Organizer: input.Organizer,
				Cover: input.Cover, Summary: input.Summary, Description: input.Description, Rules: input.Rules, VideoID: video,
				Timezone: input.Zone, StartsAt: input.Start, EndsAt: input.End, DrawAt: input.DrawAt, ClaimBy: input.ClaimBy,
				Config: string(settings), Visible: input.Visible, UpdatedAt: now})
			if err == nil && n == 0 {
				return model.Fail(409, "stage")
			}
		}
		if err != nil {
			return duplicate(err)
		}
		if err := q.RemoveAwards(ctx, id); err != nil {
			return err
		}
		for i, award := range input.Awards {
			if err := q.AddAward(ctx, repo.AddAwardParams{ID: uuid.NewString(), GiveawayID: id, Name: award.Name, Prize: award.Prize,
				Quantity: award.Quantity, Position: int64(i)}); err != nil {
				return err
			}
		}
		action := "event.update"
		if creating {
			action = "event.create"
		}
		return audit(ctx, q, actor, action, id, now)
	})
	return id, err
}

func (s *Service) PublicEvents(ctx context.Context) ([]model.Event, error) {
	rows, err := s.db.PublicGiveaways(ctx)
	if err != nil {
		return nil, err
	}
	awards, err := s.db.Awards(ctx)
	if err != nil {
		return nil, err
	}
	group := gatherAwards(awards)
	out := make([]model.Event, 0, len(rows))
	now := s.seconds()
	for _, row := range rows {
		out = append(out, event(row, group[row.ID], now))
	}
	return out, nil
}

func (s *Service) PublicEvent(ctx context.Context, slug string) (model.Event, error) {
	row, err := s.db.PublicGiveaway(ctx, slug)
	if err != nil {
		return model.Event{}, missing(err)
	}
	awards, err := s.db.Awards(ctx)
	if err != nil {
		return model.Event{}, err
	}
	now := s.seconds()
	out := event(row, gatherAwards(awards)[row.ID], now)
	if row.Stage == "published" {
		winners, err := s.db.GiveawayWinners(ctx, row.ID)
		if err != nil {
			return model.Event{}, err
		}
		for _, winner := range winners {
			out.Winners = append(out.Winners, publicWinner(winner))
		}
	}
	return out, nil
}

// PublicResults lists public giveaways whose results are published, together
// with their winners and winning comments, for the public winners page.
func (s *Service) PublicResults(ctx context.Context) ([]model.Event, error) {
	rows, err := s.db.PublicGiveaways(ctx)
	if err != nil {
		return nil, err
	}
	awards, err := s.db.Awards(ctx)
	if err != nil {
		return nil, err
	}
	winners, err := s.db.AllWinners(ctx)
	if err != nil {
		return nil, err
	}
	byEvent := map[string][]repo.Winner{}
	for _, w := range winners {
		byEvent[w.GiveawayID] = append(byEvent[w.GiveawayID], w)
	}
	group := gatherAwards(awards)
	now := s.seconds()
	out := []model.Event{}
	for _, row := range rows {
		if row.Stage != "published" {
			continue
		}
		result := event(row, group[row.ID], now)
		for _, w := range byEvent[row.ID] {
			result.Winners = append(result.Winners, publicWinner(w))
		}
		out = append(out, result)
	}
	return out, nil
}

func adminEvent(row repo.Giveaway, awards []repo.AwardsRow, now int64) (model.AdminEvent, error) {
	out := model.AdminEvent{Event: event(row, awards, now), Visible: row.Visible, SyncState: row.SyncState, SyncError: row.SyncError,
		SyncAt: row.SyncAt, SyncCount: row.SyncCount, Eligible: row.EligibleCount}
	out.ID = row.ID
	err := json.Unmarshal([]byte(row.Config), &out.Config)
	return out, err
}

func (s *Service) AdminEvents(ctx context.Context) ([]model.AdminEvent, error) {
	rows, err := s.db.Giveaways(ctx)
	if err != nil {
		return nil, err
	}
	awards, err := s.db.Awards(ctx)
	if err != nil {
		return nil, err
	}
	group := gatherAwards(awards)
	out := make([]model.AdminEvent, 0, len(rows))
	now := s.seconds()
	for _, row := range rows {
		data, err := adminEvent(row, group[row.ID], now)
		if err != nil {
			return nil, err
		}
		out = append(out, data)
	}
	return out, nil
}

func (s *Service) AdminEvent(ctx context.Context, id string) (model.AdminEvent, error) {
	row, err := s.db.Giveaway(ctx, id)
	if err != nil {
		return model.AdminEvent{}, missing(err)
	}
	awards, err := s.db.Awards(ctx)
	if err != nil {
		return model.AdminEvent{}, err
	}
	out, err := adminEvent(row, gatherAwards(awards)[id], s.seconds())
	if err != nil {
		return out, err
	}
	draw, err := s.db.Draw(ctx, id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return out, err
	}
	out.Digest = draw.PoolDigest
	return out, nil
}

func setStage(ctx context.Context, q repo.Queries, id, before, after string, now int64) error {
	n, err := q.SetStage(ctx, repo.SetStageParams{ID: id, Previous: before, Stage: after, UpdatedAt: now})
	if err != nil {
		return err
	}
	if n == 0 {
		return model.Fail(409, "stage")
	}
	return nil
}

func (s *Service) PublishEvent(ctx context.Context, actor, id string) error {
	e, err := s.db.Giveaway(ctx, id)
	if err != nil {
		return missing(err)
	}
	if e.Stage == "open" {
		return nil
	}
	if e.Stage != "draft" {
		return model.Fail(409, "stage")
	}
	var video Video
	if s.YT.Key != "" {
		video, err = s.YT.Video(ctx, e.VideoID)
		if err != nil {
			return err
		}
	}
	return s.db.Atomic(ctx, func(q repo.Queries) error {
		now := s.seconds()
		current, err := q.Giveaway(ctx, id)
		if err != nil {
			return missing(err)
		}
		if current.Stage == "open" {
			return nil
		}
		if current.VideoID != e.VideoID {
			return model.Fail(409, "stage")
		}
		if err := setStage(ctx, q, id, "draft", "open", now); err != nil {
			return err
		}
		if video.Title != "" {
			_, err := q.SetSync(ctx, repo.SetSyncParams{ID: id, VideoTitle: video.Title, VideoImage: video.Image})
			if err != nil {
				return err
			}
		}
		return audit(ctx, q, actor, "event.publish", id, now)
	})
}

func (s *Service) CancelEvent(ctx context.Context, actor, id string) error {
	return s.db.Atomic(ctx, func(q repo.Queries) error {
		row, err := q.Giveaway(ctx, id)
		if err != nil {
			return missing(err)
		}
		if row.Stage == "cancelled" {
			return nil
		}
		if row.Stage != "draft" && row.Stage != "open" {
			return model.Fail(409, "stage")
		}
		if err := setStage(ctx, q, id, row.Stage, "cancelled", s.seconds()); err != nil {
			return err
		}
		return audit(ctx, q, actor, "event.cancel", id, s.seconds())
	})
}

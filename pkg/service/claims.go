package service

import (
	"context"
	"database/sql"
	"net/url"
	"slices"
	"strings"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"
)

func publicWinner(w repo.Winner, e repo.Giveaway, now int64) model.PublicWinner {
	status := "unclaimed"
	switch {
	case w.Kind == "manual" && w.FulfilledAt != 0:
		status = "fulfilled"
	case w.Kind == "manual" && w.ClaimedAt != 0:
		status = "processing"
	case w.ClaimedAt != 0:
		status = "claimed"
	case (e.ClaimBy != 0 && e.ClaimBy <= now) || (w.PrizeExpiry != 0 && w.PrizeExpiry <= now):
		status = "expired"
	}
	return model.PublicWinner{Name: w.MaskedName, Award: w.AwardName, Prize: w.PrizeName, DrawnAt: w.DrawnAt, Status: status,
		Comment: w.CommentBody, CommentPublishedAt: w.CommentPublishedAt}
}

func (s *Service) Wins(ctx context.Context, identity []string, admin bool) ([]model.Win, error) {
	winners, err := s.db.AllWinners(ctx)
	if err != nil {
		return nil, err
	}
	events, err := s.db.Giveaways(ctx)
	if err != nil {
		return nil, err
	}
	index := map[string]repo.Giveaway{}
	for _, event := range events {
		index[event.ID] = event
	}
	out := []model.Win{}
	now := s.seconds()
	for _, w := range winners {
		e, ok := index[w.GiveawayID]
		if !ok || (!admin && (e.Stage != "published" || !slices.Contains(identity, w.ChannelHash))) {
			continue
		}
		result := model.Win{PublicWinner: publicWinner(w, e, now), ID: w.ID, Slug: e.Slug, Event: e.Title, Kind: w.Kind, Zone: e.Timezone,
			Image: w.PrizeImage, ClaimBy: e.ClaimBy, ClaimedAt: w.ClaimedAt}
		if admin {
			result.EventID = e.ID
			if w.Author != "" {
				result.Name = w.Author
			}
			if w.CommentID != "" {
				params := url.Values{"v": {e.VideoID}, "lc": {w.CommentID}}
				result.CommentURL = "https://www.youtube.com/watch?" + params.Encode()
			}
			result.NotifiedAt = w.NotifiedAt
			if e.Stage == "drawn" {
				result.Status = "unpublished"
			}
		}
		out = append(out, result)
	}
	return out, nil
}

func (s *Service) Claim(ctx context.Context, identity []string, id, contact string, mutate bool) (model.Content, error) {
	var result model.Content
	err := s.db.Atomic(ctx, func(q repo.Queries) error {
		w, err := q.Winner(ctx, id)
		if err != nil {
			return missing(err)
		}
		if !slices.Contains(identity, w.ChannelHash) {
			return model.Fail(404, "notFound")
		}
		e, err := q.Giveaway(ctx, w.GiveawayID)
		if err != nil {
			return missing(err)
		}
		if e.Stage != "published" {
			return model.Fail(409, "stage")
		}
		now := s.seconds()
		if w.ClaimedAt == 0 {
			if !mutate {
				return model.Fail(409, "stage")
			}
			if (e.ClaimBy != 0 && now >= e.ClaimBy) || (w.PrizeExpiry != 0 && now >= w.PrizeExpiry) {
				return model.Fail(410, "expired")
			}
		} else if w.ClaimedAt <= s.now().Add(-retention).Unix() {
			return model.Fail(410, "noContent")
		}
		result = model.Content{Kind: w.Kind, Instructions: w.Instructions, Expiry: w.PrizeExpiry}
		secret := w.Secret
		if w.Kind == "code" {
			item, err := q.WinnerInventory(ctx, sql.NullString{String: id, Valid: true})
			if err != nil {
				return missing(err)
			}
			secret = item.Secret
			if item.Expiry > 0 && (result.Expiry == 0 || item.Expiry < result.Expiry) {
				result.Expiry = item.Expiry
			}
			if w.ClaimedAt == 0 {
				if !item.Enabled || (item.Expiry > 0 && now >= item.Expiry) {
					return model.Fail(410, "expired")
				}
				n, err := q.ClaimInventory(ctx, repo.ClaimInventoryParams{WinnerID: sql.NullString{String: id, Valid: true}, ClaimedAt: now})
				if err != nil {
					return err
				}
				if n != 1 {
					return model.Fail(409, "stage")
				}
			}
		}
		var encryptedContact string
		if w.Kind == "manual" && w.ClaimedAt == 0 {
			contact = strings.TrimSpace(contact)
			if contact == "" || len(contact) > 2000 {
				return model.Fail(400, "invalid")
			}
			encryptedContact, err = s.encrypt(contact)
			if err != nil {
				return err
			}
		}
		if w.Kind != "manual" {
			if secret == "" {
				return model.Fail(410, "noContent")
			}
			result.Value, err = s.decrypt(secret)
			if err != nil {
				return err
			}
		}
		if w.ClaimedAt == 0 {
			n, err := q.SetClaimed(ctx, repo.SetClaimedParams{ID: id, Contact: encryptedContact, ClaimedAt: now})
			if err != nil {
				return err
			}
			if n != 1 {
				return model.Fail(409, "stage")
			}
			return audit(ctx, q, "participant", "prize.claim", id, now)
		}
		return nil
	})
	return result, err
}

func (s *Service) ManualContact(ctx context.Context, id string) (string, error) {
	w, err := s.db.Winner(ctx, id)
	if err != nil {
		return "", missing(err)
	}
	if w.Kind != "manual" || w.ClaimedAt == 0 || w.Contact == "" || w.ClaimedAt <= s.now().Add(-retention).Unix() {
		return "", model.Fail(404, "notFound")
	}
	return s.decrypt(w.Contact)
}

func (s *Service) WinnerAction(ctx context.Context, actor, id, action string) error {
	return s.db.Atomic(ctx, func(q repo.Queries) error {
		w, err := q.Winner(ctx, id)
		if err != nil {
			return missing(err)
		}
		e, err := q.Giveaway(ctx, w.GiveawayID)
		if err != nil {
			return missing(err)
		}
		if e.Stage != "published" {
			return model.Fail(409, "stage")
		}
		now := s.seconds()
		var n int64
		switch action {
		case "fulfill":
			if w.FulfilledAt > 0 {
				return nil
			}
			n, err = q.SetFulfilled(ctx, repo.SetFulfilledParams{ID: id, FulfilledAt: now})
		case "notify":
			if w.NotifiedAt > 0 {
				return nil
			}
			n, err = q.SetNotified(ctx, repo.SetNotifiedParams{ID: id, NotifiedAt: now})
		default:
			return model.Fail(400, "invalid")
		}
		if err != nil {
			return err
		}
		if n != 1 {
			return model.Fail(409, "stage")
		}
		return audit(ctx, q, actor, "prize."+action, id, now)
	})
}

func (s *Service) Audit(ctx context.Context) ([]model.Audit, error) {
	rows, err := s.db.Audit(ctx)
	out := make([]model.Audit, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.Audit{Actor: row.Actor, Action: row.Action, Subject: row.Subject, At: row.CreatedAt})
	}
	return out, err
}

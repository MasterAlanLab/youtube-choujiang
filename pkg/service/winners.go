package service

import (
	"context"
	"net/url"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"
)

// The site only draws and publishes winners. Participants never sign in:
// results show each winner's masked name and winning comment, the winner
// contacts the organizer, and the organizer sends the prize personally.
func publicWinner(w repo.Winner) model.PublicWinner {
	return model.PublicWinner{Name: w.MaskedName, Award: w.AwardName, Prize: w.PrizeName, DrawnAt: w.DrawnAt,
		Comment: w.CommentBody, CommentPublishedAt: w.CommentPublishedAt}
}

// Wins lists every winner with the full YouTube name and a link to the winning
// comment, so the organizer can check who is getting in touch.
func (s *Service) Wins(ctx context.Context) ([]model.Win, error) {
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
	for _, w := range winners {
		e, ok := index[w.GiveawayID]
		if !ok {
			continue
		}
		result := model.Win{PublicWinner: publicWinner(w), ID: w.ID, EventID: e.ID, Slug: e.Slug, Event: e.Title,
			Zone: e.Timezone, ClaimBy: e.ClaimBy, Status: "published"}
		if w.Author != "" {
			result.Name = w.Author
		}
		if w.CommentID != "" {
			params := url.Values{"v": {e.VideoID}, "lc": {w.CommentID}}
			result.CommentURL = "https://www.youtube.com/watch?" + params.Encode()
		}
		if e.Stage == "drawn" {
			result.Status = "unpublished"
		}
		out = append(out, result)
	}
	return out, nil
}

func (s *Service) Audit(ctx context.Context) ([]model.Audit, error) {
	rows, err := s.db.Audit(ctx)
	out := make([]model.Audit, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.Audit{Actor: row.Actor, Action: row.Action, Subject: row.Subject, At: row.CreatedAt})
	}
	return out, err
}

package service

import (
	"context"
	"database/sql"
	"strings"

	"giveaway/pkg/model"
	"giveaway/pkg/repo"

	"github.com/google/uuid"
)

func (s *Service) SavePrize(ctx context.Context, actor, id string, input model.PrizeInput) (string, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Content = strings.TrimSpace(input.Content)
	if input.Name == "" || len(input.Name) > 200 || !safeURL(input.Image) || input.Expiry < 0 ||
		(input.Kind != "code" && input.Kind != "link" && input.Kind != "text" && input.Kind != "manual") ||
		(input.Kind == "link" && !safeURL(input.Content)) || ((input.Kind == "code" || input.Kind == "manual") && input.Content != "") {
		return "", model.Fail(400, "invalid")
	}
	secret, err := s.encrypt(input.Content)
	if err != nil {
		return "", err
	}
	creating := id == ""
	if creating {
		id = uuid.NewString()
	}
	now := s.seconds()
	err = s.db.Atomic(ctx, func(q repo.Queries) error {
		if creating {
			if (input.Kind == "link" || input.Kind == "text") && secret == "" {
				return model.Fail(400, "invalid")
			}
			if err := q.CreatePrize(ctx, repo.CreatePrizeParams{ID: id, Name: input.Name, Image: input.Image, Summary: input.Summary,
				Description: input.Description, ValueLabel: input.ValueLabel, Kind: input.Kind, Instructions: input.Instructions,
				Expiry: input.Expiry, Secret: secret, Enabled: input.Enabled, CreatedAt: now, UpdatedAt: now}); err != nil {
				return err
			}
			return audit(ctx, q, actor, "prize.create", id, now)
		}
		old, err := q.Prize(ctx, id)
		if err != nil {
			return missing(err)
		}
		if old.Kind != input.Kind {
			return model.Fail(400, "invalid")
		}
		value := secret
		if value == "" {
			value = old.Secret
		}
		_, err = q.UpdatePrize(ctx, repo.UpdatePrizeParams{ID: id, Name: input.Name, Image: input.Image, Summary: input.Summary,
			Description: input.Description, ValueLabel: input.ValueLabel, Instructions: input.Instructions, Expiry: input.Expiry,
			Secret: value, Enabled: input.Enabled, UpdatedAt: now})
		if err != nil {
			return err
		}
		return audit(ctx, q, actor, "prize.update", id, now)
	})
	return id, err
}

func (s *Service) Prizes(ctx context.Context) ([]model.Prize, error) {
	rows, err := s.db.Prizes(ctx)
	result := make([]model.Prize, 0, len(rows))
	for _, p := range rows {
		result = append(result, model.Prize{ID: p.ID, HasContent: p.Secret != "", PrizeInput: model.PrizeInput{
			Name: p.Name, Image: p.Image, Summary: p.Summary, Description: p.Description, ValueLabel: p.ValueLabel,
			Kind: p.Kind, Instructions: p.Instructions, Expiry: p.Expiry, Enabled: p.Enabled,
		}})
	}
	return result, err
}

type StockInput struct {
	Code   string `json:"code"`
	Expiry int64  `json:"expiry"`
}

func (s *Service) ImportInventory(ctx context.Context, actor, id string, items []StockInput) (int64, error) {
	if len(items) == 0 || len(items) > 500 {
		return 0, model.Fail(400, "invalid")
	}
	now := s.seconds()
	additions := []repo.AddInventoryParams{}
	for _, item := range items {
		code := strings.TrimSpace(item.Code)
		if code == "" || len(code) > 2048 || item.Expiry < 0 {
			return 0, model.Fail(400, "invalid")
		}
		secret, err := s.encrypt(code)
		if err != nil {
			return 0, err
		}
		additions = append(additions, repo.AddInventoryParams{ID: uuid.NewString(), PrizeID: id, Secret: secret,
			Fingerprint: s.fingerprint("inventory:"+id, code), Expiry: item.Expiry, CreatedAt: now})
	}
	var total int64
	err := s.db.Atomic(ctx, func(q repo.Queries) error {
		total = 0
		p, err := q.Prize(ctx, id)
		if err != nil {
			return missing(err)
		}
		if p.Kind != "code" {
			return model.Fail(400, "invalid")
		}
		for _, add := range additions {
			n, err := q.AddInventory(ctx, add)
			if err != nil {
				return err
			}
			total += n
		}
		return audit(ctx, q, actor, "inventory.import", id, now)
	})
	return total, err
}

func (s *Service) Inventory(ctx context.Context) ([]model.InventoryItem, error) {
	rows, err := s.db.Inventory(ctx)
	out := make([]model.InventoryItem, 0, len(rows))
	now := s.seconds()
	for _, row := range rows {
		status := "available"
		switch {
		case row.ClaimedAt > 0:
			status = "claimed"
		case !row.Enabled:
			status = "disabled"
		case row.Expiry > 0 && row.Expiry <= now:
			status = "expired"
		case row.WinnerID.Valid:
			status = "reserved"
		}
		out = append(out, model.InventoryItem{ID: row.ID, PrizeID: row.PrizeID, Fingerprint: row.Fingerprint[:12], Expiry: row.Expiry, Status: status})
	}
	return out, err
}

func (s *Service) DisableStock(ctx context.Context, actor, id string) error {
	return s.db.Atomic(ctx, func(q repo.Queries) error {
		n, err := q.RemoveInventory(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return model.Fail(409, "stage")
		}
		return audit(ctx, q, actor, "inventory.disable", id, s.seconds())
	})
}

func stock(ctx context.Context, q repo.Queries, id string, needed, at int64) ([]string, error) {
	ids, err := q.AvailableInventory(ctx, repo.AvailableInventoryParams{PrizeID: id, MaxItems: needed, NowAt: at})
	if err != nil {
		return nil, err
	}
	if int64(len(ids)) < needed {
		return nil, model.Fail(409, "noStock")
	}
	return ids, nil
}

func reserve(ctx context.Context, q repo.Queries, inv, winner string) error {
	n, err := q.ReserveInventory(ctx, repo.ReserveInventoryParams{ID: inv, WinnerID: sql.NullString{String: winner, Valid: true}})
	if err != nil {
		return err
	}
	if n != 1 {
		return model.Fail(409, "noStock")
	}
	return nil
}

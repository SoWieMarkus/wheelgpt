// Package admin is the dashboard of the operators configured in
// ADMIN_TWITCH_IDS: it lists every channel with the state of its bot and lets
// them switch a channel live or offline and delete it.
package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/SoWieMarkus/wheelgpt/internal/channel"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/store"
)

// Channel is a channel as admins see it, including the channels that are
// not listed on the website.
type Channel struct {
	ID           string
	Login        string
	DisplayName  string
	ProfileImage string
	IsLive       bool
	Public       bool
	CreatedAt    time.Time
	BotEnabled   bool
	// ChatSubscription is one of the channel.Chat* states.
	ChatSubscription   string
	AuthorizedAt       *time.Time
	BlockVoteConnected bool
}

// Repository is the persistence the admin service needs.
type Repository interface {
	List(ctx context.Context, query string, limit, offset int64) ([]Channel, int64, error)
}

type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

// List returns all channels matching query (login, display name or id),
// live ones first.
func (r *SQLRepository) List(ctx context.Context, query string, limit, offset int64) ([]Channel, int64, error) {
	rows, err := r.st.ListAdminChannels(ctx, store.ListAdminChannelsParams{Query: query, Lim: limit, Off: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("list admin channels: %w", err)
	}
	total, err := r.st.CountAdminChannels(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("count admin channels: %w", err)
	}
	out := make([]Channel, len(rows))
	for i, row := range rows {
		c := Channel{
			ID: row.ID, Login: row.Login, DisplayName: row.DisplayName, ProfileImage: row.ProfileImage,
			IsLive: row.IsLive, Public: row.UsagePublic, CreatedAt: row.CreatedAt.Time,
			BotEnabled: row.BotEnabled, ChatSubscription: row.ChatSubscription,
			BlockVoteConnected: row.BlockVoteConnected,
		}
		if !c.BotEnabled {
			c.ChatSubscription = channel.ChatDisabled
		}
		if row.AuthorizedAt != nil {
			t := time.UnixMilli(*row.AuthorizedAt).UTC()
			c.AuthorizedAt = &t
		}
		out[i] = c
	}
	return out, total, nil
}

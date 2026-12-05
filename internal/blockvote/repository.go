package blockvote

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/SoWieMarkus/wheelgpt/internal/platform/secretbox"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/store"
)

// Grant is a streamer's permission to create polls.
type Grant struct {
	ChannelID       string
	RefreshToken    string
	Scopes          []string
	BroadcasterType string
	CreatedAt       time.Time
}

// Repository is the persistence the block vote service needs.
type Repository interface {
	Grant(ctx context.Context, channelID string) (Grant, bool, error)
	SaveGrant(ctx context.Context, g Grant) error
	SetRefreshToken(ctx context.Context, channelID, token string) error
	DeleteGrant(ctx context.Context, channelID string) error

	CreateRound(ctx context.Context, r Round) (int64, error)
	LatestRound(ctx context.Context, channelID string) (Round, bool, error)
	RunningRounds(ctx context.Context) ([]Round, error)
	SetVotes(ctx context.Context, id int64, votes []int64) error
	// EndRound moves a running round to state. It reports false if the
	// round was not running anymore.
	EndRound(ctx context.Context, id int64, state string, votes []int64, winner *int, at time.Time) (bool, error)
}

type SQLRepository struct {
	st  *store.Store
	box *secretbox.Box // nil: grants cannot be stored
}

// NewRepository returns the SQLite repository. Refresh tokens are encrypted
// with box; without a box no grant can be stored or read.
func NewRepository(st *store.Store, box *secretbox.Box) *SQLRepository {
	return &SQLRepository{st: st, box: box}
}

func (r *SQLRepository) Grant(ctx context.Context, channelID string) (Grant, bool, error) {
	if r.box == nil {
		return Grant{}, false, nil
	}
	row, err := r.st.GetBlockVoteGrant(ctx, channelID)
	if store.IsNotFound(err) {
		return Grant{}, false, nil
	}
	if err != nil {
		return Grant{}, false, fmt.Errorf("get block vote grant: %w", err)
	}
	token, err := r.box.Open(row.RefreshToken)
	if err != nil {
		return Grant{}, false, fmt.Errorf("open block vote grant: %w", err)
	}
	return Grant{
		ChannelID: row.ChannelId, RefreshToken: token, Scopes: strings.Fields(row.Scopes),
		BroadcasterType: row.BroadcasterType, CreatedAt: time.UnixMilli(row.CreatedAt).UTC(),
	}, true, nil
}

func (r *SQLRepository) SaveGrant(ctx context.Context, g Grant) error {
	if r.box == nil {
		return ErrUnavailable
	}
	err := r.st.UpsertBlockVoteGrant(ctx, store.UpsertBlockVoteGrantParams{
		ChannelID: g.ChannelID, RefreshToken: r.box.Seal(g.RefreshToken), Scopes: strings.Join(g.Scopes, " "),
		BroadcasterType: g.BroadcasterType, CreatedAt: g.CreatedAt.UnixMilli(),
	})
	if err != nil {
		return fmt.Errorf("save block vote grant: %w", err)
	}
	return nil
}

func (r *SQLRepository) SetRefreshToken(ctx context.Context, channelID, token string) error {
	if r.box == nil {
		return ErrUnavailable
	}
	return r.st.SetBlockVoteRefreshToken(ctx, store.SetBlockVoteRefreshTokenParams{ChannelID: channelID, RefreshToken: r.box.Seal(token)})
}

func (r *SQLRepository) DeleteGrant(ctx context.Context, channelID string) error {
	return r.st.DeleteBlockVoteGrant(ctx, channelID)
}

func (r *SQLRepository) CreateRound(ctx context.Context, rd Round) (int64, error) {
	opts, err := json.Marshal(rd.Options)
	if err != nil {
		return 0, err
	}
	votes, _ := json.Marshal(rd.Votes)
	id, err := r.st.CreateBlockVoteRound(ctx, store.CreateBlockVoteRoundParams{
		ChannelID: rd.ChannelID, PollID: rd.PollID, Options: string(opts), Votes: string(votes),
		CreatedAt: rd.CreatedAt.UnixMilli(), EndsAt: rd.EndsAt.UnixMilli(),
	})
	if err != nil {
		return 0, fmt.Errorf("create block vote round: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) LatestRound(ctx context.Context, channelID string) (Round, bool, error) {
	row, err := r.st.LatestBlockVoteRound(ctx, channelID)
	if store.IsNotFound(err) {
		return Round{}, false, nil
	}
	if err != nil {
		return Round{}, false, fmt.Errorf("latest block vote round: %w", err)
	}
	rd, err := toRound(row)
	return rd, err == nil, err
}

func (r *SQLRepository) RunningRounds(ctx context.Context) ([]Round, error) {
	rows, err := r.st.ListRunningBlockVoteRounds(ctx)
	if err != nil {
		return nil, fmt.Errorf("list running block votes: %w", err)
	}
	out := make([]Round, 0, len(rows))
	for _, row := range rows {
		rd, err := toRound(row)
		if err != nil {
			return nil, err
		}
		out = append(out, rd)
	}
	return out, nil
}

func (r *SQLRepository) SetVotes(ctx context.Context, id int64, votes []int64) error {
	b, _ := json.Marshal(votes)
	return r.st.SetBlockVoteVotes(ctx, store.SetBlockVoteVotesParams{ID: id, Votes: string(b)})
}

func (r *SQLRepository) EndRound(ctx context.Context, id int64, state string, votes []int64, winner *int, at time.Time) (bool, error) {
	b, _ := json.Marshal(votes)
	var w *int64
	if winner != nil {
		v := int64(*winner)
		w = &v
	}
	ended := at.UnixMilli()
	n, err := r.st.EndBlockVoteRound(ctx, store.EndBlockVoteRoundParams{ID: id, State: state, Votes: string(b), Winner: w, EndedAt: &ended})
	if err != nil {
		return false, fmt.Errorf("end block vote round: %w", err)
	}
	return n == 1, nil
}

func toRound(row store.BlockVoteRound) (Round, error) {
	rd := Round{
		ID: row.ID, ChannelID: row.ChannelId, PollID: row.PollId, State: row.State,
		CreatedAt: time.UnixMilli(row.CreatedAt).UTC(), EndsAt: time.UnixMilli(row.EndsAt).UTC(),
	}
	if err := json.Unmarshal([]byte(row.Options), &rd.Options); err != nil {
		return rd, fmt.Errorf("decode block vote options: %w", err)
	}
	if err := json.Unmarshal([]byte(row.Votes), &rd.Votes); err != nil {
		return rd, fmt.Errorf("decode block vote votes: %w", err)
	}
	if row.Winner != nil {
		w := int(*row.Winner)
		rd.Winner = &w
	}
	if row.EndedAt != nil {
		t := time.UnixMilli(*row.EndedAt).UTC()
		rd.EndedAt = &t
	}
	return rd, nil
}

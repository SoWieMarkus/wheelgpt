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

	CreatePoll(ctx context.Context, r Poll) (int64, error)
	LatestPoll(ctx context.Context, channelID string) (Poll, bool, error)
	RunningPolls(ctx context.Context) ([]Poll, error)
	SetVotes(ctx context.Context, id int64, votes []int64) error
	// EndPoll moves a running poll to state. It reports false if the
	// poll was not running anymore.
	EndPoll(ctx context.Context, id int64, state string, votes []int64, winner *int, at time.Time) (bool, error)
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

func (r *SQLRepository) CreatePoll(ctx context.Context, p Poll) (int64, error) {
	opts, err := json.Marshal(p.Options)
	if err != nil {
		return 0, err
	}
	votes, _ := json.Marshal(p.Votes)
	id, err := r.st.CreateBlockVotePoll(ctx, store.CreateBlockVotePollParams{
		ChannelID: p.ChannelID, TwitchPollID: p.TwitchPollID, Options: string(opts), Votes: string(votes),
		CreatedAt: p.CreatedAt.UnixMilli(), EndsAt: p.EndsAt.UnixMilli(),
	})
	if err != nil {
		return 0, fmt.Errorf("create block vote poll: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) LatestPoll(ctx context.Context, channelID string) (Poll, bool, error) {
	row, err := r.st.LatestBlockVotePoll(ctx, channelID)
	if store.IsNotFound(err) {
		return Poll{}, false, nil
	}
	if err != nil {
		return Poll{}, false, fmt.Errorf("latest block vote poll: %w", err)
	}
	p, err := toPoll(row)
	return p, err == nil, err
}

func (r *SQLRepository) RunningPolls(ctx context.Context) ([]Poll, error) {
	rows, err := r.st.ListRunningBlockVotePolls(ctx)
	if err != nil {
		return nil, fmt.Errorf("list running block votes: %w", err)
	}
	out := make([]Poll, 0, len(rows))
	for _, row := range rows {
		p, err := toPoll(row)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *SQLRepository) SetVotes(ctx context.Context, id int64, votes []int64) error {
	b, _ := json.Marshal(votes)
	return r.st.SetBlockVoteVotes(ctx, store.SetBlockVoteVotesParams{ID: id, Votes: string(b)})
}

func (r *SQLRepository) EndPoll(ctx context.Context, id int64, state string, votes []int64, winner *int, at time.Time) (bool, error) {
	b, _ := json.Marshal(votes)
	var w *int64
	if winner != nil {
		v := int64(*winner)
		w = &v
	}
	ended := at.UnixMilli()
	n, err := r.st.EndBlockVotePoll(ctx, store.EndBlockVotePollParams{ID: id, State: state, Votes: string(b), Winner: w, EndedAt: &ended})
	if err != nil {
		return false, fmt.Errorf("end block vote poll: %w", err)
	}
	return n == 1, nil
}

func toPoll(row store.BlockVotePoll) (Poll, error) {
	p := Poll{
		ID: row.ID, ChannelID: row.ChannelId, TwitchPollID: row.TwitchPollId, State: row.State,
		CreatedAt: time.UnixMilli(row.CreatedAt).UTC(), EndsAt: time.UnixMilli(row.EndsAt).UTC(),
	}
	if err := json.Unmarshal([]byte(row.Options), &p.Options); err != nil {
		return p, fmt.Errorf("decode block vote options: %w", err)
	}
	if err := json.Unmarshal([]byte(row.Votes), &p.Votes); err != nil {
		return p, fmt.Errorf("decode block vote votes: %w", err)
	}
	if row.Winner != nil {
		w := int(*row.Winner)
		p.Winner = &w
	}
	if row.EndedAt != nil {
		t := time.UnixMilli(*row.EndedAt).UTC()
		p.EndedAt = &t
	}
	return p, nil
}

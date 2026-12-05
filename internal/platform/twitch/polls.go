package twitch

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// Poll limits of the Helix API.
const (
	PollMaxChoices     = 5
	PollMaxTitle       = 60
	PollMaxChoiceTitle = 25
	PollMinDuration    = 15
	PollMaxDuration    = 1800
)

// Poll statuses.
const (
	PollActive     = "ACTIVE"
	PollCompleted  = "COMPLETED"
	PollTerminated = "TERMINATED"
	PollArchived   = "ARCHIVED"
	PollModerated  = "MODERATED"
	PollInvalid    = "INVALID"
)

// PollChoice is one answer of a poll.
type PollChoice struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Votes int64  `json:"votes"`
}

// Poll is a native Twitch poll.
type Poll struct {
	ID      string       `json:"id"`
	Title   string       `json:"title"`
	Status  string       `json:"status"`
	Choices []PollChoice `json:"choices"`
}

// CreatePoll starts a poll in the broadcaster's channel. It needs a user
// token of the broadcaster with channel:manage:polls, and the broadcaster
// must be an affiliate or partner.
func (c *Client) CreatePoll(ctx context.Context, userToken, broadcasterID, title string, choices []string, durationSeconds int) (Poll, error) {
	body := map[string]any{
		"broadcaster_id": broadcasterID,
		"title":          title,
		"duration":       durationSeconds,
	}
	cs := make([]map[string]string, len(choices))
	for i, ch := range choices {
		cs[i] = map[string]string{"title": ch}
	}
	body["choices"] = cs
	var res struct{ Data []Poll }
	if err := c.helix(ctx, http.MethodPost, "/polls", nil, body, &res, userToken); err != nil {
		return Poll{}, err
	}
	if len(res.Data) == 0 {
		return Poll{}, errors.New("twitch returned no poll")
	}
	return res.Data[0], nil
}

// GetPoll returns a poll of the broadcaster.
func (c *Client) GetPoll(ctx context.Context, userToken, broadcasterID, pollID string) (Poll, error) {
	q := url.Values{"broadcaster_id": {broadcasterID}, "id": {pollID}}
	var res struct{ Data []Poll }
	if err := c.helix(ctx, http.MethodGet, "/polls", q, nil, &res, userToken); err != nil {
		return Poll{}, err
	}
	if len(res.Data) == 0 {
		return Poll{}, errors.New("twitch poll not found")
	}
	return res.Data[0], nil
}

// EndPoll ends an active poll. status is PollTerminated (results stay
// visible) or PollArchived (results are hidden).
func (c *Client) EndPoll(ctx context.Context, userToken, broadcasterID, pollID, status string) (Poll, error) {
	body := map[string]string{"broadcaster_id": broadcasterID, "id": pollID, "status": status}
	var res struct{ Data []Poll }
	if err := c.helix(ctx, http.MethodPatch, "/polls", nil, body, &res, userToken); err != nil {
		return Poll{}, err
	}
	if len(res.Data) == 0 {
		return Poll{}, errors.New("twitch returned no poll")
	}
	return res.Data[0], nil
}

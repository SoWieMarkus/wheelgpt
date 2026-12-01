package app

import (
	"net/http"
	"strings"
	"testing"
)

const blockVoteBody = `{"durationSeconds":30,"options":[{"id":"RoadTechStraight","name":"RoadTechStraight"},{"id":"Gate","name":"Gate"}]}`

// TestBlockVoteSimulated runs a block vote through the plugin API with the
// simulated polls of dev mode.
func TestBlockVoteSimulated(t *testing.T) {
	s := newTestServer(t, nil)
	s.login("mapper")
	auth := "Bearer " + s.do(http.MethodPost, "/api/v1/me/plugin-token", nil).body["token"].(string)

	r := s.do(http.MethodGet, "/api/v1/plugin/status", nil, "Authorization", auth)
	if r.body["blockVote"] != "ready" {
		t.Fatalf("status = %s", r.raw)
	}
	r = s.do(http.MethodGet, "/api/v1/me/block-vote", nil)
	if r.body["status"] != "ready" || r.body["connected"] != false {
		t.Fatalf("grant = %s", r.raw)
	}

	s.expect(s.do(http.MethodPost, "/api/v1/plugin/block-vote/rounds", blockVoteBody, "Authorization", auth), http.StatusConflict, "channel_offline")
	s.expect(s.do(http.MethodPut, "/api/v1/me/live", nil), http.StatusOK, "")

	bad := strings.Replace(blockVoteBody, `"durationSeconds":30`, `"durationSeconds":5`, 1)
	s.expect(s.do(http.MethodPost, "/api/v1/plugin/block-vote/rounds", bad, "Authorization", auth), http.StatusBadRequest, "validation_failed")
	one := `{"durationSeconds":30,"options":[{"id":"Gate","name":"Gate"}]}`
	s.expect(s.do(http.MethodPost, "/api/v1/plugin/block-vote/rounds", one, "Authorization", auth), http.StatusBadRequest, "validation_failed")

	r = s.do(http.MethodPost, "/api/v1/plugin/block-vote/rounds", blockVoteBody, "Authorization", auth)
	s.expect(r, http.StatusCreated, "")
	if r.body["state"] != "running" || r.body["remainingMs"].(float64) <= 0 {
		t.Fatalf("round = %s", r.raw)
	}
	s.expect(s.do(http.MethodPost, "/api/v1/plugin/block-vote/rounds", blockVoteBody, "Authorization", auth), http.StatusConflict, "block_vote_running")

	r = s.do(http.MethodGet, "/api/v1/plugin/block-vote", nil, "Authorization", auth)
	s.expect(r, http.StatusOK, "")
	round := r.body["round"].(map[string]any)
	if r.body["status"] != "ready" || round["state"] != "running" || len(round["options"].([]any)) != 2 {
		t.Fatalf("current = %s", r.raw)
	}

	s.expect(s.do(http.MethodPost, "/api/v1/plugin/block-vote/cancel", nil, "Authorization", auth), http.StatusNoContent, "")
	s.expect(s.do(http.MethodPost, "/api/v1/plugin/block-vote/cancel", nil, "Authorization", auth), http.StatusNotFound, "block_vote_not_found")
	r = s.do(http.MethodGet, "/api/v1/plugin/block-vote", nil, "Authorization", auth)
	if r.body["round"].(map[string]any)["state"] != "cancelled" {
		t.Fatalf("after cancel = %s", r.raw)
	}
	if !strings.Contains(s.chat.last(), "Block vote!") {
		t.Fatalf("chat = %q", s.chat.last())
	}
}

// TestBlockVoteUnavailable: without dev mode, Twitch or a key there are no
// block votes, and the plugin is told so.
func TestBlockVoteUnavailable(t *testing.T) {
	s := newTestServer(t, func(c *Config) { c.DevMode = false })
	token, _, err := s.comps.plugin.CreateToken(t.Context(), "100")
	if err != nil {
		t.Fatal(err)
	}
	auth := "Bearer " + token
	r := s.do(http.MethodGet, "/api/v1/plugin/status", nil, "Authorization", auth)
	if r.body["blockVote"] != "unavailable" {
		t.Fatalf("status = %s", r.raw)
	}
	if err := s.comps.channels.SetLive(t.Context(), "100", true); err != nil {
		t.Fatal(err)
	}
	s.expect(s.do(http.MethodPost, "/api/v1/plugin/block-vote/rounds", blockVoteBody, "Authorization", auth), http.StatusServiceUnavailable, "block_vote_unavailable")
	s.expect(s.do(http.MethodGet, "/api/v1/auth/twitch/block-vote", nil), http.StatusServiceUnavailable, "")
}

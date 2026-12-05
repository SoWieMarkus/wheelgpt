package app

import (
	"fmt"
	"hash/fnv"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/SoWieMarkus/wheelgpt/internal/platform/store"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/store/storetest"
)

// devID is the channel id the dev login gives login.
func devID(login string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(login))
	return fmt.Sprintf("9%09d", h.Sum32()%1_000_000_000)
}

func newAdminServer(t *testing.T) *testServer {
	t.Helper()
	s := newTestServer(t, func(c *Config) { c.AdminTwitchIDs = []string{" " + devID("boss") + " "} })
	// A channel that is not listed on the website.
	storetest.Channel(t, s.st, "200", "hidden")
	if err := s.st.UpdateChannelSettings(t.Context(), store.UpdateChannelSettingsParams{ID: "200", UsagePublic: false}); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAdminHiddenFromStreamers(t *testing.T) {
	s := newAdminServer(t)
	s.expect(s.do(http.MethodGet, "/api/v1/admin/channels", nil), http.StatusUnauthorized, "unauthenticated")

	s.login("tester")
	if r := s.do(http.MethodGet, "/api/v1/me", nil); r.body["admin"] != false {
		t.Fatalf("me = %s", r.raw)
	}
	s.expect(s.do(http.MethodGet, "/api/v1/admin/channels", nil), http.StatusNotFound, "route_not_found")
	s.expect(s.do(http.MethodPut, "/api/v1/admin/channels/100/live", nil), http.StatusNotFound, "route_not_found")
	s.expect(s.do(http.MethodDelete, "/api/v1/admin/channels/100", nil), http.StatusNotFound, "route_not_found")
}

func TestAdminListsAllChannels(t *testing.T) {
	s := newAdminServer(t)
	s.login("boss")
	if r := s.do(http.MethodGet, "/api/v1/me", nil); r.body["admin"] != true {
		t.Fatalf("me = %s", r.raw)
	}
	r := s.do(http.MethodGet, "/api/v1/admin/channels", nil)
	s.expect(r, http.StatusOK, "")
	if r.body["total"] != float64(3) {
		t.Fatalf("list = %s", r.raw)
	}

	r = s.do(http.MethodGet, "/api/v1/admin/channels?q=hidd", nil)
	items := r.body["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("search = %s", r.raw)
	}
	c := items[0].(map[string]any)
	if c["id"] != "200" || c["public"] != false || c["chatSubscription"] != "unknown" || c["blockVoteConnected"] != false {
		t.Fatalf("hidden = %s", r.raw)
	}
	if r := s.do(http.MethodGet, "/api/v1/admin/channels?q=200", nil); r.body["total"] != float64(1) {
		t.Fatalf("search by id = %s", r.raw)
	}
}

func TestAdminLiveSwitch(t *testing.T) {
	s := newAdminServer(t)
	s.login("boss")
	auth := "Bearer " + legacyToken(t)

	s.expect(s.do(http.MethodPut, "/api/v1/plugin/map", mapBody, "Authorization", auth), http.StatusConflict, "channel_offline")
	s.expect(s.do(http.MethodPut, "/api/v1/admin/channels/100/live", nil), http.StatusNoContent, "")
	if r := s.do(http.MethodGet, "/api/v1/channels/100", nil); r.body["isLive"] != true {
		t.Fatalf("channel = %s", r.raw)
	}
	s.expect(s.do(http.MethodPut, "/api/v1/plugin/map", mapBody, "Authorization", auth), http.StatusOK, "")

	// Offline clears the map like a real stream end.
	s.expect(s.do(http.MethodDelete, "/api/v1/admin/channels/100/live", nil), http.StatusNoContent, "")
	if r := s.do(http.MethodGet, "/api/v1/channels/100", nil); r.body["isLive"] != false {
		t.Fatalf("channel = %s", r.raw)
	}
	s.expect(s.do(http.MethodGet, "/api/v1/channels/streamer/map", nil), http.StatusNotFound, "map_not_found")

	s.expect(s.do(http.MethodPut, "/api/v1/admin/channels/404/live", nil), http.StatusNotFound, "channel_not_found")
}

func TestAdminDeleteChannel(t *testing.T) {
	s := newAdminServer(t)
	s.login("boss")
	s.expect(s.do(http.MethodDelete, "/api/v1/admin/channels/"+devID("boss"), nil), http.StatusBadRequest, "own_channel")
	s.expect(s.do(http.MethodDelete, "/api/v1/admin/channels/404", nil), http.StatusNotFound, "channel_not_found")

	s.expect(s.do(http.MethodDelete, "/api/v1/admin/channels/200", nil), http.StatusNoContent, "")
	s.expect(s.do(http.MethodGet, "/api/v1/channels/200", nil), http.StatusNotFound, "channel_not_found")
	// The admin's session survives.
	s.expect(s.do(http.MethodGet, "/api/v1/me", nil), http.StatusOK, "")
}

func TestAdminIDsValidated(t *testing.T) {
	publicURL, _ := url.Parse("http://localhost:5173")
	cfg := Config{PublicURL: publicURL, SessionTTL: 24 * time.Hour, LogFormat: "json", AdminTwitchIDs: []string{"12", "abc"}}
	if err := cfg.validate(); err == nil {
		t.Fatal("non numeric admin id accepted")
	}
	cfg.AdminTwitchIDs = []string{"12", " 34"}
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
}

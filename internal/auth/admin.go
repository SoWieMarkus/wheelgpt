package auth

import (
	"net/http"
	"strings"

	"github.com/SoWieMarkus/gokit/httpx"
)

// Admins are the channels (Twitch user ids) that may use the admin routes.
type Admins map[string]struct{}

// NewAdmins builds the admin set from Twitch user ids, blanks are ignored.
func NewAdmins(ids []string) Admins {
	a := Admins{}
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			a[id] = struct{}{}
		}
	}
	return a
}

// Contains reports whether the channel id is an admin.
func (a Admins) Contains(channelID string) bool {
	_, ok := a[channelID]
	return ok
}

// RequireAdmin rejects everyone who is not an admin. It must run behind
// RequireChannel. Non admins get the generic 404, so the routes stay hidden.
func (h *Handler) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !h.cfg.Admins.Contains(CurrentChannel(r).ChannelID) {
			httpx.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

package admin

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/wheelgpt/internal/auth"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/paging"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// MountProtected registers the admin routes. r must be behind
// auth.RequireChannel and auth.RequireAdmin.
func (h *Handler) MountProtected(r chi.Router) {
	r.Route("/admin/channels", func(r chi.Router) {
		r.Get("/", h.list)
		r.Delete("/{id}", h.delete)
		r.Put("/{id}/live", h.goLive)
		r.Delete("/{id}/live", h.endStream)
	})
}

// list returns every channel, also the ones not listed on the website.
//
//	@Summary	List all channels (admin)
//	@Tags		admin
//	@Produce	json
//	@Param		q		query		string	false	"filter by login, display name or id"
//	@Param		limit	query		int		false	"page size (1-100)"	default(25)
//	@Param		offset	query		int		false	"items to skip"		default(0)
//	@Success	200		{object}	paging.PageDoc{items=[]ChannelResponse}
//	@Failure	400		{object}	httpx.Problem
//	@Failure	401		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem	"not an admin"
//	@Router		/admin/channels [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := paging.Parse(r, 25)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	q := r.URL.Query().Get("q")
	if len(q) > 50 {
		httpx.Error(w, r, httpx.BadRequest("invalid_query", "q must be at most 50 characters long"))
		return
	}
	list, total, err := h.service.List(r.Context(), q, limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]ChannelResponse, len(list))
	for i, c := range list {
		items[i] = ChannelResponse(c)
	}
	httpx.JSON(w, http.StatusOK, paging.Page[ChannelResponse]{Items: items, Total: total, Limit: limit, Offset: offset})
}

// goLive marks a channel live like a stream.online event from Twitch.
//
//	@Summary		Switch a channel live (admin)
//	@Description	Works like a stream.online event from Twitch. The next real stream event or a server restart overrides it.
//	@Tags			admin
//	@Param			id	path	string	true	"Twitch user id"
//	@Success		204
//	@Failure		401	{object}	httpx.Problem
//	@Failure		404	{object}	httpx.Problem
//	@Router			/admin/channels/{id}/live [put]
func (h *Handler) goLive(w http.ResponseWriter, r *http.Request) {
	h.setLive(w, r, true)
}

// endStream marks a channel offline like a stream.offline event from Twitch.
//
//	@Summary		Switch a channel offline (admin)
//	@Description	Works like a stream.offline event from Twitch: map, room and open guesses are cleared. The next real stream event or a server restart overrides it.
//	@Tags			admin
//	@Param			id	path	string	true	"Twitch user id"
//	@Success		204
//	@Failure		401	{object}	httpx.Problem
//	@Failure		404	{object}	httpx.Problem
//	@Router			/admin/channels/{id}/live [delete]
func (h *Handler) endStream(w http.ResponseWriter, r *http.Request) {
	h.setLive(w, r, false)
}

func (h *Handler) setLive(w http.ResponseWriter, r *http.Request, live bool) {
	if err := h.service.SetLive(r.Context(), auth.CurrentChannel(r).ChannelID, chi.URLParam(r, "id"), live); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// delete removes the bot from a channel and deletes all its data.
//
//	@Summary	Delete a channel and all its data (admin)
//	@Tags		admin
//	@Param		id	path	string	true	"Twitch user id"
//	@Success	204
//	@Failure	400	{object}	httpx.Problem	"own channel"
//	@Failure	401	{object}	httpx.Problem
//	@Failure	404	{object}	httpx.Problem
//	@Router		/admin/channels/{id} [delete]
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(r.Context(), auth.CurrentChannel(r).ChannelID, chi.URLParam(r, "id")); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

type ChannelResponse struct {
	ID           string    `json:"id"           example:"12345678"`
	Login        string    `json:"login"        example:"granadyy"`
	DisplayName  string    `json:"displayName"  example:"GranaDyy"`
	ProfileImage string    `json:"profileImage" example:"https://static-cdn.jtvnw.net/user.png"`
	IsLive       bool      `json:"isLive"`
	Public       bool      `json:"public"`
	CreatedAt    time.Time `json:"createdAt"`
	BotEnabled   bool      `json:"botEnabled"`
	// unknown, enabled, needs_authorization or disabled
	ChatSubscription   string     `json:"chatSubscription" example:"enabled" enums:"unknown,enabled,needs_authorization,disabled"`
	AuthorizedAt       *time.Time `json:"authorizedAt,omitempty" binding:"optional"`
	BlockVoteConnected bool       `json:"blockVoteConnected"`
}

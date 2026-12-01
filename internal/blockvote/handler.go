package blockvote

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/wheelgpt/internal/auth"
)

type Handler struct {
	service *Service
	// pluginChannel returns the channel of an authenticated plugin request.
	pluginChannel func(r *http.Request) string
}

func NewHandler(service *Service, pluginChannel func(r *http.Request) string) *Handler {
	return &Handler{service: service, pluginChannel: pluginChannel}
}

// MountPlugin registers the plugin routes. r is the authenticated /plugin
// group.
func (h *Handler) MountPlugin(r chi.Router) {
	r.Get("/block-vote", h.current)
	r.Post("/block-vote/rounds", h.start)
	r.Post("/block-vote/cancel", h.cancel)
}

// MountProtected registers the routes of the logged in streamer.
func (h *Handler) MountProtected(r chi.Router) {
	r.Get("/me/block-vote", h.grant)
	r.Delete("/me/block-vote", h.disconnect)
}

// current returns whether block votes can run and the latest round.
//
//	@Summary		Current block vote
//	@Description	The latest block vote of the channel, synced with its Twitch poll. Poll this while a vote runs.
//	@Tags			plugin
//	@Produce		json
//	@Security		PluginToken
//	@Success		200	{object}	CurrentResponse
//	@Failure		401	{object}	httpx.Problem
//	@Router			/plugin/block-vote [get]
func (h *Handler) current(w http.ResponseWriter, r *http.Request) {
	id := h.pluginChannel(r)
	st, err := h.service.Status(r.Context(), id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	out := CurrentResponse{Status: string(st)}
	rd, ok, err := h.service.Current(r.Context(), id)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if ok {
		res := toRoundResponse(rd, h.service.now())
		out.Round = &res
	}
	httpx.JSON(w, http.StatusOK, out)
}

// start creates the Twitch poll for the rolled blocks.
//
//	@Summary		Start a block vote
//	@Description	Starts a native Twitch poll with the blocks the plugin rolled. Needs the Block Vote connection on the dashboard, Affiliate or Partner, and a live stream.
//	@Tags			plugin
//	@Accept			json
//	@Produce		json
//	@Security		PluginToken
//	@Param			body	body		StartBody	true	"options"
//	@Success		201		{object}	RoundResponse
//	@Failure		400		{object}	httpx.Problem
//	@Failure		401		{object}	httpx.Problem
//	@Failure		403		{object}	httpx.Problem	"missing permission or not an affiliate"
//	@Failure		409		{object}	httpx.Problem	"offline, a vote is running or Twitch rejected the poll"
//	@Router			/plugin/block-vote/rounds [post]
func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[StartBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	opts := make([]Option, len(body.Options))
	for i, o := range body.Options {
		opts[i] = Option(o)
	}
	rd, err := h.service.Start(r.Context(), h.pluginChannel(r), opts, time.Duration(body.DurationSeconds)*time.Second)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toRoundResponse(rd, h.service.now()))
}

// cancel ends the running vote without a winner.
//
//	@Summary	Cancel the block vote
//	@Tags		plugin
//	@Security	PluginToken
//	@Success	204
//	@Failure	401	{object}	httpx.Problem
//	@Failure	404	{object}	httpx.Problem	"no vote is running"
//	@Router		/plugin/block-vote/cancel [post]
func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Cancel(r.Context(), h.pluginChannel(r)); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// grant describes the Block Vote connection of the logged in streamer.
//
//	@Summary	Block Vote connection
//	@Tags		me
//	@Produce	json
//	@Success	200	{object}	GrantResponse
//	@Failure	401	{object}	httpx.Problem
//	@Router		/me/block-vote [get]
func (h *Handler) grant(w http.ResponseWriter, r *http.Request) {
	info, err := h.service.Grant(r.Context(), auth.CurrentChannel(r).ChannelID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, GrantResponse{Status: string(info.Status), Connected: info.Connected, BroadcasterType: info.BroadcasterType})
}

// disconnect removes the poll permission and revokes the token.
//
//	@Summary	Disconnect Block Vote
//	@Tags		me
//	@Success	204
//	@Failure	401	{object}	httpx.Problem
//	@Router		/me/block-vote [delete]
func (h *Handler) disconnect(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Disconnect(r.Context(), auth.CurrentChannel(r).ChannelID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// --------------------------------------------------------------- dto

type OptionBody struct {
	// Block model name in the editor.
	ID   string `json:"id"   validate:"required,max=200" example:"RoadTechStraight"`
	Name string `json:"name" validate:"required,max=100" example:"RoadTechStraight"`
}

type StartBody struct {
	Options         []OptionBody `json:"options"         validate:"min=2,max=5,dive"`
	DurationSeconds int          `json:"durationSeconds" validate:"gte=15,lte=300" example:"60"`
}

type CurrentResponse struct {
	// ready | missing_scope | not_affiliate | unavailable
	Status string         `json:"status" example:"ready"`
	Round  *RoundResponse `json:"round,omitempty" binding:"optional"`
}

type OptionResponse struct {
	ID    string `json:"id"    example:"RoadTechStraight"`
	Name  string `json:"name"  example:"RoadTechStraight"`
	Votes int64  `json:"votes" example:"7"`
}

type RoundResponse struct {
	ID int64 `json:"id" example:"3"`
	// running | finished | cancelled
	State      string           `json:"state" example:"running"`
	Options    []OptionResponse `json:"options"`
	TotalVotes int64            `json:"totalVotes" example:"12"`
	EndsAt     time.Time        `json:"endsAt"`
	// Milliseconds until the poll ends, 0 once it is over. Independent of
	// the clock of the caller.
	RemainingMs int64 `json:"remainingMs" example:"42000"`
	// Index of the picked option once finished.
	Winner *int `json:"winner,omitempty" binding:"optional" example:"1"`
}

type GrantResponse struct {
	// ready | missing_scope | not_affiliate | unavailable
	Status          string `json:"status" example:"ready"`
	Connected       bool   `json:"connected"`
	BroadcasterType string `json:"broadcasterType" example:"affiliate"`
}

func toRoundResponse(rd Round, now time.Time) RoundResponse {
	out := RoundResponse{
		ID: rd.ID, State: rd.State, TotalVotes: rd.TotalVotes(), EndsAt: rd.EndsAt, Winner: rd.Winner,
		Options: make([]OptionResponse, len(rd.Options)),
	}
	for i, o := range rd.Options {
		var v int64
		if i < len(rd.Votes) {
			v = rd.Votes[i]
		}
		out.Options[i] = OptionResponse{ID: o.ID, Name: o.Name, Votes: v}
	}
	if rd.State == StateRunning {
		out.RemainingMs = max(0, rd.EndsAt.Sub(now).Milliseconds())
	}
	return out
}

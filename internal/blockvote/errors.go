package blockvote

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrUnavailable    = apperr.New(apperr.KindUnavailable, "block_vote_unavailable", "block votes are not available on this server")
	ErrMissingScope   = apperr.New(apperr.KindForbidden, "block_vote_missing_permission", "WheelGPT needs permission to create polls, connect Block Vote on the wheelgpt.dev dashboard")
	ErrNotAffiliate   = apperr.New(apperr.KindForbidden, "block_vote_not_affiliate", "Twitch polls are only available for Affiliates and Partners")
	ErrPollsForbidden = apperr.New(apperr.KindForbidden, "block_vote_poll_forbidden", "Twitch refused to create the poll, check that you are an Affiliate or Partner and reconnect Block Vote on the dashboard")
	ErrTwitchRejected = apperr.New(apperr.KindConflict, "block_vote_poll_rejected", "Twitch rejected the poll, is another poll running in your channel?")
	ErrChannelOffline = apperr.New(apperr.KindConflict, "channel_offline", "the stream is not live, block votes only run while live")
	ErrPollRunning    = apperr.New(apperr.KindConflict, "block_vote_running", "a block vote is already running, cancel it first")
	ErrNoPoll         = apperr.New(apperr.KindNotFound, "block_vote_not_found", "no block vote is running")
)

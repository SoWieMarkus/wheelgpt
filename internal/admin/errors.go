package admin

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var ErrOwnChannel = apperr.New(apperr.KindInvalid, "own_channel", "delete your own channel in the danger zone of your dashboard")

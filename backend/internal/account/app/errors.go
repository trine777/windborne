package app

import "errors"

// Service-level errors mapped to api_spec §0.1 codes by the HTTP layer.
var (
	ErrValidation                   = errors.New("validation error")
	ErrAuthFailed                   = errors.New("auth failed")
	ErrAccountSuspended             = errors.New("account suspended")
	ErrNonceReplay                  = errors.New("nonce replay")
	ErrNonceExpired                 = errors.New("nonce expired")
	ErrUnknownRes                   = errors.New("unknown reservation")
	ErrEmailUnavailable             = errors.New("email unavailable")
	ErrEmailVerificationRequired    = errors.New("email verification required")
	ErrEmailVerificationInvalid     = errors.New("email verification invalid")
	ErrEmailVerificationExpired     = errors.New("email verification expired")
	ErrEmailVerificationRateLimited = errors.New("email verification rate limited")
)

package httpapi

import "net/http"

// Error codes — api_spec §0.1 site-wide closed set.
const (
	CodeValidationError           = "ValidationError"
	CodeAuthFailed                = "AuthFailed"
	CodeNonceExpired              = "NonceExpired"
	CodeNonceReplay               = "NonceReplay"
	CodeErrInsufficient           = "ErrInsufficient"
	CodeAssetNotEntitled          = "AssetNotEntitled"
	CodeSkillNotOwned             = "SkillNotOwned"
	CodeAccountSuspended          = "AccountSuspended"
	CodeErrNotFound               = "ErrNotFound"
	CodeProductDelisted           = "ProductDelisted"
	CodeIdentityConflict          = "IdentityConflict"
	CodeForgeSessionClosed        = "ForgeSessionClosed"
	CodeClarifyTurnStale          = "ClarifyTurnStale"
	CodeSkillNotForged            = "SkillNotForged"
	CodeGone                      = "Gone"
	CodeAssetGone                 = "AssetGone"
	CodeErrTokenBudget            = "ErrTokenBudgetExceeded"
	CodeErrAmountMismatch         = "ErrAmountMismatch"
	CodeTooManySessions           = "TooManyActiveSessions"
	CodeProviderUnavailable       = "ProviderUnavailable"
	CodeForgeQueueSaturated       = "ForgeQueueSaturated"
	CodeObjectStoreUnavail        = "ObjectStoreUnavailable"
	CodeDownloadPending           = "DownloadPending"
	CodeErrUnknownRes             = "ErrUnknownRes"
	CodeErrResNotHeld             = "ErrResNotHeld"
	CodeErrNoFreeQuota            = "ErrNoFreeQuota"
	CodeErrAmountSlotExhaust      = "ErrAmountSlotExhausted"
	CodeForbidden                 = "Forbidden"
	CodeEmailUnavailable          = "EmailUnavailable"
	CodeEmailVerificationRequired = "EmailVerificationRequired"
	CodeEmailVerificationInvalid  = "EmailVerificationInvalid"
	CodeEmailVerificationExpired  = "EmailVerificationExpired"
)

// StatusFor maps error.code -> HTTP status per api_spec §0.1.
func StatusFor(code string) int {
	switch code {
	case CodeDownloadPending:
		return http.StatusAccepted
	case CodeValidationError, CodeEmailVerificationRequired:
		return http.StatusBadRequest
	case CodeAuthFailed, CodeNonceExpired, CodeEmailVerificationInvalid, CodeEmailVerificationExpired:
		return http.StatusUnauthorized
	case CodeErrInsufficient:
		return http.StatusPaymentRequired
	case CodeAssetNotEntitled, CodeSkillNotOwned, CodeAccountSuspended, CodeForbidden:
		return http.StatusForbidden
	case CodeErrNotFound, CodeProductDelisted:
		return http.StatusNotFound
	case CodeIdentityConflict, CodeNonceReplay, CodeForgeSessionClosed, CodeClarifyTurnStale,
		CodeSkillNotForged, CodeErrUnknownRes, CodeErrResNotHeld:
		return http.StatusConflict
	case CodeGone, CodeAssetGone:
		return http.StatusGone
	case CodeErrTokenBudget, CodeErrAmountMismatch:
		return http.StatusUnprocessableEntity
	case CodeTooManySessions:
		return http.StatusTooManyRequests
	case CodeProviderUnavailable, CodeForgeQueueSaturated, CodeErrAmountSlotExhaust, CodeObjectStoreUnavail, CodeEmailUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// ErrorCode writes the standard error body using the §0.1 mapping.
func ErrorCode(w http.ResponseWriter, code, message string) {
	Error(w, StatusFor(code), code, message)
}

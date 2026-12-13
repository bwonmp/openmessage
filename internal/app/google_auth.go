package app

import (
	"errors"
	"fmt"
	"strings"
)

const googleAuthExpiredStatusMessage = "Google Messages session cookie expired; refreshing and reconnecting..."

// IsGoogleAuthExpiredError reports whether a Google Messages API error means
// the linked-device web cookies/session are no longer accepted by Google.
func IsGoogleAuthExpiredError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "http 401") ||
		strings.Contains(msg, "session_cookie_invalid") ||
		strings.Contains(msg, "session cookie expired") ||
		strings.Contains(msg, "invalid authentication credentials")
}

// ErrGoogleSendUnconfirmed marks a Google send that may have gone out: libgm
// gives up on a phone that stays silent, but the phone can still deliver the
// message later. Sending it again could deliver it twice.
var ErrGoogleSendUnconfirmed = errors.New("Google Messages did not confirm the send, so it may have gone out; check the thread before sending again")

// GoogleSendStepError classifies an error from the SendMessage request itself.
// Only an auth rejection proves the message was not accepted; anything else is
// marked ErrGoogleSendUnconfirmed. Don't use it for the lookup or upload that
// comes before a send: those failing means nothing was sent.
func GoogleSendStepError(err error) error {
	if err == nil || IsGoogleAuthExpiredError(err) || isGoogleAuthInvalid(err) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrGoogleSendUnconfirmed, err)
}

// HandleGoogleAuthExpiredError marks Google disconnected for auth-expiry errors
// so the reconnect watchdog can refresh cookies and reconnect. It deliberately
// does NOT clear the needs-repair flag: whether an expired session is
// recoverable depends on a cookie-refresh script being configured, and that
// decision lives in the watchdog (see planGoogleReconnect). Clearing it here
// would defeat the watchdog's back-off and, with no refresh script (e.g. the
// macOS app), spin a reconnect storm against Google's auth endpoint.
func (a *App) HandleGoogleAuthExpiredError(err error) bool {
	if !IsGoogleAuthExpiredError(err) {
		return false
	}
	a.Connected.Store(false)
	firstNotification := a.googleAuthExpired.CompareAndSwap(false, true)
	a.setGoogleLastError(googleAuthExpiredStatusMessage)
	a.emitStatusChange(false)
	a.Logger.Warn().Err(err).Msg("Google auth expired; marking disconnected")
	if firstNotification {
		a.reportGoogleLifecycleError(err)
	}
	return true
}

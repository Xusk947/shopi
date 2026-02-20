package ai

import (
	"strings"
	"unicode/utf8"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
)

// toValidUTF8 ensures s is valid UTF-8 for Gemini (proto rejects invalid UTF-8 in Part.text).
func toValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "\uFFFD")
}

// requireAuth checks if user is authenticated and returns error if not.
func requireAuth() error {
	if _, ok := auth.UserID(); !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}
	return nil
}

// trimHistoryToFit keeps the most recent turns so that systemLen + history + currentMsg ≤ maxRunes.
// Returns a slice of turns (oldest first) that fits; may be a sub-slice of history.
func trimHistoryToFit(history []ChatTurn, systemLen, currentLen, maxRunes int) []ChatTurn {
	budget := maxRunes - systemLen - currentLen
	if budget <= 0 {
		return nil
	}
	total := 0
	start := 0
	for i := len(history) - 1; i >= 0; i-- {
		turnLen := utf8.RuneCountInString(history[i].Content) + 50 // rough overhead per message
		if total+turnLen > budget {
			start = i + 1
			break
		}
		total += turnLen
		if i == 0 {
			start = 0
			break
		}
	}
	return history[start:]
}

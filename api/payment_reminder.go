package api

import (
	"encoding/json"
	"errors"
	"strings"
)

// paymentReminderMaxBytes caps the stored card: the logo travels inline as a
// data: URL, and the till refuses a logo over 300 KB (kashi-pos
// payment_reminder.go).
const paymentReminderMaxBytes = 320_000

// paymentReminderCard is the card's shape, as the till reads it.
type paymentReminderCard struct {
	Enabled           bool   `json:"enabled"`
	Logo              string `json:"logo"`
	Badge             string `json:"badge"`
	Title             string `json:"title"`
	Subtitle          string `json:"subtitle"`
	Message           string `json:"message"`
	LockSeconds       int64  `json:"lock_seconds"`
	PrintDelaySeconds int64  `json:"print_delay_seconds"`
	StopDate          string `json:"stop_date"` // YYYY-MM-DD, a note only
	// UnpaidSince (YYYY-MM-DD): the till counts "1 month and 11 days
	// unpaid" from it in place of Subtitle.
	UnpaidSince string `json:"unpaid_since"`
}

// validPaymentReminder checks a payment_reminder value before it is stored
// and sent to the tills: ” (off) or a card the till can read.
func validPaymentReminder(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	if len(raw) > paymentReminderMaxBytes {
		return errors.New("payment reminder: the logo is too big, use a picture under 300 KB")
	}
	var card paymentReminderCard
	if err := json.Unmarshal([]byte(raw), &card); err != nil {
		return errors.New("payment reminder: not a valid card")
	}
	return nil
}

// paymentReminderJSON is the stored form: ” when absent or unreadable.
func paymentReminderJSON(raw *string) string {
	if raw == nil || validPaymentReminder(*raw) != nil {
		return ""
	}
	return strings.TrimSpace(*raw)
}

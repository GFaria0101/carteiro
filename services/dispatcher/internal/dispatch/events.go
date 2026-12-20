package dispatch

import "time"

// OutboundEmail chega em email.outbound, publicado pela outbox da API.
type OutboundEmail struct {
	EventID     string    `json:"eventId"`
	MessageID   string    `json:"messageId"`
	Client      string    `json:"client"`
	To          string    `json:"to"`
	Subject     string    `json:"subject"`
	Text        string    `json:"text"`
	RequestedAt time.Time `json:"requestedAt"`
}

// Bounce chega em email.bounce, publicado pelo mailbox-worker ao ler um DSN via IMAP.
type Bounce struct {
	EventID    string    `json:"eventId"`
	MessageID  string    `json:"messageId"`
	Recipient  string    `json:"recipient"`
	Status     string    `json:"status"` // código DSN, ex.: 5.1.1
	Diagnostic string    `json:"diagnostic"`
	ReceivedAt time.Time `json:"receivedAt"`
}

// DeliveryEvent sai em email.delivery e é consumido pela API.
type DeliveryEvent struct {
	EventID    string    `json:"eventId"`
	MessageID  string    `json:"messageId"`
	Status     string    `json:"status"`
	SMTPCode   *int      `json:"smtpCode"`
	Attempts   int       `json:"attempts"`
	Detail     string    `json:"detail"`
	OccurredAt time.Time `json:"occurredAt"`
}

const (
	StatusPending    = "PENDING"
	StatusSent       = "SENT"
	StatusSuppressed = "SUPPRESSED"
	StatusFailed     = "FAILED"
	StatusBounced    = "BOUNCED"
)

func isFinal(status string) bool {
	return status == StatusSent || status == StatusSuppressed || status == StatusFailed || status == StatusBounced
}

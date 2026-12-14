package notification

import "context"

// MessageDTO represents a notification record owned by the notification module.
type MessageDTO struct {
	ID        string `json:"id"`
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
}

// Contract defines the public boundary of the notification module.
type Contract interface {
	Send(ctx context.Context, recipient, subject, body string) (*MessageDTO, error)
	List(ctx context.Context) ([]*MessageDTO, error)
}

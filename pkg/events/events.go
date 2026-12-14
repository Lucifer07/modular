package events

import "time"

// Integration event topics shared across modules.
// Modules publish and subscribe via platform/eventbus to stay decoupled and avoid circular imports.
const (
	TopicUserCreated = "user.created"
)

// UserCreatedEvent is emitted by the user module after a new user is persisted.
type UserCreatedEvent struct {
	UserID     string    `json:"user_id"`
	Email      string    `json:"email"`
	Name       string    `json:"name"`
	OccurredAt time.Time `json:"occurred_at"`
}

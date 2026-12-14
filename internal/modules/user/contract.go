package user

import "context"

// UserDTO is the public, serializable projection exposed to other modules.
type UserDTO struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// CreateUserRequest is the public command DTO for creating a user.
type CreateUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// Contract defines the public boundary of the user module.
// Other modules must depend only on this interface, never on internal/ packages.
type Contract interface {
	Create(ctx context.Context, req CreateUserRequest) (*UserDTO, error)
	GetByID(ctx context.Context, id string) (*UserDTO, error)
}

package user

import (
	"context"

	"github.com/Lucifer07/modular/internal/modules/user/internal/service"
)

type contractAdapter struct {
	svc *service.Service
}

func newContractAdapter(svc *service.Service) Contract {
	return &contractAdapter{svc: svc}
}

func (a *contractAdapter) Create(ctx context.Context, req CreateUserRequest) (*UserDTO, error) {
	u, err := a.svc.Create(ctx, req.Email, req.Name)
	if err != nil {
		return nil, err
	}
	return &UserDTO{ID: u.ID, Email: u.Email, Name: u.Name}, nil
}

func (a *contractAdapter) GetByID(ctx context.Context, id string) (*UserDTO, error) {
	u, err := a.svc.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &UserDTO{ID: u.ID, Email: u.Email, Name: u.Name}, nil
}

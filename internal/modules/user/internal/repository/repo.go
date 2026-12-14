package repository

import (
	"context"
	"sync"

	"github.com/Lucifer07/modular/internal/modules/user/internal/entity"
	"github.com/Lucifer07/modular/pkg/errors"
)

type UserRepository interface {
	Save(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id string) (*entity.User, error)
}

type memoryUserRepo struct {
	mu    sync.RWMutex
	users map[string]*entity.User
}

func NewUserRepository() UserRepository {
	return &memoryUserRepo{
		users: make(map[string]*entity.User),
	}
}

func (r *memoryUserRepo) Save(_ context.Context, user *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *user
	r.users[user.ID] = &copied
	return nil
}

func (r *memoryUserRepo) FindByID(_ context.Context, id string) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[id]
	if !ok {
		return nil, errors.ErrNotFound
	}
	copied := *u
	return &copied, nil
}

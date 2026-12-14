package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/Lucifer07/modular/internal/modules/user/internal/entity"
	"github.com/Lucifer07/modular/internal/modules/user/internal/repository"
	"github.com/Lucifer07/modular/internal/platform/database"
	"github.com/Lucifer07/modular/internal/platform/eventbus"
	"github.com/Lucifer07/modular/pkg/errors"
	"github.com/Lucifer07/modular/pkg/events"
)

type Service struct {
	repo   repository.UserRepository
	tx     database.Transactor
	bus    eventbus.Bus
	logger *zap.Logger
}

func New(repo repository.UserRepository, tx database.Transactor, bus eventbus.Bus, logger *zap.Logger) *Service {
	return &Service{
		repo:   repo,
		tx:     tx,
		bus:    bus,
		logger: logger,
	}
}

func (s *Service) Create(ctx context.Context, email, name string) (*entity.User, error) {
	if email == "" || name == "" {
		return nil, errors.ErrInvalidInput
	}

	u := &entity.User{
		ID:        uuid.NewString(),
		Email:     email,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.repo.Save(txCtx, u)
	}); err != nil {
		return nil, err
	}

	s.logger.Info("User created", zap.String("user_id", u.ID), zap.String("email", u.Email))

	// Publish integration event for decoupled downstream modules (e.g. notification).
	if err := s.bus.Publish(ctx, events.TopicUserCreated, events.UserCreatedEvent{
		UserID:     u.ID,
		Email:      u.Email,
		Name:       u.Name,
		OccurredAt: u.CreatedAt,
	}); err != nil {
		return nil, err
	}

	return u, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.User, error) {
	return s.repo.FindByID(ctx, id)
}

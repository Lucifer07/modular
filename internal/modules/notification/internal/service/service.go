package service

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Message struct {
	ID        string `json:"id"`
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
}

type Service struct {
	mu       sync.RWMutex
	messages []*Message
	logger   *zap.Logger
}

func New(logger *zap.Logger) *Service {
	return &Service{
		logger: logger,
	}
}

func (s *Service) Send(_ context.Context, recipient, subject, body string) (*Message, error) {
	msg := &Message{
		ID:        uuid.NewString(),
		Recipient: recipient,
		Subject:   subject,
		Body:      body,
	}

	s.mu.Lock()
	s.messages = append(s.messages, msg)
	s.mu.Unlock()

	s.logger.Info("Notification queued",
		zap.String("id", msg.ID),
		zap.String("recipient", recipient),
		zap.String("subject", subject),
	)

	return msg, nil
}

func (s *Service) List(_ context.Context) ([]*Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Message, len(s.messages))
	copy(out, s.messages)
	return out, nil
}

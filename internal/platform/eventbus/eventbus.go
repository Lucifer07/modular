package eventbus

import (
	"context"
	"sync"

	"go.uber.org/zap"
)

// Handler handles an event payload published to a topic.
type Handler func(ctx context.Context, payload any) error

// Bus defines an in-process pub/sub event bus for decoupled inter-module communication.
type Bus interface {
	Subscribe(topic string, handler Handler)
	Publish(ctx context.Context, topic string, payload any) error
	PublishAsync(ctx context.Context, topic string, payload any)
}

type inMemoryBus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
	logger   *zap.Logger
}

func New(logger *zap.Logger) Bus {
	return &inMemoryBus{
		handlers: make(map[string][]Handler),
		logger:   logger,
	}
}

func (b *inMemoryBus) Subscribe(topic string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[topic] = append(b.handlers[topic], handler)
}

func (b *inMemoryBus) Publish(ctx context.Context, topic string, payload any) error {
	b.mu.RLock()
	subs := append([]Handler(nil), b.handlers[topic]...)
	b.mu.RUnlock()

	for _, h := range subs {
		if err := h(ctx, payload); err != nil {
			b.logger.Error("eventbus handler failed",
				zap.String("topic", topic),
				zap.Error(err),
			)
			return err
		}
	}

	return nil
}

func (b *inMemoryBus) PublishAsync(ctx context.Context, topic string, payload any) {
	b.mu.RLock()
	subs := append([]Handler(nil), b.handlers[topic]...)
	b.mu.RUnlock()

	for _, h := range subs {
		go func(fn Handler) {
			if err := fn(ctx, payload); err != nil {
				b.logger.Error("eventbus async handler failed",
					zap.String("topic", topic),
					zap.Error(err),
				)
			}
		}(h)
	}
}

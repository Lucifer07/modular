package subscriber

import (
	"context"
	"fmt"

	"github.com/Lucifer07/modular/internal/modules/notification/internal/service"
	"github.com/Lucifer07/modular/internal/platform/eventbus"
	"github.com/Lucifer07/modular/pkg/events"
)

// Register subscribes notification to integration events without directly importing the producer module.
func Register(bus eventbus.Bus, svc *service.Service) {
	bus.Subscribe(events.TopicUserCreated, func(ctx context.Context, payload any) error {
		evt, ok := payload.(events.UserCreatedEvent)
		if !ok {
			return fmt.Errorf("unexpected payload type for %s: %T", events.TopicUserCreated, payload)
		}
		_, err := svc.Send(
			ctx,
			evt.Email,
			"Welcome!",
			fmt.Sprintf("Hello %s, your account (%s) is ready.", evt.Name, evt.UserID),
		)
		return err
	})
}

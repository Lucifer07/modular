package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Lucifer07/modular/internal/app"
	"github.com/Lucifer07/modular/internal/modules/notification"
	"github.com/Lucifer07/modular/internal/modules/user"
	"github.com/Lucifer07/modular/internal/platform/config"
)

// TestModularMonolithEndToEndFlow verifies:
// 1. Single fx.App boots cleanly with platform, modules, and gateway.
// 2. HTTP Gateway -> user module creates a user and emits UserCreatedEvent.
// 3. notification module receives UserCreatedEvent via platform/eventbus without importing user.
func TestModularMonolithEndToEndFlow(t *testing.T) {
	var (
		httpApp         *fiber.App
		notificationMod notification.Contract
	)

	fxApp := fx.New(
		fx.NopLogger,
		app.CoreOptions(config.Default()),
		fx.Populate(&httpApp, &notificationMod),
	)

	ctx := context.Background()
	require.NoError(t, fxApp.Start(ctx))
	t.Cleanup(func() {
		require.NoError(t, fxApp.Stop(ctx))
	})

	// 1. Health check
	resp, err := httpApp.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// 2. Create user via HTTP API
	body, err := json.Marshal(user.CreateUserRequest{
		Email: "alice@example.com",
		Name:  "Alice",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	createResp, err := httpApp.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, createResp.StatusCode)

	var created user.UserDTO
	require.NoError(t, json.NewDecoder(createResp.Body).Decode(&created))
	require.NotEmpty(t, created.ID)
	require.Equal(t, "alice@example.com", created.Email)

	// 3. Verify notification module received UserCreatedEvent via EventBus
	msgs, err := notificationMod.List(ctx)
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	require.Equal(t, "alice@example.com", msgs[0].Recipient)
	require.Equal(t, "Welcome!", msgs[0].Subject)
}

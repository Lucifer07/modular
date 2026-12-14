package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/Lucifer07/modular/internal/modules/notification/internal/service"
)

type HTTPHandler struct {
	svc *service.Service
}

func NewHTTPHandler(svc *service.Service) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

func (h *HTTPHandler) RegisterRoutes(router fiber.Router) {
	g := router.Group("/notifications")
	g.Get("/", h.list)
}

func (h *HTTPHandler) list(c *fiber.Ctx) error {
	items, err := h.svc.List(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(items)
}

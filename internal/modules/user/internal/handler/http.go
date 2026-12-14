package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/Lucifer07/modular/internal/modules/user/internal/service"
)

type createUserPayload struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type HTTPHandler struct {
	svc *service.Service
}

func NewHTTPHandler(svc *service.Service) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

func (h *HTTPHandler) RegisterRoutes(router fiber.Router) {
	g := router.Group("/users")
	g.Post("/", h.create)
	g.Get("/:id", h.getByID)
}

func (h *HTTPHandler) create(c *fiber.Ctx) error {
	var req createUserPayload
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	u, err := h.svc.Create(c.UserContext(), req.Email, req.Name)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(u)
}

func (h *HTTPHandler) getByID(c *fiber.Ctx) error {
	u, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(u)
}

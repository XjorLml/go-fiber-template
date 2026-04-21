package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/yourname/go-fiber-template/internal/domain"
	"github.com/yourname/go-fiber-template/pkg/response"
	"github.com/yourname/go-fiber-template/pkg/validator"
)

type UserHandler struct {
	service domain.UserService
}

func NewUserHandler(service domain.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// Register routes under an API group
func (h *UserHandler) Register(router fiber.Router, authMiddleware fiber.Handler) {
	users := router.Group("/users")

	// Public
	users.Post("/register", h.Register_)
	users.Post("/login", h.Login)

	// Protected
	users.Use(authMiddleware)
	users.Get("/", h.GetAll)
	users.Get("/me", h.Me)
	users.Get("/:id", h.GetByID)
	users.Put("/:id", h.Update)
	users.Delete("/:id", h.Delete)
}

// POST /users/register
func (h *UserHandler) Register_(c *fiber.Ctx) error {
	var req domain.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if errs := validator.Validate(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	user, err := h.service.Register(&req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, user)
}

// POST /users/login
func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req domain.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if errs := validator.Validate(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	auth, err := h.service.Login(&req)
	if err != nil {
		return response.Unauthorized(c)
	}

	return response.OK(c, auth)
}

// GET /users  (protected)
func (h *UserHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	users, total, err := h.service.GetAll(page, limit)
	if err != nil {
		return response.InternalError(c)
	}

	return response.Paginated(c, users, page, limit, total)
}

// GET /users/me  (protected)
func (h *UserHandler) Me(c *fiber.Ctx) error {
	id := c.Locals("userID").(uint)

	user, err := h.service.GetByID(id)
	if err != nil {
		return response.NotFound(c, "user")
	}

	return response.OK(c, user)
}

// GET /users/:id  (protected)
func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return response.BadRequest(c, "invalid user id")
	}

	user, err := h.service.GetByID(uint(id))
	if err != nil {
		return response.NotFound(c, "user")
	}

	return response.OK(c, user)
}

// PUT /users/:id  (protected)
func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return response.BadRequest(c, "invalid user id")
	}

	var req domain.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	if errs := validator.Validate(&req); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"errors":  errs,
		})
	}

	user, err := h.service.Update(uint(id), &req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.OK(c, user)
}

// DELETE /users/:id  (protected)
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return response.BadRequest(c, "invalid user id")
	}

	if err := h.service.Delete(uint(id)); err != nil {
		return response.NotFound(c, "user")
	}

	return response.OK(c, nil)
}

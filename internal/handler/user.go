package handler

import (
	"errors"
	"strconv"
	"strings"

	"ainyx/internal/models"
	"ainyx/internal/repository"
	"ainyx/internal/service"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	service *service.UserService
	log     *zap.Logger
}

func NewUserHandler(svc *service.UserService, log *zap.Logger) *UserHandler {
	return &UserHandler{service: svc, log: log}
}

func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	user, err := h.service.Create(c.Context(), req)
	if err != nil {
		return h.handleError(c, "create user", err)
	}

	h.log.Info("user created", zap.Int32("id", user.ID), zap.String("name", user.Name))
	return c.Status(fiber.StatusCreated).JSON(user)
}

func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}

	user, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, "get user", err)
	}

	return c.JSON(user)
}

func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	user, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		return h.handleError(c, "update user", err)
	}

	h.log.Info("user updated", zap.Int32("id", user.ID))
	return c.JSON(user)
}

func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return err
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, "delete user", err)
	}

	h.log.Info("user deleted", zap.Int32("id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) List(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))

	users, meta, err := h.service.List(c.Context(), page, pageSize)
	if err != nil {
		return h.handleError(c, "list users", err)
	}

	if meta != nil {
		return c.JSON(meta)
	}
	return c.JSON(users)
}

func (h *UserHandler) handleError(c *fiber.Ctx, action string, err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	case errors.Is(err, service.ErrValidation):
		msg := strings.TrimPrefix(err.Error(), "validation error: ")
		return fiber.NewError(fiber.StatusBadRequest, msg)
	default:
		h.log.Error("request failed", zap.String("action", action), zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "internal server error")
	}
}

func parseID(value string) (int32, error) {
	id, err := strconv.ParseInt(value, 10, 32)
	if err != nil || id <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid user id")
	}
	return int32(id), nil
}

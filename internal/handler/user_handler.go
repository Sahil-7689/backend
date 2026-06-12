package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"github.com/username/backend-ass/internal/logger"
	"github.com/username/backend-ass/internal/models"
	"github.com/username/backend-ass/internal/service"
)

type UserHandler struct {
	svc service.UserService
	log *zap.Logger
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
		log: logger.GetLogger(),
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "invalid request payload: "+err.Error())
	}

	res, err := h.svc.CreateUser(c.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrValidationError) {
			return h.sendError(c, fiber.StatusBadRequest, err.Error())
		}
		h.log.Error("Failed to create user", zap.Error(err))
		return h.sendError(c, fiber.StatusInternalServerError, "internal server error")
	}

	h.log.Info("user creation successful",
		zap.Int32("user_id", res.ID),
		zap.String("name", res.Name),
	)

	return c.Status(fiber.StatusCreated).JSON(res)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := h.parseIDParam(c)
	if err != nil {
		return h.sendError(c, fiber.StatusBadRequest, err.Error())
	}

	res, err := h.svc.GetUser(c.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.sendError(c, fiber.StatusNotFound, "user not found")
		}
		h.log.Error("Failed to retrieve user", zap.Int32("user_id", id), zap.Error(err))
		return h.sendError(c, fiber.StatusInternalServerError, "internal server error")
	}

	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	res, err := h.svc.ListUsers(c.Context())
	if err != nil {
		h.log.Error("Failed to list users", zap.Error(err))
		return h.sendError(c, fiber.StatusInternalServerError, "internal server error")
	}

	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := h.parseIDParam(c)
	if err != nil {
		return h.sendError(c, fiber.StatusBadRequest, err.Error())
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "invalid request payload: "+err.Error())
	}

	res, err := h.svc.UpdateUser(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.sendError(c, fiber.StatusNotFound, "user not found")
		}
		if errors.Is(err, service.ErrValidationError) {
			return h.sendError(c, fiber.StatusBadRequest, err.Error())
		}
		h.log.Error("Failed to update user", zap.Int32("user_id", id), zap.Error(err))
		return h.sendError(c, fiber.StatusInternalServerError, "internal server error")
	}

	h.log.Info("user update successful",
		zap.Int32("user_id", id),
	)

	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := h.parseIDParam(c)
	if err != nil {
		return h.sendError(c, fiber.StatusBadRequest, err.Error())
	}

	err = h.svc.DeleteUser(c.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.sendError(c, fiber.StatusNotFound, "user not found")
		}
		h.log.Error("Failed to delete user", zap.Int32("user_id", id), zap.Error(err))
		return h.sendError(c, fiber.StatusInternalServerError, "internal server error")
	}

	h.log.Info("user deletion successful",
		zap.Int32("user_id", id),
	)

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) parseIDParam(c *fiber.Ctx) (int32, error) {
	param := c.Params("id")
	val, err := strconv.ParseInt(param, 10, 32)
	if err != nil {
		return 0, errors.New("invalid 'id' parameter; must be an integer")
	}
	return int32(val), nil
}

func (h *UserHandler) sendError(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(fiber.Map{
		"error": message,
	})
}

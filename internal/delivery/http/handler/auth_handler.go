package handler

import (
	"github.com/gofiber/fiber/v2"

	"sso/internal/delivery/http/dto"
	"sso/internal/shared/clock"
	"sso/internal/shared/logger"
	"sso/internal/shared/messages"
	"sso/internal/shared/response"
	"sso/internal/usecase/auth"
)

// AuthHandler handles authentication HTTP requests
type AuthHandler struct {
	loginUseCase   *auth.LoginUseCase
	refreshUseCase *auth.RefreshTokenUseCase
	logoutUseCase  *auth.LogoutUseCase
	clock          clock.Clock
	errorMapper    ErrorMapper
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(
	loginUseCase *auth.LoginUseCase,
	refreshUseCase *auth.RefreshTokenUseCase,
	logoutUseCase *auth.LogoutUseCase,
	clock clock.Clock,
	errorMapper ErrorMapper,
) *AuthHandler {
	return &AuthHandler{
		loginUseCase:   loginUseCase,
		refreshUseCase: refreshUseCase,
		logoutUseCase:  logoutUseCase,
		clock:          clock,
		errorMapper:    errorMapper,
	}
}

// Login handles user login request
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	requestID := c.Get("X-Request-ID", "")

	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "login", messages.Get(messages.CodeInvalidInput))
	}

	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	if errorMapper, ok := h.errorMapper.(*ErrorMapperImpl); ok {
		log := errorMapper.logger.WithRequestID(requestID)
		log.Info("Login request received",
			logger.NewField(logger.FieldOperation, "login"),
			logger.NewField("email", req.Email),
			logger.NewField(logger.FieldIPAddress, ipAddress),
			logger.NewField(logger.FieldUserAgent, userAgent),
		)
	}

	resp, err := h.loginUseCase.Execute(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "login")
	}

	if errorMapper, ok := h.errorMapper.(*ErrorMapperImpl); ok {
		log := errorMapper.logger.WithRequestID(requestID)
		log.Info("Login request completed successfully",
			logger.NewField(logger.FieldOperation, "login"),
			logger.NewField("user_id", resp.UserID),
			logger.NewField("email", resp.Email),
			logger.NewField(logger.FieldIPAddress, ipAddress),
		)
	}

	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "login", resp)
	successResp.AddMessage(messages.Get(messages.CodeLoginSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// RefreshToken handles token refresh request
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	requestID := c.Get("X-Request-ID", "")

	var req dto.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "refresh_token", messages.Get(messages.CodeInvalidInput))
	}

	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	if errorMapper, ok := h.errorMapper.(*ErrorMapperImpl); ok {
		log := errorMapper.logger.WithRequestID(requestID)
		log.Info("Refresh token request received",
			logger.NewField(logger.FieldOperation, "refresh_token"),
			logger.NewField(logger.FieldIPAddress, ipAddress),
			logger.NewField(logger.FieldUserAgent, userAgent),
		)
	}

	resp, err := h.refreshUseCase.Execute(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "refresh_token")
	}

	if errorMapper, ok := h.errorMapper.(*ErrorMapperImpl); ok {
		log := errorMapper.logger.WithRequestID(requestID)
		log.Info("Refresh token request completed successfully",
			logger.NewField(logger.FieldOperation, "refresh_token"),
			logger.NewField("user_id", resp.UserID),
			logger.NewField(logger.FieldIPAddress, ipAddress),
		)
	}

	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "refresh_token", resp)
	successResp.AddMessage(messages.Get(messages.CodeRefreshSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// Logout handles user logout request
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	requestID := c.Get("X-Request-ID", "")

	var req dto.LogoutRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "logout", messages.Get(messages.CodeInvalidInput))
	}

	userID := c.Locals("user_id")
	if userID == nil {
		return h.sendError(c, fiber.StatusUnauthorized, "logout", messages.Get(messages.CodeUnauthorized))
	}

	userIDStr, ok := userID.(string)
	if !ok {
		return h.sendError(c, fiber.StatusInternalServerError, "logout", messages.Get(messages.CodeInternalError))
	}

	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	if errorMapper, ok := h.errorMapper.(*ErrorMapperImpl); ok {
		log := errorMapper.logger.WithRequestID(requestID)
		log.Info("Logout request received",
			logger.NewField(logger.FieldOperation, "logout"),
			logger.NewField(logger.FieldUserID, userIDStr),
			logger.NewField(logger.FieldIPAddress, ipAddress),
			logger.NewField(logger.FieldUserAgent, userAgent),
		)
	}

	err := h.logoutUseCase.Execute(c.Context(), userIDStr, req.RefreshToken, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "logout")
	}

	if errorMapper, ok := h.errorMapper.(*ErrorMapperImpl); ok {
		log := errorMapper.logger.WithRequestID(requestID)
		log.Info("Logout request completed successfully",
			logger.NewField(logger.FieldOperation, "logout"),
			logger.NewField(logger.FieldUserID, userIDStr),
			logger.NewField(logger.FieldIPAddress, ipAddress),
		)
	}

	var empty interface{}
	emptyPtr := &empty
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "logout", emptyPtr)
	successResp.AddMessage(messages.Get(messages.CodeLogoutSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// sendError sends error response
func (h *AuthHandler) sendError(c *fiber.Ctx, status int, operation string, message string) error {
	resp := response.NewError[interface{}](h.clock, status, operation, message)
	return c.Status(status).JSON(resp)
}

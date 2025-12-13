package handler

import (
	"github.com/gofiber/fiber/v2"

	"sso/internal/delivery/http/dto"
	"sso/internal/shared/clock"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/shared/response"
	"sso/internal/usecase/auth"
)

// AuthHandler handles authentication HTTP requests
type AuthHandler struct {
	baseHandler    *BaseHandler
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
		baseHandler:    NewBaseHandler(),
		loginUseCase:   loginUseCase,
		refreshUseCase: refreshUseCase,
		logoutUseCase:  logoutUseCase,
		clock:          clock,
		errorMapper:    errorMapper,
	}
}

// Login handles POST /auth/login
// @Summary User login
// @Description Authenticate user with email and password
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		resp := response.NewError[dto.AuthResponse](h.clock, fiber.StatusBadRequest, "login", domainerrors.PersianInvalidInput)
		return c.Status(fiber.StatusBadRequest).JSON(resp)
	}

	// Get IP and User-Agent
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Execute use case
	resp, err := h.loginUseCase.Execute(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "login")
	}

	// Return success response
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "login", resp)
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// RefreshToken handles POST /auth/refresh
// @Summary Refresh access token
// @Description Refresh access token using refresh token
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req dto.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		resp := response.NewError[dto.AuthResponse](h.clock, fiber.StatusBadRequest, "refresh_token", domainerrors.PersianInvalidInput)
		return c.Status(fiber.StatusBadRequest).JSON(resp)
	}

	// Get IP and User-Agent
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Execute use case
	resp, err := h.refreshUseCase.Execute(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "refresh_token")
	}

	// Return success response
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "refresh_token", resp)
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// Logout handles POST /auth/logout
// @Summary User logout
// @Description Revoke user session
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.LogoutRequest true "Logout request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req dto.LogoutRequest
	if err := c.BodyParser(&req); err != nil {
		resp := response.NewError[interface{}](h.clock, fiber.StatusBadRequest, "logout", domainerrors.PersianInvalidInput)
		return c.Status(fiber.StatusBadRequest).JSON(resp)
	}

	// Get user ID from context (should be set by auth middleware)
	userID := c.Locals("user_id")
	if userID == nil {
		resp := response.NewError[interface{}](h.clock, fiber.StatusUnauthorized, "logout", domainerrors.PersianUnauthorized)
		return c.Status(fiber.StatusUnauthorized).JSON(resp)
	}

	userIDStr, ok := userID.(string)
	if !ok {
		resp := response.NewError[interface{}](h.clock, fiber.StatusInternalServerError, "logout", domainerrors.PersianInternalError)
		return c.Status(fiber.StatusInternalServerError).JSON(resp)
	}

	// Get IP and User-Agent
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Execute use case
	err := h.logoutUseCase.Execute(c.Context(), userIDStr, req.RefreshToken, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "logout")
	}

	// Return success response
	var empty interface{}
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "logout", &empty)
	return c.Status(fiber.StatusOK).JSON(successResp)
}

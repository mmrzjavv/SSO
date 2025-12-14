package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/shared/clock"
	"sso/internal/shared/messages"
	"sso/internal/shared/response"
	"sso/internal/usecase/ports"
)

// AuthHandler handles HTTP requests for authentication endpoints
// It converts HTTP requests to service calls and formats responses
type AuthHandler struct {
	authService ports.AuthService
	userService ports.UserService
	clock       clock.Clock
	errorMapper ErrorMapper
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(
	authService ports.AuthService,
	userService ports.UserService,
	clock clock.Clock,
	errorMapper ErrorMapper,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
		clock:       clock,
		errorMapper: errorMapper,
	}
}

// Login handles POST /api/v1/auth/login
// It parses the login request, calls the auth service, and returns tokens
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	// Parse request body
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "login", messages.Get(messages.CodeInvalidInput))
	}

	// Extract client information for audit logging
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call authentication service
	resp, err := h.authService.Login(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "login")
	}

	// Return success response with tokens
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "login", resp)
	successResp.AddMessage(messages.Get(messages.CodeLoginSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// RefreshToken handles POST /api/v1/auth/refresh
// It validates the refresh token and returns new access/refresh tokens
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	// Parse request body
	var req dto.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "refresh_token", messages.Get(messages.CodeInvalidInput))
	}

	// Extract client information
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call authentication service to refresh tokens
	resp, err := h.authService.RefreshToken(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "refresh_token")
	}

	// Return success response with new tokens
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "refresh_token", resp)
	successResp.AddMessage(messages.Get(messages.CodeRefreshSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// Logout handles POST /api/v1/auth/logout
// It revokes the user's session (requires authentication)
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// Parse request body
	var req dto.LogoutRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "logout", messages.Get(messages.CodeInvalidInput))
	}

	// Get user ID from JWT middleware (set by RequireAuth middleware)
	userID := c.Locals("user_id")
	if userID == nil {
		return h.sendError(c, fiber.StatusUnauthorized, "logout", messages.Get(messages.CodeUnauthorized))
	}

	userIDStr, ok := userID.(string)
	if !ok {
		return h.sendError(c, fiber.StatusInternalServerError, "logout", messages.Get(messages.CodeInternalError))
	}

	// Extract client information
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call authentication service to logout
	err := h.authService.Logout(c.Context(), userIDStr, req.RefreshToken, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "logout")
	}

	// Return success response
	var empty interface{}
	emptyPtr := &empty
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "logout", emptyPtr)
	successResp.AddMessage(messages.Get(messages.CodeLogoutSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// GetProfile handles GET /api/v1/auth/me
// It returns the current user's data based on JWT token
func (h *AuthHandler) GetProfile(c *fiber.Ctx) error {
	// Get user ID from JWT middleware (set by RequireAuth middleware)
	userID := c.Locals("user_id")
	if userID == nil {
		return h.sendError(c, fiber.StatusUnauthorized, "get_profile", messages.Get(messages.CodeUnauthorized))
	}

	userIDStr, ok := userID.(string)
	if !ok {
		return h.sendError(c, fiber.StatusInternalServerError, "get_profile", messages.Get(messages.CodeInternalError))
	}

	// Parse UUID from string
	userUUID, err := uuid.Parse(userIDStr)
	if err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "get_profile", messages.Get(messages.CodeInvalidInput))
	}

	// Get user data from service
	user, err := h.userService.GetByID(c.Context(), userUUID)
	if err != nil {
		return h.errorMapper.MapError(c, err, "get_profile")
	}

	// Convert entity to DTO
	userResp := dto.UserResponse{
		ID:          user.ID.String(),
		Email:       user.Email,
		IsActive:    user.IsActive,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}

	// Return success response
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "get_profile", &userResp)
	successResp.AddMessage(messages.Get(messages.CodeGetProfileSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// sendError creates and sends an error response
func (h *AuthHandler) sendError(c *fiber.Ctx, status int, operation string, message string) error {
	resp := response.NewError[interface{}](h.clock, status, operation, message)
	return c.Status(status).JSON(resp)
}

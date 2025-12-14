package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/shared/clock"
	"sso/internal/shared/logger"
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
	logger      logger.Logger
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(
	authService ports.AuthService,
	userService ports.UserService,
	clock clock.Clock,
	errorMapper ErrorMapper,
	logger logger.Logger,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
		clock:       clock,
		errorMapper: errorMapper,
		logger:      logger,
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

	// Log successful login
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("Login successful",
		logger.NewField(logger.FieldOperation, "login"),
		logger.NewField(logger.FieldUserID, resp.UserID),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("mobile_number", req.MobileNumber),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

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

	// Log successful token refresh
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("Token refresh successful",
		logger.NewField(logger.FieldOperation, "refresh_token"),
		logger.NewField(logger.FieldUserID, resp.UserID),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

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

	// Log successful logout
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("Logout successful",
		logger.NewField(logger.FieldOperation, "logout"),
		logger.NewField(logger.FieldUserID, userIDStr),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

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

	// Log successful profile retrieval
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("Get profile successful",
		logger.NewField(logger.FieldOperation, "get_profile"),
		logger.NewField(logger.FieldUserID, userIDStr),
		logger.NewField(logger.FieldIPAddress, c.IP()),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	// Return success response
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "get_profile", &userResp)
	successResp.AddMessage(messages.Get(messages.CodeGetProfileSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// Register handles POST /api/v1/auth/register
// It validates user data, generates OTP, sends SMS, and stores OTP in Redis
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	// Parse request body
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "register", messages.Get(messages.CodeInvalidInput))
	}

	// Extract client information
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call registration service
	resp, err := h.authService.Register(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "register")
	}

	// Log successful registration initiation
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("Registration OTP sent successfully",
		logger.NewField(logger.FieldOperation, "register"),
		logger.NewField("mobile_number", req.MobileNumber),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	// Return success response
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "register", resp)
	successResp.AddMessage(messages.Get(messages.CodeOTPSentSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// VerifyOTP handles POST /api/v1/auth/verify-otp
// It verifies the OTP code and creates the user account
func (h *AuthHandler) VerifyOTP(c *fiber.Ctx) error {
	// Parse request body
	var req dto.VerifyOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "verify_otp", messages.Get(messages.CodeInvalidInput))
	}

	// Extract client information
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call OTP verification service
	resp, err := h.authService.VerifyOTP(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "verify_otp")
	}

	// Log successful OTP verification and user registration
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("OTP verification and user registration successful",
		logger.NewField(logger.FieldOperation, "verify_otp"),
		logger.NewField(logger.FieldUserID, resp.UserID),
		logger.NewField("mobile_number", req.MobileNumber),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	// Return success response
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "verify_otp", resp)
	successResp.AddMessage(messages.Get(messages.CodeUserRegisteredSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// SendOTPForLogin handles POST /api/v1/auth/send-otp
// It sends an OTP code to the user's mobile number for login
func (h *AuthHandler) SendOTPForLogin(c *fiber.Ctx) error {
	// Parse request body
	var req dto.SendOTPForLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "send_otp", messages.Get(messages.CodeInvalidInput))
	}

	// Extract client information
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call authentication service
	resp, err := h.authService.SendOTPForLogin(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "send_otp")
	}

	// Log successful OTP send for login
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("OTP sent for login successfully",
		logger.NewField(logger.FieldOperation, "send_otp"),
		logger.NewField("mobile_number", req.MobileNumber),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	// Return success response
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "send_otp", resp)
	successResp.AddMessage(messages.Get(messages.CodeOTPSentSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// LoginWithOTP handles POST /api/v1/auth/login-with-otp
// It authenticates a user using mobile number and OTP code
func (h *AuthHandler) LoginWithOTP(c *fiber.Ctx) error {
	// Parse request body
	var req dto.LoginWithOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "login_with_otp", messages.Get(messages.CodeInvalidInput))
	}

	// Extract client information
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call authentication service
	resp, err := h.authService.LoginWithOTP(c.Context(), req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "login_with_otp")
	}

	// Log successful OTP login
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("Login with OTP successful",
		logger.NewField(logger.FieldOperation, "login_with_otp"),
		logger.NewField(logger.FieldUserID, resp.UserID),
		logger.NewField("mobile_number", req.MobileNumber),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	// Return success response with tokens
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "login_with_otp", resp)
	successResp.AddMessage(messages.Get(messages.CodeLoginSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// ChangePassword handles POST /api/v1/auth/change-password
// It allows a user to change their own password (requires authentication)
func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	// Parse request body
	var req dto.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "change_password", messages.Get(messages.CodeInvalidInput))
	}

	// Get user ID from JWT middleware (set by RequireAuth middleware)
	userID := c.Locals("user_id")
	if userID == nil {
		return h.sendError(c, fiber.StatusUnauthorized, "change_password", messages.Get(messages.CodeUnauthorized))
	}

	userIDStr, ok := userID.(string)
	if !ok {
		return h.sendError(c, fiber.StatusInternalServerError, "change_password", messages.Get(messages.CodeInternalError))
	}

	// Extract client information
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call authentication service to change password
	err := h.authService.ChangePassword(c.Context(), userIDStr, req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "change_password")
	}

	// Log successful password change
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("Password change successful",
		logger.NewField(logger.FieldOperation, "change_password"),
		logger.NewField(logger.FieldUserID, userIDStr),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	// Return success response
	var empty interface{}
	emptyPtr := &empty
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "change_password", emptyPtr)
	successResp.AddMessage(messages.Get(messages.CodeChangePasswordSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// AdminChangePassword handles POST /api/v1/auth/admin/change-password
// It allows an admin to change any user's password (requires authentication)
func (h *AuthHandler) AdminChangePassword(c *fiber.Ctx) error {
	// Parse request body
	var req dto.AdminChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, fiber.StatusBadRequest, "admin_change_password", messages.Get(messages.CodeInvalidInput))
	}

	// Get admin user ID from JWT middleware (set by RequireAuth middleware)
	adminUserID := c.Locals("user_id")
	if adminUserID == nil {
		return h.sendError(c, fiber.StatusUnauthorized, "admin_change_password", messages.Get(messages.CodeUnauthorized))
	}

	adminUserIDStr, ok := adminUserID.(string)
	if !ok {
		return h.sendError(c, fiber.StatusInternalServerError, "admin_change_password", messages.Get(messages.CodeInternalError))
	}

	// Extract client information
	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	// Call authentication service to change password
	err := h.authService.AdminChangePassword(c.Context(), adminUserIDStr, req, ipAddress, userAgent)
	if err != nil {
		return h.errorMapper.MapError(c, err, "admin_change_password")
	}

	// Log successful admin password change
	requestID := c.Get("X-Request-ID", "")
	log := h.logger.WithRequestID(requestID)
	log.Info("Admin password change successful",
		logger.NewField(logger.FieldOperation, "admin_change_password"),
		logger.NewField("admin_user_id", adminUserIDStr),
		logger.NewField("target_user_id", req.UserID),
		logger.NewField(logger.FieldIPAddress, ipAddress),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	// Return success response
	var empty interface{}
	emptyPtr := &empty
	successResp := response.NewSuccess(h.clock, fiber.StatusOK, "admin_change_password", emptyPtr)
	successResp.AddMessage(messages.Get(messages.CodeAdminChangePasswordSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// sendError creates and sends an error response
func (h *AuthHandler) sendError(c *fiber.Ctx, status int, operation string, message string) error {
	resp := response.NewError[interface{}](h.clock, status, operation, message)
	return c.Status(status).JSON(resp)
}

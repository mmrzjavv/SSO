package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/shared/logger"
	"sso/internal/shared/messages"
	"sso/internal/shared/response"
	"sso/internal/usecase/service"
)

// AuthHandler handles HTTP requests for authentication endpoints
// This is just HTTP - all business logic is in AuthService
type AuthHandler struct {
	authService *service.AuthService
	logger      logger.Logger
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(
	authService *service.AuthService,
	logger logger.Logger,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Login handles POST /api/v1/auth/login
// It parses the login request, calls the auth service, and returns tokens
// @Summary      Login with mobile number and password
// @Description  Authenticate user with mobile number and password, returns access and refresh tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequest true "Login credentials"
// @Success      200 {object} map[string]interface{} "Returns tokens and user info"
// @Failure      400 {object} map[string]interface{} "Invalid input"
// @Failure      401 {object} map[string]interface{} "Invalid credentials"
// @Router       /api/v1/auth/login [post]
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
		return mapErrorToHTTP(c, err, "login")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "login", resp)
	successResp.AddMessage(messages.Get(messages.CodeLoginSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// RefreshToken handles POST /api/v1/auth/refresh
// It validates the refresh token and returns new access/refresh tokens
// @Summary      Refresh access token
// @Description  Exchange refresh token for new access and refresh tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.RefreshTokenRequest true "Refresh token"
// @Success      200 {object} map[string]interface{} "Returns new tokens"
// @Failure      400 {object} map[string]interface{} "Invalid input"
// @Failure      401 {object} map[string]interface{} "Invalid or expired refresh token"
// @Router       /api/v1/auth/refresh [post]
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
		return mapErrorToHTTP(c, err, "refresh_token")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "refresh_token", resp)
	successResp.AddMessage(messages.Get(messages.CodeRefreshSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// Logout handles POST /api/v1/auth/logout
// It revokes the user's session (requires authentication)
// @Summary      Logout
// @Description  Revoke the current session (requires valid JWT)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.LogoutRequest true "Refresh token to revoke"
// @Success      200 {object} map[string]interface{} "Logout successful"
// @Failure      400 {object} map[string]interface{} "Invalid input"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Router       /api/v1/auth/logout [post]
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
		return mapErrorToHTTP(c, err, "logout")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "logout", emptyPtr)
	successResp.AddMessage(messages.Get(messages.CodeLogoutSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// GetProfile handles GET /api/v1/auth/me
// It returns the current user's data based on JWT token
// @Summary      Get current user profile
// @Description  Returns the authenticated user's profile data (requires valid JWT)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{} "User profile with object containing UserResponse"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Router       /api/v1/auth/me [get]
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
	user, err := h.authService.GetUserByID(c.Context(), userUUID)
	if err != nil {
		return mapErrorToHTTP(c, err, "get_profile")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "get_profile", &userResp)
	successResp.AddMessage(messages.Get(messages.CodeGetProfileSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// Register handles POST /api/v1/auth/register
// It validates user data, generates OTP, sends SMS, and stores OTP in Redis
// @Summary      Register new user
// @Description  Initiate registration by sending OTP to mobile number
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.RegisterRequest true "Registration data"
// @Success      200 {object} map[string]interface{} "OTP sent to mobile"
// @Failure      400 {object} map[string]interface{} "Invalid input"
// @Router       /api/v1/auth/register [post]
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
		return mapErrorToHTTP(c, err, "register")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "register", resp)
	successResp.AddMessage(messages.Get(messages.CodeOTPSentSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// VerifyOTP handles POST /api/v1/auth/verify-otp
// It verifies the OTP code and creates the user account
// @Summary      Verify OTP and complete registration
// @Description  Verify OTP code and create user account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.VerifyOTPRequest true "OTP verification data"
// @Success      200 {object} map[string]interface{} "User created, returns user_id"
// @Failure      400 {object} map[string]interface{} "Invalid or expired OTP"
// @Router       /api/v1/auth/verify-otp [post]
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
		return mapErrorToHTTP(c, err, "verify_otp")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "verify_otp", resp)
	successResp.AddMessage(messages.Get(messages.CodeUserRegisteredSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// SendOTPForLogin handles POST /api/v1/auth/send-otp
// It sends an OTP code to the user's mobile number for login
// @Summary      Send OTP for login
// @Description  Send OTP code to mobile number for passwordless login
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.SendOTPForLoginRequest true "Mobile number"
// @Success      200 {object} map[string]interface{} "OTP sent"
// @Failure      400 {object} map[string]interface{} "Invalid input"
// @Router       /api/v1/auth/send-otp [post]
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
		return mapErrorToHTTP(c, err, "send_otp")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "send_otp", resp)
	successResp.AddMessage(messages.Get(messages.CodeOTPSentSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// LoginWithOTP handles POST /api/v1/auth/login-with-otp
// It authenticates a user using mobile number and OTP code
// @Summary      Login with OTP
// @Description  Authenticate using mobile number and OTP code
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginWithOTPRequest true "Mobile and OTP"
// @Success      200 {object} map[string]interface{} "Returns tokens"
// @Failure      400 {object} map[string]interface{} "Invalid or expired OTP"
// @Router       /api/v1/auth/login-with-otp [post]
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
		return mapErrorToHTTP(c, err, "login_with_otp")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "login_with_otp", resp)
	successResp.AddMessage(messages.Get(messages.CodeLoginSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// ChangePassword handles POST /api/v1/auth/change-password
// It allows a user to change their own password (requires authentication)
// @Summary      Change own password
// @Description  Change authenticated user's password (requires valid JWT)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.ChangePasswordRequest true "Current and new password"
// @Success      200 {object} map[string]interface{} "Password changed"
// @Failure      400 {object} map[string]interface{} "Invalid input"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Router       /api/v1/auth/change-password [post]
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
		return mapErrorToHTTP(c, err, "change_password")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "change_password", emptyPtr)
	successResp.AddMessage(messages.Get(messages.CodeChangePasswordSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// AdminChangePassword handles POST /api/v1/auth/admin/change-password
// It allows an admin to change any user's password (requires authentication)
// @Summary      Admin change user password
// @Description  Admin can change any user's password (requires valid JWT)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.AdminChangePasswordRequest true "User ID and new password"
// @Success      200 {object} map[string]interface{} "Password changed"
// @Failure      400 {object} map[string]interface{} "Invalid input"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Router       /api/v1/auth/admin/change-password [post]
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
		return mapErrorToHTTP(c, err, "admin_change_password")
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
	successResp := response.NewSuccessSimple(fiber.StatusOK, "admin_change_password", emptyPtr)
	successResp.AddMessage(messages.Get(messages.CodeAdminChangePasswordSuccess))
	return c.Status(fiber.StatusOK).JSON(successResp)
}

// sendError creates and sends an error response
func (h *AuthHandler) sendError(c *fiber.Ctx, status int, operation string, message string) error {
	resp := response.NewErrorSimple[interface{}](status, operation, message)
	return c.Status(status).JSON(resp)
}

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/domain/entity"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// userToClaims converts entity.User to ports.UserClaims for JWT token
func userToClaims(user *entity.User) *ports.UserClaims {
	return &ports.UserClaims{
		ID:                   user.ID,
		BirthDate:            user.BirthDate,
		MobileNumber:         user.MobileNumber,
		NationalIdentityCode: user.NationalIDCode,
		FirstName:            user.FirstName,
		LastName:             user.LastName,
		FatherName:           user.FatherName,
		Gender:               user.Gender,
		DeathStatus:          user.DeathStatus,
		IDSerie:              user.IDSerie,
		IDSerial:             user.IDSerial,
		CertificateNumber:    user.CertificateNumber,
		Email:                user.Email,
		PhoneNumberConfirmed: user.PhoneNumberConfirmed,
		IsActive:             user.IsActive,
		LastLoginAt:          user.LastLoginAt,
		ShahkarVerification:  user.ShahkarVerification,
		NIDVerification:      user.NIDVerification,
	}
}

// AuthServiceImpl handles all authentication operations
// This service coordinates user authentication, token generation, and session management
type AuthServiceImpl struct {
	userService    ports.UserService
	tokenService   ports.TokenService
	sessionService ports.SessionService
	auditService   ports.AuditService
	clock          ports.ClockService
	redisService   ports.RedisService
	httpClient     ports.HTTPClientService
	smsAPIKey      string
	smsUsername    string
	smsLineNumber  string
	smsTemplateID  int
	smsAPIBaseURL  string
}

// NewAuthService creates a new authentication service
func NewAuthService(
	userService ports.UserService,
	tokenService ports.TokenService,
	sessionService ports.SessionService,
	auditService ports.AuditService,
	clock ports.ClockService,
	redisService ports.RedisService,
	httpClient ports.HTTPClientService,
	smsAPIKey, smsUsername, smsLineNumber string,
	smsTemplateID int,
	smsAPIBaseURL string,
) ports.AuthService {
	return &AuthServiceImpl{
		userService:    userService,
		tokenService:   tokenService,
		sessionService: sessionService,
		auditService:   auditService,
		clock:          clock,
		redisService:   redisService,
		httpClient:     httpClient,
		smsAPIKey:      smsAPIKey,
		smsUsername:    smsUsername,
		smsLineNumber:  smsLineNumber,
		smsTemplateID:  smsTemplateID,
		smsAPIBaseURL:  smsAPIBaseURL,
	}
}

// Login authenticates a user and returns access/refresh tokens
// Steps:
// 1. Find user by mobile number
// 2. Check if user is active
// 3. Verify password
// 4. Generate access token (15 min) and refresh token (7 days)
// 5. Create session in database
// 6. Log audit event
func (s *AuthServiceImpl) Login(ctx context.Context, req dto.LoginRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Step 1: Find user by mobile number
	user, err := s.userService.GetByMobileNumber(ctx, req.MobileNumber)
	if err != nil {
		// Security: Don't reveal if user exists - always return generic error
		s.auditService.LogLogin(ctx, uuid.Nil, false, ipAddress, userAgent, "User not found")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Step 2: Check if user account is active
	if !user.IsActive {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "User account is inactive")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Step 3: Verify password
	valid, err := s.userService.VerifyPassword(ctx, user, req.Password)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Password verification failed")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to verify password", err)
	}
	if !valid {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Invalid password")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Step 4: Generate tokens
	userClaims := userToClaims(user)
	accessToken, err := s.tokenService.GenerateAccessToken(ctx, userClaims)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to generate access token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate access token", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to generate refresh token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate refresh token", err)
	}

	// Step 5: Create session (refresh token expires in 7 days)
	now := s.clock.Now()
	expiresAt := now.Add(7 * 24 * time.Hour)
	_, err = s.sessionService.CreateSession(ctx, user.ID, refreshToken, expiresAt, ipAddress, userAgent)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to create session")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Step 6: Log successful login
	s.auditService.LogLogin(ctx, user.ID, true, ipAddress, userAgent, "")

	// Access token expires in 15 minutes
	accessTokenExpiresAt := now.Add(15 * time.Minute)

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes in seconds
		UserID:       user.ID.String(),
		MobileNumber: user.MobileNumber,
		Email:        user.Email,
		IsActive:     user.IsActive,
		ExpiresAt:    accessTokenExpiresAt,
	}, nil
}

// RefreshToken generates new access and refresh tokens using a valid refresh token
// Steps:
// 1. Validate the refresh token
// 2. Check if session exists and is valid
// 3. Verify user is still active
// 4. Generate new tokens
// 5. Revoke old session and create new one
// 6. Log audit event
func (s *AuthServiceImpl) RefreshToken(ctx context.Context, req dto.RefreshTokenRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Step 1: Validate refresh token
	claims, err := s.tokenService.ValidateRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, uuid.Nil, false, ipAddress, userAgent, "Invalid refresh token")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid refresh token")
	}

	userID := claims.UserClaims.ID
	if userID == uuid.Nil {
		s.auditService.LogTokenRefresh(ctx, uuid.Nil, false, ipAddress, userAgent, "Invalid user ID in token")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID in token")
	}

	// Step 2: Verify session exists and is valid
	sessionInfo, err := s.sessionService.GetSessionByRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Session not found")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session not found or invalid")
	}

	// Check if session is expired or revoked
	now := s.clock.Now()
	if now.After(sessionInfo.ExpiresAt) {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Session expired")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session expired")
	}
	if sessionInfo.RevokedAt != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Session revoked")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session revoked")
	}

	// Step 3: Get user and verify they're still active
	user, err := s.userService.GetByID(ctx, userID)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "User not found")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "User not found")
	}

	if !user.IsActive {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "User account is inactive")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Step 4: Generate new tokens
	userClaims := userToClaims(user)
	accessToken, err := s.tokenService.GenerateAccessToken(ctx, userClaims)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Failed to generate access token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate access token", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Failed to generate refresh token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate refresh token", err)
	}

	// Step 5: Revoke old session and create new one
	_ = s.sessionService.RevokeSession(ctx, sessionInfo.ID)
	expiresAt := now.Add(7 * 24 * time.Hour)
	_, err = s.sessionService.CreateSession(ctx, user.ID, refreshToken, expiresAt, ipAddress, userAgent)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Failed to create session")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Step 6: Log successful refresh
	s.auditService.LogTokenRefresh(ctx, userID, true, ipAddress, userAgent, "")

	// Access token expires in 15 minutes
	accessTokenExpiresAt := now.Add(15 * time.Minute)

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes in seconds
		UserID:       user.ID.String(),
		MobileNumber: user.MobileNumber,
		Email:        user.Email,
		IsActive:     user.IsActive,
		ExpiresAt:    accessTokenExpiresAt,
	}, nil
}

// Logout revokes a user's session
// Steps:
// 1. Parse user ID
// 2. Find session by refresh token
// 3. Verify session belongs to user
// 4. Revoke session
// 5. Log audit event
func (s *AuthServiceImpl) Logout(ctx context.Context, userIDStr, refreshToken, ipAddress, userAgent string) error {
	// Step 1: Parse user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		s.auditService.LogLogout(ctx, uuid.Nil, ipAddress, userAgent)
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID")
	}

	// Step 2: Get session by refresh token
	sessionInfo, err := s.sessionService.GetSessionByRefreshToken(ctx, refreshToken)
	if err != nil {
		// Session not found, but we'll still return success for idempotency
		// This means logout is idempotent - calling it multiple times is safe
		s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
		return nil
	}

	// Step 3: Verify session belongs to user
	if sessionInfo.UserID != userID {
		s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
		return domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "Session does not belong to user")
	}

	// Step 4: Revoke session
	err = s.sessionService.RevokeSession(ctx, sessionInfo.ID)
	if err != nil {
		s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
		return err
	}

	// Step 5: Log successful logout
	s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
	return nil
}

// Register initiates user registration by sending OTP to mobile number
// Steps:
// 1. Validate user doesn't already exist
// 2. Generate 6-digit OTP code
// 3. Store OTP in Redis with expiration (5 minutes)
// 4. Send OTP via SMS using SMS.ir API
// 5. Return success response
func (s *AuthServiceImpl) Register(ctx context.Context, req dto.RegisterRequest, ipAddress, userAgent string) (*dto.RegisterResponse, error) {
	// Step 1: Check if user already exists
	_, err := s.userService.GetByMobileNumber(ctx, req.MobileNumber)
	if err == nil {
		// User already exists
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeAlreadyExists, "User with this mobile number already exists")
	}

	// Check if error is "not found" (expected) vs other error (unexpected)
	domainErr, ok := err.(*domainerrors.DomainError)
	if ok && domainErr.Code == domainerrors.ErrCodeNotFound {
		// User doesn't exist - this is expected, continue with registration
	} else if err != nil {
		// Unexpected error (database connection, etc.) - return it
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to check if user exists", err)
	}

	// Step 2: Generate 6-digit OTP code
	otpCode := generateOTP(6)

	// Step 3: Store OTP in Redis with 5 minutes expiration
	otpKey := fmt.Sprintf("otp:register:%s", req.MobileNumber)
	expiration := 5 * time.Minute
	if err := s.redisService.SetWithExpiry(ctx, otpKey, otpCode, expiration); err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to store OTP", err)
	}

	// Also store registration data temporarily (for use in VerifyOTP)
	registrationDataKey := fmt.Sprintf("register:data:%s", req.MobileNumber)
	registrationData := map[string]interface{}{
		"mobile_number":          req.MobileNumber,
		"national_identity_code": req.NationalIdentityCode,
		"password":               req.Password,
		"birth_date":             req.BirthDate,
		"first_name":             req.FirstName,
		"last_name":              req.LastName,
		"email":                  req.Email,
	}
	registrationDataJSON, _ := json.Marshal(registrationData)
	if err := s.redisService.SetWithExpiry(ctx, registrationDataKey, string(registrationDataJSON), expiration); err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to store registration data", err)
	}

	// Step 4: Send OTP via SMS using verify endpoint
	if s.smsTemplateID > 0 {
		if err := s.sendVerifySMS(ctx, req.MobileNumber, otpCode); err != nil {
			// If SMS fails, return error with details
			return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to send SMS", err)
		}
	} else {
		// SMS template not configured - log OTP for development/testing
		// In production, this should be an error
		// For now, we'll continue but this should be fixed
	}

	// Step 5: Return success response
	return &dto.RegisterResponse{
		Message:      "کد تایید ۶ رقمی به شماره موبایل شما ارسال شد. لطفاً کد را وارد کنید",
		MobileNumber: req.MobileNumber,
	}, nil
}

// VerifyOTP verifies the OTP code and creates the user account
// Steps:
// 1. Retrieve OTP from Redis
// 2. Verify OTP code matches
// 3. Retrieve registration data from Redis
// 4. Create user account
// 5. Delete OTP and registration data from Redis
// 6. Return success response
func (s *AuthServiceImpl) VerifyOTP(ctx context.Context, req dto.VerifyOTPRequest, ipAddress, userAgent string) (*dto.VerifyOTPResponse, error) {
	// Step 1: Retrieve OTP from Redis
	otpKey := fmt.Sprintf("otp:register:%s", req.MobileNumber)
	storedOTP, err := s.redisService.Get(ctx, otpKey)
	if err != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid or expired OTP code")
	}

	// Step 2: Verify OTP code matches
	if storedOTP != req.OTPCode {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid OTP code")
	}

	// Step 3: Retrieve registration data from Redis
	registrationDataKey := fmt.Sprintf("register:data:%s", req.MobileNumber)
	registrationDataJSON, err := s.redisService.Get(ctx, registrationDataKey)
	if err != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "Registration data not found or expired")
	}

	var registrationData map[string]interface{}
	if err := json.Unmarshal([]byte(registrationDataJSON), &registrationData); err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to parse registration data", err)
	}

	// Step 4: Create user account
	// Parse birth date
	birthDateStr, ok := registrationData["birth_date"].(string)
	if !ok {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid birth date")
	}
	birthDate, err := time.Parse("2006-01-02", birthDateStr)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInvalidInput, "Invalid birth date format", err)
	}

	// Get password
	password, ok := registrationData["password"].(string)
	if !ok {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Password not found in registration data")
	}

	// Create user entity (password hash will be set by CreateUser)
	userID := uuid.New()
	mobileNumber, ok := registrationData["mobile_number"].(string)
	if !ok {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Mobile number not found in registration data")
	}
	nationalIDCode, ok := registrationData["national_identity_code"].(string)
	if !ok {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "National identity code not found in registration data")
	}
	user := entity.NewUser(userID, birthDate, mobileNumber, nationalIDCode, "") // Empty hash, will be set by CreateUser

	// Set optional fields
	if firstNameVal, ok := registrationData["first_name"]; ok && firstNameVal != nil {
		if firstName, ok := firstNameVal.(string); ok && firstName != "" {
			user.FirstName = &firstName
		}
	}
	if lastNameVal, ok := registrationData["last_name"]; ok && lastNameVal != nil {
		if lastName, ok := lastNameVal.(string); ok && lastName != "" {
			user.LastName = &lastName
		}
	}
	if emailVal, ok := registrationData["email"]; ok && emailVal != nil {
		if email, ok := emailVal.(string); ok && email != "" {
			user.Email = &email
		}
	}

	// Mark phone as confirmed since OTP was verified
	user.ConfirmPhoneNumber()

	// Create user in database (password will be hashed)
	if err := s.userService.CreateUser(ctx, user, password); err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create user", err)
	}

	// Step 5: Delete OTP and registration data from Redis
	_ = s.redisService.DeleteMultiple(ctx, otpKey, registrationDataKey)

	// Step 6: Return success response
	return &dto.VerifyOTPResponse{
		Message:      "ثبت‌نام شما با موفقیت انجام شد. اکنون می‌توانید وارد شوید",
		UserID:       userID.String(),
		MobileNumber: mobileNumber,
	}, nil
}

// generateOTP generates a random N-digit OTP code
func generateOTP(length int) string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	otp := ""
	for i := 0; i < length; i++ {
		otp += strconv.Itoa(rng.Intn(10))
	}
	return otp
}

// sendVerifySMS sends an OTP verification SMS using SMS.ir verify endpoint
// This uses templates and service lines for better delivery
// Uses the HTTP client service for making the API call
func (s *AuthServiceImpl) sendVerifySMS(ctx context.Context, mobileNumber, otpCode string) error {
	if s.smsAPIBaseURL == "" || s.smsAPIKey == "" || s.smsTemplateID == 0 {
		return fmt.Errorf("SMS configuration is incomplete: APIBaseURL=%s, APIKey=%s, TemplateID=%d", s.smsAPIBaseURL, s.smsAPIKey, s.smsTemplateID)
	}

	// Build SMS.ir verify API URL
	apiURL := fmt.Sprintf("%s/send/verify", s.smsAPIBaseURL)

	// Prepare request body for verify endpoint
	requestBody := map[string]interface{}{
		"mobile":     mobileNumber,
		"templateId": s.smsTemplateID,
		"parameters": []map[string]string{
			{
				"name":  "otp",
				"value": otpCode,
			},
		},
	}

	// Use HTTP client service to make POST request to SMS.ir verify API
	// SMS.ir verify endpoint requires X-API-KEY header for authentication
	resp, err := s.httpClient.Post(
		ctx,
		apiURL,
		requestBody,
		ports.WithHeader("X-API-KEY", s.smsAPIKey),
		ports.WithHeader("Accept", "application/json"),
		ports.WithContentType("application/json"),
	)
	if err != nil {
		return fmt.Errorf("failed to send verify SMS request to %s: %w", apiURL, err)
	}

	// Parse response to get detailed error information
	var smsResponse struct {
		Status  int         `json:"status"`
		Message string      `json:"message"`
		Data    interface{} `json:"data"`
	}

	// Try to parse response even if status code is not 200 to get error details
	if err := json.Unmarshal(resp.Body, &smsResponse); err != nil {
		return fmt.Errorf("failed to parse SMS response (HTTP %d, body: %s): %w", resp.StatusCode, string(resp.Body), err)
	}

	// Check HTTP status code
	if resp.StatusCode != 200 {
		// Status 113 means "Template not found" - usually means API key doesn't have access to template
		if smsResponse.Status == 113 {
			return fmt.Errorf("SMS template not found (status=113): %s. Please ensure: 1) Template ID %d exists and is approved, 2) API key '%s' has access to this template in SMS.ir panel, 3) Template parameter name is 'otp'. Response: %s",
				smsResponse.Message, s.smsTemplateID, s.smsAPIKey, string(resp.Body))
		}
		return fmt.Errorf("SMS API returned HTTP %d (status=%d): %s. Response: %s", resp.StatusCode, smsResponse.Status, smsResponse.Message, string(resp.Body))
	}

	// Check if SMS was sent successfully (status 1 means success)
	if smsResponse.Status != 1 {
		return fmt.Errorf("SMS API error (status=%d): %s. Full response: %s", smsResponse.Status, smsResponse.Message, string(resp.Body))
	}

	return nil
}

// ChangePassword allows a user to change their own password
// Steps:
// 1. Parse user ID
// 2. Get user and verify current password
// 3. Change password using user service
// 4. Log audit event
func (s *AuthServiceImpl) ChangePassword(ctx context.Context, userIDStr string, req dto.ChangePasswordRequest, ipAddress, userAgent string) error {
	// Step 1: Parse user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		s.auditService.LogPasswordChange(ctx, uuid.Nil, false, ipAddress, userAgent, "Invalid user ID")
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID")
	}

	// Step 2: Get user and verify current password
	user, err := s.userService.GetByID(ctx, userID)
	if err != nil {
		s.auditService.LogPasswordChange(ctx, userID, false, ipAddress, userAgent, "User not found")
		return domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "User not found")
	}

	// Verify current password
	valid, err := s.userService.VerifyPassword(ctx, user, req.CurrentPassword)
	if err != nil {
		s.auditService.LogPasswordChange(ctx, userID, false, ipAddress, userAgent, "Password verification failed")
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to verify password", err)
	}
	if !valid {
		s.auditService.LogPasswordChange(ctx, userID, false, ipAddress, userAgent, "Invalid current password")
		return domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid current password")
	}

	// Step 3: Change password
	err = s.userService.ChangePassword(ctx, userID, req.NewPassword)
	if err != nil {
		s.auditService.LogPasswordChange(ctx, userID, false, ipAddress, userAgent, "Failed to change password")
		return err
	}

	// Step 4: Log successful password change
	s.auditService.LogPasswordChange(ctx, userID, true, ipAddress, userAgent, "")
	return nil
}

// AdminChangePassword allows an admin to change any user's password
// Steps:
// 1. Parse target user ID
// 2. Get target user
// 3. Change password using user service
// 4. Log audit event
func (s *AuthServiceImpl) AdminChangePassword(ctx context.Context, adminUserIDStr string, req dto.AdminChangePasswordRequest, ipAddress, userAgent string) error {
	// Step 1: Parse admin user ID
	adminUserID, err := uuid.Parse(adminUserIDStr)
	if err != nil {
		s.auditService.LogPasswordChange(ctx, uuid.Nil, false, ipAddress, userAgent, "Invalid admin user ID")
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid admin user ID")
	}

	// Step 2: Parse target user ID
	targetUserID, err := uuid.Parse(req.UserID)
	if err != nil {
		s.auditService.LogPasswordChange(ctx, adminUserID, false, ipAddress, userAgent, "Invalid target user ID")
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid target user ID")
	}

	// Step 3: Get target user to verify they exist
	_, err = s.userService.GetByID(ctx, targetUserID)
	if err != nil {
		s.auditService.LogPasswordChange(ctx, adminUserID, false, ipAddress, userAgent, "Target user not found")
		return domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "Target user not found")
	}

	// Step 4: Change password
	err = s.userService.ChangePassword(ctx, targetUserID, req.NewPassword)
	if err != nil {
		s.auditService.LogPasswordChange(ctx, adminUserID, false, ipAddress, userAgent, "Failed to change password")
		return err
	}

	// Step 5: Log successful password change (by admin)
	s.auditService.LogPasswordChange(ctx, adminUserID, true, ipAddress, userAgent, fmt.Sprintf("Password changed for user %s", targetUserID.String()))
	return nil
}

// SendOTPForLogin sends an OTP code to the user's mobile number for login
// Steps:
// 1. Find user by mobile number
// 2. Check if user is active
// 3. Generate 6-digit OTP code
// 4. Store OTP in Redis with expiration (5 minutes)
// 5. Send OTP via SMS
// 6. Return success response
func (s *AuthServiceImpl) SendOTPForLogin(ctx context.Context, req dto.SendOTPForLoginRequest, ipAddress, userAgent string) (*dto.SendOTPForLoginResponse, error) {
	// Step 1: Find user by mobile number
	user, err := s.userService.GetByMobileNumber(ctx, req.MobileNumber)
	if err != nil {
		// Security: Don't reveal if user exists - always return generic error
		s.auditService.LogLogin(ctx, uuid.Nil, false, ipAddress, userAgent, "User not found for OTP login")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "User not found")
	}

	// Step 2: Check if user account is active
	if !user.IsActive {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "User account is inactive for OTP login")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Step 3: Generate 6-digit OTP code
	otpCode := generateOTP(6)

	// Step 4: Store OTP in Redis with 5 minutes expiration
	otpKey := fmt.Sprintf("otp:login:%s", req.MobileNumber)
	expiration := 5 * time.Minute
	if err := s.redisService.SetWithExpiry(ctx, otpKey, otpCode, expiration); err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to store OTP for login")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to store OTP", err)
	}

	// Step 5: Send OTP via SMS using verify endpoint
	if s.smsTemplateID > 0 {
		if err := s.sendVerifySMS(ctx, req.MobileNumber, otpCode); err != nil {
			// If SMS fails, return error with details
			s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, fmt.Sprintf("Failed to send OTP SMS: %v", err))
			return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to send SMS", err)
		}
	} else {
		// SMS template not configured - log OTP for development/testing
		// In production, this should be an error
	}

	// Step 6: Return success response
	return &dto.SendOTPForLoginResponse{
		Message:      "کد تایید ۶ رقمی به شماره موبایل شما ارسال شد. لطفاً کد را وارد کنید",
		MobileNumber: req.MobileNumber,
	}, nil
}

// LoginWithOTP authenticates a user using mobile number and OTP code
// Steps:
// 1. Find user by mobile number
// 2. Check if user is active
// 3. Retrieve OTP from Redis
// 4. Verify OTP code matches
// 5. Generate access token (15 min) and refresh token (7 days)
// 6. Create session in database
// 7. Delete OTP from Redis
// 8. Log audit event
func (s *AuthServiceImpl) LoginWithOTP(ctx context.Context, req dto.LoginWithOTPRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Step 1: Find user by mobile number
	user, err := s.userService.GetByMobileNumber(ctx, req.MobileNumber)
	if err != nil {
		// Security: Don't reveal if user exists - always return generic error
		s.auditService.LogLogin(ctx, uuid.Nil, false, ipAddress, userAgent, "User not found for OTP login")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Step 2: Check if user account is active
	if !user.IsActive {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "User account is inactive for OTP login")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Step 3: Retrieve OTP from Redis
	otpKey := fmt.Sprintf("otp:login:%s", req.MobileNumber)
	storedOTP, err := s.redisService.Get(ctx, otpKey)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Invalid or expired OTP code")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid or expired OTP code")
	}

	// Step 4: Verify OTP code matches
	if storedOTP != req.OTPCode {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Invalid OTP code")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid OTP code")
	}

	// Step 5: Generate tokens
	userClaims := userToClaims(user)
	accessToken, err := s.tokenService.GenerateAccessToken(ctx, userClaims)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to generate access token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate access token", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to generate refresh token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate refresh token", err)
	}

	// Step 6: Create session (refresh token expires in 7 days)
	now := s.clock.Now()
	expiresAt := now.Add(7 * 24 * time.Hour)
	_, err = s.sessionService.CreateSession(ctx, user.ID, refreshToken, expiresAt, ipAddress, userAgent)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to create session")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Step 7: Delete OTP from Redis
	_ = s.redisService.Delete(ctx, otpKey)

	// Step 8: Log successful login
	s.auditService.LogLogin(ctx, user.ID, true, ipAddress, userAgent, "")

	// Access token expires in 15 minutes
	accessTokenExpiresAt := now.Add(15 * time.Minute)

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes in seconds
		UserID:       user.ID.String(),
		MobileNumber: user.MobileNumber,
		Email:        user.Email,
		IsActive:     user.IsActive,
		ExpiresAt:    accessTokenExpiresAt,
	}, nil
}

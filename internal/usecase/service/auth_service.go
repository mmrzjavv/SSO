package service

/*
AUTH SERVICE - THE CORE SSO LOGIC

This file contains ALL SSO business logic in ONE place:
- Login, Register, RefreshToken, Logout
- Token generation and validation
- Session management
- OTP/SMS handling
- Password changes
- Audit logging

FILE STRUCTURE:
- Lines 1-100:   Service struct definition and constructor
- Lines 100-600: Main public methods (Login, RefreshToken, Register, etc.)
- Lines 600-800: Private helper methods (generateTokens, createSession, sendVerifySMS, audit logging)

WHERE TO ADD NEW FEATURES:
- New SSO feature? → Add public method here (e.g., LoginWithEmail)
- Token logic? → Add near generateTokens() method
- Session logic? → Add near createSession() method
- OTP logic? → Add near sendVerifySMS() method

WHERE NOT TO ADD CODE:
- HTTP handling → internal/delivery/http/handler/
- Database queries → internal/infrastructure/persistence/
- Pure utility functions → internal/usecase/service/auth_helpers.go
- Business logic for OTHER domains → Create new service file

JUNIOR DEVELOPER GUIDE:
To understand Login flow:
1. Start at Login() method (line ~150)
2. Scroll down to see generateTokens() (line ~600)
3. Scroll down to see createSession() (line ~650)
4. Scroll down to see logLoginEvent() (line ~700)
Everything is in THIS file - no jumping between files needed!
*/

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/domain"
	"sso/internal/domain/entity"
	"sso/internal/domain/repository"
	"sso/internal/infrastructure/audit"
	"sso/internal/infrastructure/http"
	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/security"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// ============================================================================
// CONSTANTS - All magic values defined here for clarity
// ============================================================================

const (
	// Token expiration durations
	accessTokenExpiration  = 15 * time.Minute
	refreshTokenExpiration = 7 * 24 * time.Hour
	accessTokenExpiresIn   = 900 // seconds (15 minutes)

	// OTP configuration
	otpLength             = 6
	otpExpiration         = 5 * time.Minute
	otpKeyPrefix          = "otp"
	registerDataKeyPrefix = "register:data"

	// Date format
	dateLayout = "2006-01-02"

	// HTTP/Token constants
	tokenTypeBearer = "Bearer"

	// SMS API status codes
	smsHTTPStatusOK           = 200
	smsStatusSuccess          = 1
	smsStatusTemplateNotFound = 113
)

// AuthService is THE core SSO service that handles all authentication logic
// This is where all the SSO business logic lives - login, register, tokens, sessions
type AuthService struct {
	// Direct dependencies - no intermediate services
	userRepo       repository.UserRepository
	sessionRepo    repository.SessionRepository
	auditLogger    *sqlserver.AuditLogger // Concrete type, not interface
	jwtService     *security.JWTServiceRS256
	passwordHasher *security.Argon2idHasher
	redisService   ports.RedisService
	httpClient     *http.Client // Concrete type, not interface

	// Configuration
	jwtIssuer     string
	jwtAudience   string
	smsAPIKey     string
	smsUsername   string
	smsLineNumber string
	smsTemplateID int
	smsAPIBaseURL string
}

// NewAuthService creates the single core SSO service
func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	auditLogger *sqlserver.AuditLogger,
	jwtService *security.JWTServiceRS256,
	passwordHasher *security.Argon2idHasher,
	redisService ports.RedisService,
	httpClient *http.Client,
	jwtIssuer, jwtAudience string,
	smsAPIKey, smsUsername, smsLineNumber string,
	smsTemplateID int,
	smsAPIBaseURL string,
) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		sessionRepo:    sessionRepo,
		auditLogger:    auditLogger,
		jwtService:     jwtService,
		passwordHasher: passwordHasher,
		redisService:   redisService,
		httpClient:     httpClient,
		jwtIssuer:      jwtIssuer,
		jwtAudience:    jwtAudience,
		smsAPIKey:      smsAPIKey,
		smsUsername:    smsUsername,
		smsLineNumber:  smsLineNumber,
		smsTemplateID:  smsTemplateID,
		smsAPIBaseURL:  smsAPIBaseURL,
	}
}

// ============================================================================
// PUBLIC METHODS - Main SSO flows
// ============================================================================

// Login authenticates a user with mobile number and password
func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Find user by mobile number
	user, err := s.userRepo.GetByMobileNumber(req.MobileNumber)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), uuid.Nil, false, ipAddress, userAgent, "User not found")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, "User account is inactive")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Verify password
	if !s.passwordHasher.Verify(user.PasswordHash, req.Password) {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, "Invalid password")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Generate tokens
	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, fmt.Sprintf("Failed to generate tokens: %v", err))
		})
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate tokens", err)
	}

	// Create session
	now := time.Now()
	expiresAt := now.Add(refreshTokenExpiration)
	if err := s.createSession(user.ID, refreshToken, expiresAt, ipAddress, userAgent); err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, fmt.Sprintf("Failed to create session: %v", err))
		})
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Log successful login asynchronously (fire-and-forget)
	// We do this in the background so the user gets an instant response
	runAsync(func() {
		s.logLoginEvent(context.Background(), user.ID, true, ipAddress, userAgent, "")
	})

	accessTokenExpiresAt := now.Add(accessTokenExpiration)

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    accessTokenExpiresIn,
		UserID:       user.ID.String(),
		MobileNumber: user.MobileNumber,
		Email:        user.Email,
		IsActive:     user.IsActive,
		ExpiresAt:    accessTokenExpiresAt,
	}, nil
}

// RefreshToken generates new access and refresh tokens using a valid refresh token
func (s *AuthService) RefreshToken(ctx context.Context, req dto.RefreshTokenRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Validate refresh token
	claims, err := s.jwtService.Verify(req.RefreshToken)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), uuid.Nil, false, ipAddress, userAgent, "Invalid refresh token")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid refresh token")
	}

	userID := claims.UserClaims.ID
	if userID == uuid.Nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), uuid.Nil, false, ipAddress, userAgent, "Invalid user ID in token")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID in token")
	}

	// Check expiration
	now := time.Now()
	if now.After(claims.ExpiresAt) {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, "Refresh token expired")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Refresh token expired")
	}

	// Verify session exists and is valid
	refreshTokenHash := hashToken(req.RefreshToken)
	session, err := s.sessionRepo.GetByRefreshTokenHash(refreshTokenHash)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, "Session not found")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session not found or invalid")
	}

	// Check if session is expired or revoked
	if now.After(session.ExpiresAt) {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, "Session expired")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session expired")
	}
	if session.RevokedAt != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, "Session revoked")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session revoked")
	}

	// Get user and verify they're still active
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, "User not found")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "User not found")
	}

	if !user.IsActive {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, "User account is inactive")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Generate new tokens
	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, fmt.Sprintf("Failed to generate tokens: %v", err))
		})
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate tokens", err)
	}

	// Revoke old session and create new one
	if err := s.sessionRepo.RevokeByID(session.ID); err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, fmt.Sprintf("Failed to revoke old session: %v", err))
		})
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to revoke old session", err)
	}
	expiresAt := now.Add(refreshTokenExpiration)
	if err := s.createSession(user.ID, refreshToken, expiresAt, ipAddress, userAgent); err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logTokenRefreshEvent(context.Background(), userID, false, ipAddress, userAgent, fmt.Sprintf("Failed to create session: %v", err))
		})
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Log successful refresh asynchronously (fire-and-forget)
	// We do this in the background so the user gets an instant response
	runAsync(func() {
		s.logTokenRefreshEvent(context.Background(), userID, true, ipAddress, userAgent, "")
	})

	accessTokenExpiresAt := now.Add(accessTokenExpiration)

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    accessTokenExpiresIn,
		UserID:       user.ID.String(),
		MobileNumber: user.MobileNumber,
		Email:        user.Email,
		IsActive:     user.IsActive,
		ExpiresAt:    accessTokenExpiresAt,
	}, nil
}

// Logout revokes a user's session
func (s *AuthService) Logout(ctx context.Context, userIDStr, refreshToken, ipAddress, userAgent string) error {
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		// Log asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLogoutEvent(context.Background(), uuid.Nil, ipAddress, userAgent)
		})
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID")
	}

	// Get session by refresh token
	refreshTokenHash := hashToken(refreshToken)
	session, err := s.sessionRepo.GetByRefreshTokenHash(refreshTokenHash)
	if err != nil {
		// Session not found, but we'll still return success for idempotency
		// Log asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLogoutEvent(context.Background(), userID, ipAddress, userAgent)
		})
		return nil
	}

	// Verify session belongs to user
	if session.UserID != userID {
		// Log asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLogoutEvent(context.Background(), userID, ipAddress, userAgent)
		})
		return domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "Session does not belong to user")
	}

	// Revoke session
	if err := s.sessionRepo.RevokeByID(session.ID); err != nil {
		// Log asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLogoutEvent(context.Background(), userID, ipAddress, userAgent)
		})
		return err
	}

	// Log successful logout asynchronously (fire-and-forget)
	// We do this in the background so the user gets an instant response
	runAsync(func() {
		s.logLogoutEvent(context.Background(), userID, ipAddress, userAgent)
	})
	return nil
}

// Register initiates user registration by sending OTP to mobile number
func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest, ipAddress, userAgent string) (*dto.RegisterResponse, error) {
	// Check if user already exists (normalize mobile for consistent lookup)
	mobileNorm := normalizeMobileNumber(req.MobileNumber)
	_, err := s.userRepo.GetByMobileNumber(mobileNorm)
	if err == nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeAlreadyExists, "User with this mobile number already exists")
	}

	// If error is not "not found", it's an unexpected error
	if err != nil {
		// Check if it's sql.ErrNoRows (user doesn't exist - expected case)
		if errors.Is(err, sql.ErrNoRows) {
			// User doesn't exist - this is expected, continue with registration
		} else {
			// Check if it's a DomainError with NotFound code
			domainErr, ok := err.(*domainerrors.DomainError)
			if !ok || domainErr.Code != domainerrors.ErrCodeNotFound {
				// Unexpected error (not "not found")
				return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to check if user exists", err)
			}
			// User doesn't exist - this is expected, continue with registration
		}
	}

	// Generate OTP code
	otpCode := generateOTP(otpLength)

	// Store OTP in Redis (use normalized mobile for consistent key lookup)
	otpKey := fmt.Sprintf("%s:register:%s", otpKeyPrefix, mobileNorm)
	if err := s.redisService.SetWithExpiry(ctx, otpKey, otpCode, otpExpiration); err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to store OTP", err)
	}

	// Store registration data temporarily
	registrationDataKey := fmt.Sprintf("%s:%s", registerDataKeyPrefix, mobileNorm)
	registrationData := map[string]interface{}{
		"mobile_number":          mobileNorm,
		"national_identity_code": req.NationalIdentityCode,
		"password":               req.Password,
		"birth_date":             req.BirthDate,
		"first_name":             req.FirstName,
		"last_name":              req.LastName,
		"email":                  req.Email,
	}
	registrationDataJSON, err := json.Marshal(registrationData)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to marshal registration data", err)
	}
	if err := s.redisService.SetWithExpiry(ctx, registrationDataKey, string(registrationDataJSON), otpExpiration); err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to store registration data", err)
	}

	// Send OTP via SMS asynchronously (fire-and-forget)
	// We send the SMS in the background so the user gets an instant response.
	// Note: We use context.Background() because the request context 'ctx' dies
	// when we return the response to the user.
	if s.smsTemplateID > 0 {
		runAsync(func() {
			_ = s.sendVerifySMS(context.Background(), req.MobileNumber, otpCode)
		})
	}

	resp := &dto.RegisterResponse{
		Message:      "کد تایید ۶ رقمی به شماره موبایل شما ارسال شد. لطفاً کد را وارد کنید",
		MobileNumber: req.MobileNumber,
	}
	if os.Getenv("DEBUG_OTP") == "1" {
		resp.OtpCode = &otpCode
	}
	return resp, nil
}

// VerifyOTP verifies the OTP code and creates the user account
func (s *AuthService) VerifyOTP(ctx context.Context, req dto.VerifyOTPRequest, ipAddress, userAgent string) (*dto.VerifyOTPResponse, error) {
	// Retrieve OTP from Redis (use normalized mobile - must match Register)
	mobileNorm := normalizeMobileNumber(req.MobileNumber)
	otpKey := fmt.Sprintf("%s:register:%s", otpKeyPrefix, mobileNorm)
	storedOTP, err := s.redisService.Get(ctx, otpKey)
	if err != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid or expired OTP code")
	}

	// Verify OTP code matches (trim spaces - user may copy/paste from SMS)
	otpCode := strings.TrimSpace(req.OTPCode)
	if storedOTP != otpCode {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid OTP code")
	}

	// Retrieve registration data from Redis
	registrationDataKey := fmt.Sprintf("%s:%s", registerDataKeyPrefix, mobileNorm)
	registrationDataJSON, err := s.redisService.Get(ctx, registrationDataKey)
	if err != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "Registration data not found or expired")
	}

	var registrationData map[string]interface{}
	if err := json.Unmarshal([]byte(registrationDataJSON), &registrationData); err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to parse registration data", err)
	}

	// Extract required fields using helper function
	birthDateStr, err := getStringField(registrationData, "birth_date", "birth date")
	if err != nil {
		return nil, err
	}
	birthDate, err := time.Parse(dateLayout, birthDateStr)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInvalidInput, "Invalid birth date format", err)
	}

	password, err := getStringField(registrationData, "password", "password")
	if err != nil {
		return nil, err
	}

	mobileNumber, err := getStringField(registrationData, "mobile_number", "mobile number")
	if err != nil {
		return nil, err
	}

	nationalIDCode, err := getStringField(registrationData, "national_identity_code", "national identity code")
	if err != nil {
		return nil, err
	}

	// Create user entity
	userID := uuid.New()
	user := entity.NewUser(userID, birthDate, mobileNumber, nationalIDCode, "")

	// Set optional fields using helper function
	user.FirstName = getOptionalStringField(registrationData, "first_name")
	user.LastName = getOptionalStringField(registrationData, "last_name")
	user.Email = getOptionalStringField(registrationData, "email")

	// Mark phone as confirmed since OTP was verified
	user.ConfirmPhoneNumber()

	// Hash password and create user
	passwordHash, err := s.passwordHasher.Hash(password)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to hash password", err)
	}
	user.PasswordHash = passwordHash

	if err := s.userRepo.Create(user); err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create user", err)
	}

	// Delete OTP and registration data from Redis
	if err := s.redisService.DeleteMultiple(ctx, otpKey, registrationDataKey); err != nil {
		// Log error but don't fail the registration (data is already created)
		// This is a cleanup operation, not critical to the registration success
		// We do this in the background so the user gets an instant response
		runAsync(func() {
			_ = s.auditLogger.LogEvent(context.Background(), audit.AuditEvent{
				ID:        uuid.New(),
				Action:    "verify_otp",
				Resource:  "auth",
				Success:   true,
				IPAddress: ipAddress,
				UserAgent: userAgent,
				Error:     fmt.Sprintf("Failed to cleanup Redis keys after registration: %v", err),
				Timestamp: time.Now(),
			})
		})
	}

	return &dto.VerifyOTPResponse{
		Message:      "ثبت‌نام شما با موفقیت انجام شد. اکنون می‌توانید وارد شوید",
		UserID:       userID.String(),
		MobileNumber: mobileNumber,
	}, nil
}

// SendOTPForLogin sends an OTP code to the user's mobile number for login
func (s *AuthService) SendOTPForLogin(ctx context.Context, req dto.SendOTPForLoginRequest, ipAddress, userAgent string) (*dto.SendOTPForLoginResponse, error) {
	// Find user by mobile number (normalize for consistent lookup)
	mobileNorm := normalizeMobileNumber(req.MobileNumber)
	user, err := s.userRepo.GetByMobileNumber(mobileNorm)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), uuid.Nil, false, ipAddress, userAgent, "User not found for OTP login")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "User not found")
	}

	// Check if user account is active
	if !user.IsActive {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, "User account is inactive for OTP login")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Generate OTP code
	otpCode := generateOTP(otpLength)

	// Store OTP in Redis
	otpKey := fmt.Sprintf("%s:login:%s", otpKeyPrefix, mobileNorm)
	if err := s.redisService.SetWithExpiry(ctx, otpKey, otpCode, otpExpiration); err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, "Failed to store OTP for login")
		})
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to store OTP", err)
	}

	// Send OTP via SMS asynchronously (fire-and-forget)
	// We send the SMS in the background so the user gets an instant response.
	// Note: We use context.Background() because the request context 'ctx' dies
	// when we return the response to the user.
	if s.smsTemplateID > 0 {
		runAsync(func() {
			// If SMS fails, we log it but don't fail the request (OTP is already stored in Redis)
			if err := s.sendVerifySMS(context.Background(), req.MobileNumber, otpCode); err != nil {
				// Log SMS failure asynchronously
				runAsync(func() {
					s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, fmt.Sprintf("Failed to send OTP SMS: %v", err))
				})
			}
		})
	}

	return &dto.SendOTPForLoginResponse{
		Message:      "کد تایید ۶ رقمی به شماره موبایل شما ارسال شد. لطفاً کد را وارد کنید",
		MobileNumber: req.MobileNumber,
	}, nil
}

// LoginWithOTP authenticates a user using mobile number and OTP code
func (s *AuthService) LoginWithOTP(ctx context.Context, req dto.LoginWithOTPRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Find user by mobile number (normalize for consistent lookup)
	mobileNorm := normalizeMobileNumber(req.MobileNumber)
	user, err := s.userRepo.GetByMobileNumber(mobileNorm)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), uuid.Nil, false, ipAddress, userAgent, "User not found for OTP login")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Check if user account is active
	if !user.IsActive {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, "User account is inactive for OTP login")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Retrieve OTP from Redis (use normalized mobile - must match SendOTPForLogin)
	otpKey := fmt.Sprintf("%s:login:%s", otpKeyPrefix, mobileNorm)
	storedOTP, err := s.redisService.Get(ctx, otpKey)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, "Invalid or expired OTP code")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid or expired OTP code")
	}

	// Verify OTP code matches (trim spaces - user may copy/paste from SMS)
	otpCode := strings.TrimSpace(req.OTPCode)
	if storedOTP != otpCode {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, "Invalid OTP code")
		})
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid OTP code")
	}

	// Generate tokens
	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, fmt.Sprintf("Failed to generate tokens: %v", err))
		})
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate tokens", err)
	}

	// Create session
	now := time.Now()
	expiresAt := now.Add(refreshTokenExpiration)
	if err := s.createSession(user.ID, refreshToken, expiresAt, ipAddress, userAgent); err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logLoginEvent(context.Background(), user.ID, false, ipAddress, userAgent, fmt.Sprintf("Failed to create session: %v", err))
		})
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Delete OTP from Redis (best effort - don't fail login if cleanup fails)
	if err := s.redisService.Delete(ctx, otpKey); err != nil {
		// Log cleanup failure asynchronously (fire-and-forget)
		runAsync(func() {
			_ = s.auditLogger.LogEvent(context.Background(), audit.AuditEvent{
				ID:        uuid.New(),
				Action:    "login_with_otp",
				Resource:  "auth",
				Success:   true,
				IPAddress: ipAddress,
				UserAgent: userAgent,
				Error:     fmt.Sprintf("Failed to cleanup OTP from Redis: %v", err),
				Timestamp: time.Now(),
			})
		})
	}

	// Log successful login asynchronously (fire-and-forget)
	// We do this in the background so the user gets an instant response
	runAsync(func() {
		s.logLoginEvent(context.Background(), user.ID, true, ipAddress, userAgent, "")
	})

	accessTokenExpiresAt := now.Add(accessTokenExpiration)

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    accessTokenExpiresIn,
		UserID:       user.ID.String(),
		MobileNumber: user.MobileNumber,
		Email:        user.Email,
		IsActive:     user.IsActive,
		ExpiresAt:    accessTokenExpiresAt,
	}, nil
}

// ChangePassword allows a user to change their own password
func (s *AuthService) ChangePassword(ctx context.Context, userIDStr string, req dto.ChangePasswordRequest, ipAddress, userAgent string) error {
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), uuid.Nil, false, ipAddress, userAgent, "Invalid user ID")
		})
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID")
	}

	// Get user and verify current password
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), userID, false, ipAddress, userAgent, "User not found")
		})
		return domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "User not found")
	}

	// Verify current password
	if !s.passwordHasher.Verify(user.PasswordHash, req.CurrentPassword) {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), userID, false, ipAddress, userAgent, "Invalid current password")
		})
		return domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid current password")
	}

	// Hash new password
	passwordHash, err := s.passwordHasher.Hash(req.NewPassword)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), userID, false, ipAddress, userAgent, "Failed to hash password")
		})
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to hash password", err)
	}

	// Update password
	user.PasswordHash = passwordHash
	if err := s.userRepo.Update(user); err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), userID, false, ipAddress, userAgent, "Failed to update password")
		})
		return err
	}

	// Log successful password change asynchronously (fire-and-forget)
	// We do this in the background so the user gets an instant response
	runAsync(func() {
		s.logPasswordChangeEvent(context.Background(), userID, true, ipAddress, userAgent, "")
	})
	return nil
}

// AdminChangePassword allows an admin to change any user's password
func (s *AuthService) AdminChangePassword(ctx context.Context, adminUserIDStr string, req dto.AdminChangePasswordRequest, ipAddress, userAgent string) error {
	adminUserID, err := uuid.Parse(adminUserIDStr)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), uuid.Nil, false, ipAddress, userAgent, "Invalid admin user ID")
		})
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid admin user ID")
	}

	targetUserID, err := uuid.Parse(req.UserID)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), adminUserID, false, ipAddress, userAgent, "Invalid target user ID")
		})
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid target user ID")
	}

	// Get target user to verify they exist
	user, err := s.userRepo.GetByID(targetUserID)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), adminUserID, false, ipAddress, userAgent, "Target user not found")
		})
		return domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "Target user not found")
	}

	// Hash new password
	passwordHash, err := s.passwordHasher.Hash(req.NewPassword)
	if err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), adminUserID, false, ipAddress, userAgent, "Failed to hash password")
		})
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to hash password", err)
	}

	// Update password
	user.PasswordHash = passwordHash
	if err := s.userRepo.Update(user); err != nil {
		// Log failure asynchronously (fire-and-forget)
		runAsync(func() {
			s.logPasswordChangeEvent(context.Background(), adminUserID, false, ipAddress, userAgent, "Failed to update password")
		})
		return err
	}

	// Log successful password change asynchronously (fire-and-forget)
	// We do this in the background so the user gets an instant response
	runAsync(func() {
		s.logPasswordChangeEvent(context.Background(), adminUserID, true, ipAddress, userAgent, fmt.Sprintf("Password changed for user %s", targetUserID.String()))
	})
	return nil
}

// GetUserByID retrieves a user by ID (used by handlers)
func (s *AuthService) GetUserByID(ctx context.Context, userID uuid.UUID) (*entity.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeNotFound, "User not found", err)
	}
	return user, nil
}

// ValidateAccessToken validates an access token and returns claims
func (s *AuthService) ValidateAccessToken(ctx context.Context, token string) (*domain.TokenClaims, error) {
	claims, err := s.jwtService.Verify(token)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeUnauthorized, "Invalid access token", err)
	}

	// Check expiration
	now := time.Now()
	if now.After(claims.ExpiresAt) {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Access token expired")
	}

	return claims, nil
}

// ============================================================================
// PRIVATE HELPER METHODS - Token generation, sessions, OTP, audit
// ============================================================================

// generateTokens creates both access and refresh tokens for a user
func (s *AuthService) generateTokens(user *entity.User) (accessToken, refreshToken string, err error) {
	now := time.Now()

	// Convert user to claims
	userClaims := userToClaims(user)

	// Generate access token
	accessTokenClaims := &domain.TokenClaims{
		UserClaims: *userClaims,
		Issuer:     s.jwtIssuer,
		Audience:   s.jwtAudience,
		IssuedAt:   now,
		ExpiresAt:  now.Add(accessTokenExpiration),
	}
	accessToken, err = s.jwtService.Sign(accessTokenClaims)
	if err != nil {
		return "", "", fmt.Errorf("failed to sign access token: %w", err)
	}

	// Generate refresh token
	refreshTokenClaims := &domain.TokenClaims{
		UserClaims: domain.UserClaims{
			ID:       user.ID,
			IsActive: user.IsActive,
		},
		Issuer:    s.jwtIssuer,
		Audience:  s.jwtAudience,
		IssuedAt:  now,
		ExpiresAt: now.Add(refreshTokenExpiration),
	}
	refreshToken, err = s.jwtService.Sign(refreshTokenClaims)
	if err != nil {
		return "", "", fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return accessToken, refreshToken, nil
}

// createSession creates a new session in the database
func (s *AuthService) createSession(userID uuid.UUID, refreshToken string, expiresAt time.Time, ipAddress, userAgent string) error {
	refreshTokenHash := hashToken(refreshToken)

	sessionID := uuid.New()
	session := &entity.Session{
		BaseEntity: entity.BaseEntity{
			ID:        sessionID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		UserID:           userID,
		RefreshTokenHash: refreshTokenHash,
		ExpiresAt:        expiresAt,
		IPAddress:        ipAddress,
		UserAgent:        userAgent,
	}

	return s.sessionRepo.Create(session)
}

// sendVerifySMS sends an OTP verification SMS using SMS.ir verify endpoint
func (s *AuthService) sendVerifySMS(ctx context.Context, mobileNumber, otpCode string) error {
	if s.smsAPIBaseURL == "" || s.smsAPIKey == "" || s.smsTemplateID == 0 {
		return fmt.Errorf("SMS configuration is incomplete: APIBaseURL=%s, APIKey=%s, TemplateID=%d", s.smsAPIBaseURL, s.smsAPIKey, s.smsTemplateID)
	}

	apiURL := fmt.Sprintf("%s/send/verify", s.smsAPIBaseURL)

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

	resp, err := s.httpClient.Post(
		ctx,
		apiURL,
		requestBody,
		http.WithHeader("X-API-KEY", s.smsAPIKey),
		http.WithHeader("Accept", "application/json"),
		http.WithContentType("application/json"),
	)
	if err != nil {
		return fmt.Errorf("failed to send verify SMS request to %s: %w", apiURL, err)
	}

	var smsResponse struct {
		Status  int         `json:"status"`
		Message string      `json:"message"`
		Data    interface{} `json:"data"`
	}

	if err := json.Unmarshal(resp.Body, &smsResponse); err != nil {
		return fmt.Errorf("failed to parse SMS response (HTTP %d, body: %s): %w", resp.StatusCode, string(resp.Body), err)
	}

	if resp.StatusCode != smsHTTPStatusOK {
		if smsResponse.Status == smsStatusTemplateNotFound {
			return fmt.Errorf("SMS template not found (status=113): %s. Please ensure: 1) Template ID %d exists and is approved, 2) API key '%s' has access to this template in SMS.ir panel, 3) Template parameter name is 'otp'. Response: %s",
				smsResponse.Message, s.smsTemplateID, s.smsAPIKey, string(resp.Body))
		}
		return fmt.Errorf("SMS API returned HTTP %d (status=%d): %s. Response: %s", resp.StatusCode, smsResponse.Status, smsResponse.Message, string(resp.Body))
	}

	if smsResponse.Status != smsStatusSuccess {
		return fmt.Errorf("SMS API error (status=%d): %s. Full response: %s", smsResponse.Status, smsResponse.Message, string(resp.Body))
	}

	return nil
}

// Audit logging helpers - these call the concrete audit logger directly

func (s *AuthService) logLoginEvent(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent, errorMsg string) {
	var userIDPtr *uuid.UUID
	if userID != uuid.Nil {
		userIDPtr = &userID
	}

	event := audit.AuditEvent{
		ID:        uuid.New(),
		UserID:    userIDPtr,
		Action:    "login",
		Resource:  "auth",
		Success:   success,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Error:     errorMsg,
		Timestamp: time.Now(),
	}

	_ = s.auditLogger.LogEvent(ctx, event)
}

func (s *AuthService) logLogoutEvent(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) {
	event := audit.AuditEvent{
		ID:        uuid.New(),
		UserID:    &userID,
		Action:    "logout",
		Resource:  "auth",
		Success:   true,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Timestamp: time.Now(),
	}

	_ = s.auditLogger.LogEvent(ctx, event)
}

func (s *AuthService) logTokenRefreshEvent(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent, errorMsg string) {
	var userIDPtr *uuid.UUID
	if userID != uuid.Nil {
		userIDPtr = &userID
	}

	event := audit.AuditEvent{
		ID:        uuid.New(),
		UserID:    userIDPtr,
		Action:    "token_refresh",
		Resource:  "auth",
		Success:   success,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Error:     errorMsg,
		Timestamp: time.Now(),
	}

	_ = s.auditLogger.LogEvent(ctx, event)
}

func (s *AuthService) logPasswordChangeEvent(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent, errorMsg string) {
	var userIDPtr *uuid.UUID
	if userID != uuid.Nil {
		userIDPtr = &userID
	}

	event := audit.AuditEvent{
		ID:        uuid.New(),
		UserID:    userIDPtr,
		Action:    "password_change",
		Resource:  "auth",
		Success:   success,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Error:     errorMsg,
		Timestamp: time.Now(),
	}

	_ = s.auditLogger.LogEvent(ctx, event)
}

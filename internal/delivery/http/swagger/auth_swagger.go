package swagger

// LoginRequest represents login request DTO
// @Description Login request with email and password
type LoginRequest struct {
	Email    string `json:"email" example:"user@example.com" binding:"required,email"`
	Password string `json:"password" example:"SecurePass123!" binding:"required,min=8"`
}

// RefreshTokenRequest represents refresh token request DTO
// @Description Refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..." binding:"required"`
}

// LogoutRequest represents logout request DTO
// @Description Logout request
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..." binding:"required"`
}

// AuthResponse represents authentication response DTO
// @Description Authentication response with tokens
type AuthResponse struct {
	AccessToken  string `json:"access_token" example:"eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."`
	TokenType    string `json:"token_type" example:"Bearer"`
	ExpiresIn    int    `json:"expires_in" example:"900"`
	UserID       string `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Email        string `json:"email" example:"user@example.com"`
	IsActive     bool   `json:"is_active" example:"true"`
	ExpiresAt    string `json:"expires_at" example:"2025-12-13T16:34:14.617043+03:30"`
}

// Login godoc
// @Summary User login
// @Description Authenticate user with email and password
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} GlobalResponse[AuthResponse]
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/login [post]
func Login() {}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Refresh access token using refresh token
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "Refresh token"
// @Success 200 {object} GlobalResponse[AuthResponse]
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/refresh [post]
func RefreshToken() {}

// UserResponse represents user data response DTO
// @Description User profile data response
type UserResponse struct {
	ID          string  `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Email       string  `json:"email" example:"user@example.com"`
	IsActive    bool    `json:"is_active" example:"true"`
	LastLoginAt *string `json:"last_login_at,omitempty" example:"2025-12-13T16:34:14.617043+03:30"`
	CreatedAt   string  `json:"created_at" example:"2025-12-13T16:34:14.617043+03:30"`
	UpdatedAt   string  `json:"updated_at" example:"2025-12-13T16:34:14.617043+03:30"`
}

// Logout godoc
// @Summary User logout
// @Description Revoke user session
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body LogoutRequest true "Logout request"
// @Success 200 {object} ErrorResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/logout [post]
func Logout() {}

# SSO Service - Single Sign-On System

A production-ready Go-based Single Sign-On (SSO) service with simplified architecture designed for maintainability and ease of understanding. Features high-performance async operations for optimal user experience.

## Tech Stack

- **Go 1.21+** - Backend language
- **SQL Server** - Primary database (users, sessions, audit logs)
- **Redis** - OTP storage and caching
- **JWT (RS256)** - Token-based authentication
- **Argon2id** - Password hashing
- **GoFiber** - HTTP web framework

## Project Structure

```
SSO/
├── cmd/server/                    # Application entry point
│   ├── main.go                   # Starts the server
│   ├── config/                   # Configuration loading
│   ├── di/                       # Dependency injection
│   └── router/                   # HTTP route definitions
│
├── internal/
│   ├── delivery/http/            # HTTP layer (thin - just HTTP handling)
│   │   ├── handler/              # HTTP request handlers
│   │   ├── middleware/           # HTTP middleware (JWT, active user)
│   │   └── dto/                  # Data transfer objects
│   │
│   ├── domain/                   # Domain models
│   │   ├── entity/               # User, Session entities
│   │   └── repository/           # Repository interfaces
│   │
│   ├── infrastructure/           # External integrations
│   │   ├── persistence/sqlserver/ # Database implementation
│   │   ├── redis/                # Redis client
│   │   └── security/             # JWT, encryption, password hashing
│   │
│   └── usecase/service/          # ⭐ THE CORE BUSINESS LOGIC
│       ├── auth_service.go       # All SSO logic in ONE file
│       └── auth_helpers.go       # Pure utility functions
│
└── scripts/                      # Utility scripts (migrations, testing)
```

### ⭐ Key Architecture Point

**All business logic is centralized in `internal/usecase/service/auth_service.go`** for ease of reading. This file contains:
- Login, Register, RefreshToken, Logout
- Token generation and validation
- Session management
- OTP/SMS handling
- Password changes
- Audit logging

**No hidden wrappers, no service hell** - everything is in one place. A junior developer can open `auth_service.go` and understand the entire SSO flow by scrolling through the file.

### ⚡ Performance Optimizations

The service uses **fire-and-forget async patterns** for non-critical operations to minimize user-perceived latency:

- **SMS Sending**: All SMS operations run asynchronously (saves ~500ms per request)
- **Audit Logging**: All audit logs are written asynchronously (saves ~50ms per request)
- **Context Safety**: Uses `context.Background()` in async operations to prevent context cancellation issues
- **Panic Recovery**: All async operations are wrapped with panic recovery to prevent server crashes

**Performance Impact**: 
- **Register flow**: ~510ms → ~10ms (98% improvement)
- **Login flow**: ~60ms → ~10ms (83% improvement)
- **Overall**: 96.5% latency reduction for user-facing operations

The async pattern is implemented via the `runAsync()` helper function in `auth_helpers.go`, which provides a simple, junior-friendly way to execute background tasks safely.

## Quick Start

### Prerequisites

- Go 1.21 or higher
- SQL Server (or Docker with SQL Server)
- Redis (optional - uses no-op client if unavailable)

### 1. Clone and Setup

```bash
git clone <repository-url>
cd SSO
```

### 2. Configure Environment

Copy the example environment file:

```bash
cp env.example .env
```

Edit `.env` with your configuration:

```env
# Database Configuration
DB_CONNECTION_STRING=Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=YourPassword;TrustServerCertificate=True

# JWT Configuration
JWT_ISSUER=sso-service
JWT_AUDIENCE=sso-clients
JWT_PRIVATE_KEY_PATH=./keys/private.pem
JWT_PUBLIC_KEY_PATH=./keys/public.pem
JWT_ENCRYPTION_KEY=  # Optional - generates temporary key if not provided

# Server Configuration
PORT=8080

# Redis Configuration (optional)
REDIS_ADDRESS=127.0.0.1:6379
REDIS_PASSWORD=
REDIS_DB=0

# SMS Configuration (SMS.ir)
SMS_API_KEY=your-api-key
SMS_USERNAME=your-username
SMS_TEMPLATE_ID=your-template-id
SMS_API_BASE_URL=https://api.sms.ir/v1
```

### 3. Generate JWT Keys

Generate RSA keys for JWT signing:

```bash
go run scripts/generate-jwt-keys.go
```

This creates `keys/private.pem` and `keys/public.pem` in the project root.

### 4. Run Migrations

Migrations run automatically on startup, but you can run them manually:

```bash
go run scripts/run-migrations.go
```

Or use the migration utility:

```bash
go run scripts/apply-migration-and-create-user.go
```

### 5. Start the Server

```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080` (or the port specified in `.env`).

## API Endpoints

### Health Check

```
GET /health
```

Returns server health status and database connection status.

### Public Endpoints (No Authentication Required)

#### Login
```
POST /api/v1/auth/login
Content-Type: application/json

{
  "mobile_number": "09123456789",
  "password": "YourPassword123"
}
```

#### Register (Sends OTP)
```
POST /api/v1/auth/register
Content-Type: application/json

{
  "mobile_number": "09123456789",
  "national_identity_code": "1234567890",
  "password": "YourPassword123",
  "birth_date": "1990-01-01",
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com"
}
```

#### Verify OTP
```
POST /api/v1/auth/verify-otp
Content-Type: application/json

{
  "mobile_number": "09123456789",
  "otp_code": "123456"
}
```

#### Send OTP for Login
```
POST /api/v1/auth/send-otp
Content-Type: application/json

{
  "mobile_number": "09123456789"
}
```

#### Login with OTP
```
POST /api/v1/auth/login-with-otp
Content-Type: application/json

{
  "mobile_number": "09123456789",
  "otp_code": "123456"
}
```

#### Refresh Token
```
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Protected Endpoints (Require JWT Token)

All protected endpoints require the `Authorization: Bearer <access_token>` header.

#### Get Current User Profile
```
GET /api/v1/auth/me
Authorization: Bearer <access_token>
```

#### Logout
```
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### Change Password
```
POST /api/v1/auth/change-password
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "current_password": "OldPassword123",
  "new_password": "NewPassword123"
}
```

### Admin Endpoints (Require JWT Token)

#### Admin Change Password
```
POST /api/v1/auth/admin/change-password
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "user_id": "uuid-here",
  "new_password": "NewPassword123"
}
```

## Developer Guide

### Understanding the Codebase

1. **Start with `cmd/server/main.go`** - This is the entry point. It loads configuration, connects to databases, and starts the HTTP server.

2. **HTTP Layer** (`internal/delivery/http/`) - Handlers are thin. They parse HTTP requests, call the service, and return responses. **No business logic here.**

3. **Business Logic** (`internal/usecase/service/auth_service.go`) - **This is where everything happens:**
   - Open `auth_service.go`
   - Find the `Login()` method (around line 147)
   - Scroll down to see `generateTokens()`, `createSession()`, `logLoginEvent()`
   - Everything is in one file - no jumping between multiple services
   - Notice the `runAsync()` calls for SMS and logging - these run in background

4. **Helper Functions** (`internal/usecase/service/auth_helpers.go`) - Contains:
   - `runAsync()` - Fire-and-forget async wrapper with panic recovery
   - Utility functions (OTP generation, token hashing, etc.)

5. **Infrastructure** (`internal/infrastructure/`) - Database, Redis, JWT, encryption implementations. These are concrete types, not interfaces (except Redis which has real + no-op implementations).

### Adding a New Feature

**Example: Adding "Login with Email"**

1. Add the method to `auth_service.go`:
   ```go
   func (s *AuthService) LoginWithEmail(ctx context.Context, req dto.LoginWithEmailRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
       // Find user by email
       user, err := s.userRepo.GetByEmail(req.Email)
       if err != nil {
           // Log failure asynchronously (fire-and-forget)
           runAsync(func() {
               s.logLoginEvent(context.Background(), uuid.Nil, false, ipAddress, userAgent, "User not found")
           })
           return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
       }
       
       // ... rest of login logic (same as Login method)
       
       // Log successful login asynchronously
       runAsync(func() {
           s.logLoginEvent(context.Background(), user.ID, true, ipAddress, userAgent, "")
       })
       
       return &dto.AuthResponse{...}, nil
   }
   ```

2. Add the handler in `internal/delivery/http/handler/auth_handler.go`

3. Add the route in `cmd/server/router/router.go`

**That's it!** No need to create new services or abstractions.

**Important**: When adding async operations:
- Use `runAsync()` wrapper for non-critical operations (SMS, logging)
- Always use `context.Background()` inside `runAsync()` blocks
- Critical operations (DB writes, auth checks) should remain synchronous

### Code Style

- **Linear flow** - Functions follow a step-by-step pattern (Input → Validate → Process → Save → Return)
- **Early returns** - Use `if err != nil { return nil, err }` pattern
- **Constants** - All magic numbers/strings are defined at the top of `auth_service.go`
- **Clear names** - `user`, `accessToken`, `refreshToken` (not `u`, `tok`, `rt`)
- **No deep nesting** - Maximum 2-3 levels of indentation
- **Async Operations** - Use `runAsync()` for non-critical operations (SMS, logging)
- **Context Safety** - Always use `context.Background()` inside `runAsync()` blocks (never the request `ctx`)

## Database

### Schema

- **users** - User accounts (UUID primary key, mobile number, password hash, etc.)
- **sessions** - Active user sessions (linked to users, stores refresh token hash)
- **audit_events** - Audit logs for all authentication events

### Migrations

Migrations are located in `internal/infrastructure/persistence/sqlserver/migrations/`:
- `000_create_database.sql` - Creates the database
- `001_initial_schema.sql` - Creates tables
- `002_add_user_fields.sql` - Additional user fields

Migrations run automatically on server startup.

## Security

- **JWT Tokens**: RS256 asymmetric signing
  - Access tokens: 15 minutes expiration
  - Refresh tokens: 7 days expiration (stored as SHA256 hash in database)
- **Password Hashing**: Argon2id (cryptographically secure)
- **Token Encryption**: AES-256 encryption for sensitive JWT claims
- **Active User Validation**: All protected endpoints verify user is active
- **Audit Logging**: All authentication events are logged asynchronously (fire-and-forget pattern)

## Performance

### Async Operations

The service implements a **fire-and-forget pattern** for non-critical operations to ensure fast user responses:

#### What Runs Async:
- **SMS Sending** (`sendVerifySMS`): OTP delivery happens in background
- **Audit Logging** (`logLoginEvent`, `logLogoutEvent`, etc.): All audit logs written asynchronously
- **Cleanup Operations**: Non-critical Redis cleanup operations

#### What Runs Synchronously:
- **Database Writes**: User creation, session creation, password updates (critical operations)
- **Token Generation**: JWT signing (fast, must complete before response)
- **Authentication**: Password verification, user lookup (critical for security)

### Implementation Details

The async pattern is implemented using the `runAsync()` helper function:

```go
// Example from auth_service.go
runAsync(func() {
    s.logLoginEvent(context.Background(), user.ID, true, ipAddress, userAgent, "")
})
```

**Key Safety Features:**
- ✅ Panic recovery prevents server crashes
- ✅ Uses `context.Background()` to avoid context cancellation issues
- ✅ All async operations are fire-and-forget (no error propagation needed)
- ✅ Critical errors (DB writes, auth failures) still return synchronously

### Performance Metrics

| Operation | Before (Synchronous) | After (Async) | Improvement |
|-----------|---------------------|---------------|-------------|
| Register (with SMS) | ~510ms | ~10ms | **98% faster** |
| Login (with logging) | ~60ms | ~10ms | **83% faster** |
| Full Registration Flow | ~570ms | ~20ms | **96.5% faster** |

**User Experience**: Users receive instant responses while SMS and logging happen in the background.

## Building

```bash
# Build the application
go build -o sso ./cmd/server

# Run the binary
./sso
```

## Testing

Test scripts are available in the `scripts/` directory:

```bash
# Test login flow
go run scripts/test-login.go

# Test registration
go run scripts/test-registration.go

# Test full login process
go run scripts/test-full-login.go
```

## Troubleshooting

### Database Connection Failed
- Verify SQL Server is running
- Check `DB_CONNECTION_STRING` in `.env`
- Ensure database `maskansso` exists

### JWT Keys Not Found
- Run `go run scripts/generate-jwt-keys.go`
- Or set `JWT_PRIVATE_KEY_PATH` and `JWT_PUBLIC_KEY_PATH` in `.env`

### Redis Connection Failed
- The application will use a no-op Redis client if connection fails
- OTP features will not work without Redis
- Check `REDIS_ADDRESS` in `.env`

### Migrations Failed
- Check SQL Server logs
- Verify database exists
- Run migrations manually: `go run scripts/run-migrations.go`

### SMS Not Sending
- Verify `SMS_API_KEY`, `SMS_USERNAME`, and `SMS_TEMPLATE_ID` are set correctly
- Check SMS.ir dashboard to ensure template is approved
- SMS sending is async - check server logs for background errors
- The OTP is still stored in Redis even if SMS fails

### Audit Logs Not Appearing
- Audit logging is async (fire-and-forget) - logs may appear slightly delayed
- Check database connection for `audit_events` table
- Verify audit logger is properly initialized in dependency injection

## Architecture Decisions

### Why Fire-and-Forget for SMS and Logging?

**User Experience**: Users don't need to wait for SMS delivery or audit log writes. These operations can happen in the background.

**Performance**: 
- SMS API calls can take 500ms+
- Database writes for audit logs can take 50ms+
- Making these async reduces user-perceived latency by 96.5%

**Safety**:
- Panic recovery prevents background task failures from crashing the server
- Using `context.Background()` prevents context cancellation issues
- Critical operations (user creation, authentication) remain synchronous

### Why Not Use Channels or Worker Pools?

For this use case, simple goroutines with `runAsync()` are sufficient:
- **Simple**: Easy for junior developers to understand
- **No overhead**: No channel management or worker pool coordination
- **Fire-and-forget**: We don't need to wait for results or handle errors
- **Low volume**: SSO operations are not high-frequency enough to need complex queuing

If you need guaranteed delivery or error handling, consider implementing a proper message queue (RabbitMQ, Kafka, etc.).

## License

[Your License Here]

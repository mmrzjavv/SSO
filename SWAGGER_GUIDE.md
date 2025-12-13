# Swagger/OpenAPI Documentation Guide

## 📖 Accessing Swagger UI

Once the server is running, access Swagger UI at:

```
http://localhost:8080/swagger
```

Or directly:
```
http://localhost:8080/swagger/index.html
```

## 🔧 Generating Swagger Docs

### First Time Setup

1. **Install swag CLI:**
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   ```

2. **Generate Swagger documentation:**
   ```bash
   cd cmd/server
   swag init -g main.go -o ../../internal/delivery/http/swagger/docs
   ```

### Auto-Generation

The `main.go` file includes a `go:generate` directive. To regenerate docs:

```bash
go generate ./cmd/server
```

Or manually:
```bash
swag init -g cmd/server/main.go -o internal/delivery/http/swagger/docs
```

## 📝 Adding Swagger Annotations

### Handler Functions

Add Swagger annotations above handler functions:

```go
// Login handles POST /auth/login
// @Summary User login
// @Description Authenticate user with email and password
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} response.Response[dto.AuthResponse]
// @Failure 400 {object} response.Response[interface{}]
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
    // ...
}
```

### Response Types

All responses use the global response format:
- `response.Response[dto.AuthResponse]` for success with data
- `response.Response[interface{}]` for errors or empty responses

## 🎯 Features

- **Interactive API Testing**: Test endpoints directly from Swagger UI
- **Request/Response Examples**: See example requests and responses
- **Authentication**: Test with Bearer token authentication
- **Schema Validation**: View request/response schemas

## 🔐 Testing with Authentication

1. First, login to get an access token
2. Click the "Authorize" button in Swagger UI
3. Enter: `Bearer <your-access-token>`
4. Now you can test protected endpoints like `/logout`

## 📋 Available Endpoints in Swagger

- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh token
- `POST /api/v1/auth/logout` - User logout (requires authentication)

## 🚀 Quick Start

1. **Start the server:**
   ```bash
   go run cmd/server/main.go
   ```

2. **Open Swagger UI:**
   ```
   http://localhost:8080/swagger
   ```

3. **Test APIs:**
   - Use the "Try it out" button on any endpoint
   - Fill in the request body
   - Click "Execute"
   - See the response

## 🔄 Regenerating Docs

After adding new endpoints or modifying existing ones:

```bash
swag init -g cmd/server/main.go -o internal/delivery/http/swagger/docs
```

Then restart the server to see the updated documentation.



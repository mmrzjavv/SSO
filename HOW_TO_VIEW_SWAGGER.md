# 📖 How to View Swagger Documentation

## Quick Access

Once your server is running, simply open:

```
http://localhost:8080/swagger
```

Or directly:
```
http://localhost:8080/swagger/index.html
```

## 🚀 Steps

1. **Start the server:**
   ```bash
   go run cmd/server/main.go
   ```
   
   Or if using Docker:
   ```bash
   docker compose up -d sso-api
   ```

2. **Open Swagger UI:**
   - Open your browser
   - Navigate to: `http://localhost:8080/swagger`
   - You'll see the interactive API documentation

## 🎯 Features in Swagger UI

- **Interactive Testing**: Click "Try it out" on any endpoint
- **Request Examples**: Pre-filled example requests
- **Response Schemas**: See expected response formats
- **Authentication**: Test with Bearer tokens
- **All Endpoints**: Login, Refresh Token, Logout

## 🔐 Testing with Authentication

1. First, use the `/auth/login` endpoint to get a token
2. Click the **"Authorize"** button at the top
3. Enter: `Bearer <your-access-token>`
4. Now test protected endpoints like `/auth/logout`

## 📝 Available Endpoints

- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh access token  
- `POST /api/v1/auth/logout` - User logout (requires auth)

## 🔄 Regenerating Docs

If you modify endpoints or add new ones:

```bash
cd cmd/server
swag init -g main.go -o ../../internal/delivery/http/swagger/docs
```

Then restart the server.

## ✅ That's It!

Just open `http://localhost:8080/swagger` in your browser!



# SSO Service - Production Ready

Production-grade SSO service with Clean Architecture, SQL Server, and Docker support.

## Quick Start

### Prerequisites
- Docker Desktop
- Go 1.21+ (for local development)

### Running with Docker Compose

1. **Copy environment file:**
   ```bash
   cp env.example .env
   ```

2. **Start services:**
   ```bash
   docker compose up -d
   ```

3. **Create test user:**
   ```bash
   # Set connection string
   export DB_CONNECTION_STRING="Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
   
   # Create user
   go run scripts/create-test-user.go
   ```

4. **Open frontend:**
   ```
   http://localhost:8080
   ```

5. **Test APIs:**
   - Login with: `test@example.com` / `Test1234!`
   - Use the frontend to test all endpoints

See [QUICKSTART.md](QUICKSTART.md) for detailed instructions.

### Environment Variables

Create a `.env` file with:

```env
DB_CONNECTION_STRING=Server=sqlserver;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True
JWT_ISSUER=sso-service
JWT_AUDIENCE=sso-clients
PORT=8080
```

## Database

- **Type**: SQL Server 2022
- **Database**: maskansso
- **Port**: 1433
- **Migrations**: Run automatically on startup

### Schema

- `users` - User accounts (UNIQUEIDENTIFIER, DATETIME2)
- `sessions` - User sessions (UNIQUEIDENTIFIER, DATETIME2)
- `audit_events` - Audit logs (UNIQUEIDENTIFIER, DATETIME2)

## API Endpoints

### Health Check
```
GET /health
```

### Authentication

#### Login
```
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123!"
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

#### Logout
```
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

## Architecture

- **Clean Architecture**: Strict layer separation
- **Interface-based**: All dependencies via interfaces
- **SQL Server**: UNIQUEIDENTIFIER for UUIDs, DATETIME2 for timestamps
- **JWT RS256**: Asymmetric key signing
- **Argon2id**: Password hashing
- **Persian Error Messages**: Client-facing errors in Farsi

## Development

### Local Development

1. **Start SQL Server:**
   ```bash
   docker compose up -d sqlserver
   ```

2. **Run migrations manually** (if needed):
   ```bash
   # Connect to SQL Server and run:
   # internal/infrastructure/persistence/sqlserver/migrations/001_initial_schema.sql
   ```

3. **Run application:**
   ```bash
   go run cmd/server/main.go
   ```

### Building

```bash
go build -o sso ./cmd/server
```

## Logging

The service logs:
- Application startup
- Database connection success/failure
- Migration start/finish
- Authentication events
- Security events
- Infrastructure failures

## Security

- JWT tokens with RS256
- Access tokens: 15 minutes
- Refresh tokens: 7 days (stored as SHA256 hash)
- Password hashing: Argon2id
- Active user validation
- Audit logging

## Clean Architecture Compliance

✅ No framework dependencies in domain/usecase layers  
✅ All IDs use `uuid.UUID`  
✅ All timestamps use `time.Time` (RFC3339)  
✅ DTOs separated from domain entities  
✅ Infrastructure is replaceable via interfaces  

## Troubleshooting

### Database Connection Failed
- Verify SQL Server container is running: `docker compose ps`
- Check connection string in `.env`
- Verify SQL Server is ready: `docker compose logs sqlserver`

### Migrations Failed
- Check SQL Server logs
- Verify database exists
- Check migration file syntax

### Application Won't Start
- Check environment variables
- Verify JWT keys (if using file-based keys)
- Check application logs: `docker compose logs sso-api`


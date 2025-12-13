# How to Run and Test the SSO Application

## Quick Start

### 1. Set Environment Variable
```powershell
$env:DB_CONNECTION_STRING="Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
```

### 2. Start the Server
```powershell
go run cmd/server/main.go
```

The server will:
- Connect to SQL Server
- Run migrations automatically
- Start on port 8080
- Log startup information

### 3. Test the Application

**Option A: Use the Frontend (Recommended)**
- Open: `http://localhost:8080`
- Login with: `test@example.com` / `Test1234!`
- Test all endpoints through the UI

**Option B: Use Swagger**
- Open: `http://localhost:8080/swagger`
- Interactive API testing interface
- Test endpoints directly

**Option C: Use Test Script**
```powershell
.\test-app.ps1
```

## URLs

- **Frontend**: http://localhost:8080
- **Swagger UI**: http://localhost:8080/swagger
- **Health Check**: http://localhost:8080/health
- **API Base**: http://localhost:8080/api/v1

## Test Credentials

- **Email**: test@example.com
- **Password**: Test1234!

## Troubleshooting

### Server Won't Start
1. Check if SQL Server is running
2. Verify database connection string
3. Check server console for error messages
4. Ensure port 8080 is not in use

### Database Connection Failed
1. Verify SQL Server is accessible
2. Check connection string format
3. Ensure database `maskansso` exists
4. Run migrations manually if needed

### Login Fails
1. Verify test user exists in database
2. Check password hash is correct
3. Review server logs for errors

## Manual Testing

### Health Check
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/health"
```

### Login
```powershell
$body = '{"email":"test@example.com","password":"Test1234!"}'
Invoke-WebRequest -Uri "http://localhost:8080/api/v1/auth/login" -Method Post -Body $body -ContentType "application/json"
```


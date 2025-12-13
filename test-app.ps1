# Simple App Test Script
$baseUrl = "http://localhost:8080"

Write-Host ""
Write-Host "=== Testing SSO Application ===" -ForegroundColor Cyan

# Wait for server
Write-Host ""
Write-Host "Waiting for server to start..." -ForegroundColor Yellow
$maxAttempts = 10
$attempt = 0
$serverReady = $false

while ($attempt -lt $maxAttempts -and -not $serverReady) {
    try {
        $health = Invoke-RestMethod -Uri "$baseUrl/health" -Method Get -TimeoutSec 2
        if ($health.status -eq "healthy") {
            $serverReady = $true
            Write-Host "Server is ready!" -ForegroundColor Green
        }
    } catch {
        $attempt++
        Start-Sleep -Seconds 2
        Write-Host "  Attempt $attempt/$maxAttempts..." -ForegroundColor Gray
    }
}

if (-not $serverReady) {
    Write-Host ""
    Write-Host "Server is not responding. Please check:" -ForegroundColor Red
    Write-Host "   1. Is the server running?" -ForegroundColor Yellow
    Write-Host "   2. Check the server console for errors" -ForegroundColor Yellow
    Write-Host "   3. Verify database connection" -ForegroundColor Yellow
    exit 1
}

# Test Login
Write-Host ""
Write-Host "[1] Testing Login..." -ForegroundColor Yellow
$loginBody = '{"email":"test@example.com","password":"Test1234!"}'

try {
    $response = Invoke-WebRequest -Uri "$baseUrl/api/v1/auth/login" -Method Post -Body $loginBody -ContentType "application/json" -UseBasicParsing
    $result = $response.Content | ConvertFrom-Json
    
    if ($result.success) {
        Write-Host "Login Successful!" -ForegroundColor Green
        Write-Host "   User: $($result.object.email)" -ForegroundColor Cyan
        Write-Host "   User ID: $($result.object.user_id)" -ForegroundColor Cyan
        Write-Host "   Token Type: $($result.object.token_type)" -ForegroundColor Cyan
        
        $script:accessToken = $result.object.access_token
        $script:refreshToken = $result.object.refresh_token
        
        # Test Refresh
        Write-Host ""
        Write-Host "[2] Testing Refresh Token..." -ForegroundColor Yellow
        $refreshBody = "{`"refresh_token`":`"$refreshToken`"}"
        
        try {
            $refreshResponse = Invoke-WebRequest -Uri "$baseUrl/api/v1/auth/refresh" -Method Post -Body $refreshBody -ContentType "application/json" -UseBasicParsing
            $refreshResult = $refreshResponse.Content | ConvertFrom-Json
            
            if ($refreshResult.success) {
                Write-Host "Token Refresh Successful!" -ForegroundColor Green
                $script:accessToken = $refreshResult.object.access_token
                $script:refreshToken = $refreshResult.object.refresh_token
            } else {
                Write-Host "Refresh failed: $($refreshResult.messages -join ', ')" -ForegroundColor Red
            }
        } catch {
            Write-Host "Refresh error: $($_.Exception.Message)" -ForegroundColor Red
        }
        
        # Test Logout
        Write-Host ""
        Write-Host "[3] Testing Logout..." -ForegroundColor Yellow
        $logoutBody = "{`"refresh_token`":`"$refreshToken`"}"
        $headers = @{"Authorization" = "Bearer $accessToken"}
        
        try {
            $logoutResponse = Invoke-WebRequest -Uri "$baseUrl/api/v1/auth/logout" -Method Post -Body $logoutBody -ContentType "application/json" -Headers $headers -UseBasicParsing
            $logoutResult = $logoutResponse.Content | ConvertFrom-Json
            
            if ($logoutResult.success) {
                Write-Host "Logout Successful!" -ForegroundColor Green
            } else {
                Write-Host "Logout failed: $($logoutResult.messages -join ', ')" -ForegroundColor Red
            }
        } catch {
            Write-Host "Logout error: $($_.Exception.Message)" -ForegroundColor Red
        }
        
    } else {
        Write-Host "Login failed: $($result.messages -join ', ')" -ForegroundColor Red
    }
} catch {
    Write-Host "Login error: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $stream = $_.Exception.Response.GetResponseStream()
        $reader = New-Object System.IO.StreamReader($stream)
        $body = $reader.ReadToEnd()
        Write-Host "Response: $body" -ForegroundColor Yellow
    }
}

Write-Host ""
Write-Host "=== Test Complete ===" -ForegroundColor Cyan
Write-Host ""
Write-Host "Access:" -ForegroundColor Yellow
Write-Host "   Frontend: $baseUrl" -ForegroundColor White
$swaggerUrl = "$baseUrl/swagger"
Write-Host "   Swagger: $swaggerUrl" -ForegroundColor White

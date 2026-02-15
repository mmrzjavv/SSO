# Test full Register -> VerifyOTP flow
# Requires: server running with DEBUG_OTP=1 to get OTP in response
# Usage: .\scripts\test-register-verify-otp.ps1

$baseUrl = "http://localhost:8080"
# Use unique mobile to avoid "already exists"
$testMobile = "0999" + (Get-Random -Minimum 1000000 -Maximum 9999999).ToString()
$testData = @{
    mobile_number = $testMobile
    national_identity_code = "1234567890"
    password = "Test1234!"
    birth_date = "1990-01-15"
    first_name = "Test"
    last_name = "User"
    email = "test@example.com"
} | ConvertTo-Json

Write-Host "=== 1. Health Check ===" -ForegroundColor Cyan
$health = Invoke-RestMethod -Uri "$baseUrl/health" -Method Get
$health | ConvertTo-Json -Depth 3
if ($health.redis.connected -eq $false) {
    Write-Host "WARNING: Redis is NOT connected! OTP will fail." -ForegroundColor Red
}
Write-Host ""

Write-Host "=== 2. Register (sends OTP) ===" -ForegroundColor Cyan
try {
    $registerResp = Invoke-RestMethod -Uri "$baseUrl/api/v1/auth/register" -Method Post -Body $testData -ContentType "application/json; charset=utf-8"
} catch {
    $_.Exception.Response | Out-Null
    $reader = [System.IO.StreamReader]::new($_.Exception.Response.GetResponseStream())
    $body = $reader.ReadToEnd()
    Write-Host "Register failed: $body" -ForegroundColor Red
    exit 1
}
$registerResp | ConvertTo-Json -Depth 5

$otp = $registerResp.object.otp_code
if (-not $otp) {
    Write-Host ""
    Write-Host "No otp_code in response. Start server with: `$env:DEBUG_OTP='1'; go run ./cmd/server" -ForegroundColor Yellow
    Write-Host "Then run this script again." -ForegroundColor Yellow
    exit 1
}
Write-Host ""
Write-Host "OTP received: $otp" -ForegroundColor Green
Write-Host ""

Write-Host "=== 3. Verify OTP ===" -ForegroundColor Cyan
$verifyData = @{ mobile_number = $testMobile; otp_code = $otp } | ConvertTo-Json
try {
    $verifyResp = Invoke-RestMethod -Uri "$baseUrl/api/v1/auth/verify-otp" -Method Post -Body $verifyData -ContentType "application/json; charset=utf-8"
    Write-Host "SUCCESS!" -ForegroundColor Green
    $verifyResp | ConvertTo-Json -Depth 5
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    $reader = [System.IO.StreamReader]::new($_.Exception.Response.GetResponseStream())
    $body = $reader.ReadToEnd()
    Write-Host "VerifyOTP failed (HTTP $statusCode): $body" -ForegroundColor Red
    exit 1
}

# Full Register -> VerifyOTP test
# Start server with: $env:DEBUG_OTP="1"; go run ./cmd/server
# Then run this script in another terminal

$base = "http://localhost:8080"
$mobile = "0999" + (Get-Random -Min 1000000 -Max 9999999).ToString()
$reg = @{
    mobile_number = $mobile
    national_identity_code = "1234567890"
    password = "Test1234!"
    birth_date = "1990-01-15"
    first_name = "Test"
    last_name = "User"
    email = "test$mobile@example.com"
} | ConvertTo-Json

Write-Host "1. Register ($mobile)..." -ForegroundColor Cyan
$r = Invoke-RestMethod -Uri "$base/api/v1/auth/register" -Method Post -Body $reg -ContentType "application/json; charset=utf-8"
$otp = $r.object.otp_code
if (-not $otp) {
    Write-Host "No OTP in response! Start server with: `$env:DEBUG_OTP='1'; go run ./cmd/server" -ForegroundColor Red
    exit 1
}
Write-Host "   OTP: $otp" -ForegroundColor Green

Write-Host "2. VerifyOTP..." -ForegroundColor Cyan
$v = @{ mobile_number = $mobile; otp_code = $otp } | ConvertTo-Json
try {
    $verify = Invoke-RestMethod -Uri "$base/api/v1/auth/verify-otp" -Method Post -Body $v -ContentType "application/json; charset=utf-8"
    Write-Host "   SUCCESS! User: $($verify.object.user_id)" -ForegroundColor Green
} catch {
    Write-Host "   FAILED: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

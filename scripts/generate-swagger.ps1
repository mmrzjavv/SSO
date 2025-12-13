# Generate Swagger documentation

Write-Host "Generating Swagger documentation..." -ForegroundColor Cyan

# Add Go bin to PATH
$goBinPath = "$env:USERPROFILE\go\bin"
if ($env:GOPATH) {
    $goBinPath = "$env:GOPATH\bin"
}

if (Test-Path $goBinPath) {
    $env:Path += ";$goBinPath"
}

# Check if swag is installed
try {
    $swagVersion = & swag --version 2>&1
    Write-Host "Swag version: $swagVersion" -ForegroundColor Green
} catch {
    Write-Host "Swag not found. Installing..." -ForegroundColor Yellow
    go install github.com/swaggo/swag/cmd/swag@latest
    $env:Path += ";$goBinPath"
}

# Generate docs
Write-Host "Generating Swagger docs..." -ForegroundColor Yellow
cd cmd/server
swag init -g main.go -o ../../internal/delivery/http/swagger/docs

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Swagger documentation generated successfully!" -ForegroundColor Green
    Write-Host "📖 Access Swagger UI at: http://localhost:8080/swagger" -ForegroundColor Cyan
} else {
    Write-Host "❌ Failed to generate Swagger docs" -ForegroundColor Red
}

cd ../..



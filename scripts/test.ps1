# CIBP Test Script

# Set error handling  
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

Write-Host "🧪 Running CIBP Test Suite..." -ForegroundColor Green

# Unit tests
Write-Host "📋 Running unit tests..."
go test -v ./pkg/cibp

# Integration tests
if (Test-Path "./test/integration") {
    Write-Host "🔗 Running integration tests..."
    go test -v ./test/integration
}

# Benchmark tests
Write-Host "📊 Running benchmarks..."
go test -bench=. -benchmem ./pkg/cibp

# Test coverage
Write-Host "📈 Generating test coverage..."
go test -coverprofile=coverage.out ./pkg/cibp
go tool cover -html=coverage.out -o coverage.html

Write-Host "✅ All tests completed!" -ForegroundColor Green
Write-Host ""
Write-Host "📁 Output:"
Write-Host "  - coverage.out       (Coverage data)"
Write-Host "  - coverage.html      (Coverage report)"
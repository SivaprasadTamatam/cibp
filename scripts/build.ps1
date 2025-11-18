# CIBP Build Script

# Set error handling
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

Write-Host "🔨 Building CIBP Project..." -ForegroundColor Green

# Build main package
Write-Host "📦 Building main package..."
go build -v ./pkg/cibp

# Build CLI tools
Write-Host "🛠️  Building CLI tools..."
go build -o bin/cibpctl.exe ./cmd/cibpctl
go build -o bin/cibp-gen.exe ./cmd/cibp-gen

# Run tests
Write-Host "🧪 Running tests..."
go test -v ./pkg/cibp

# Run benchmarks
Write-Host "📊 Running benchmarks..."
go test -bench=. -benchmem ./pkg/cibp

# Build examples
Write-Host "💡 Building examples..."
go build -o bin/demo.exe ./examples/go

Write-Host "✅ Build completed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "📁 Output:"
Write-Host "  - bin/cibpctl.exe    (CLI inspection tool)"
Write-Host "  - bin/cibp-gen.exe   (Code generator)"
Write-Host "  - bin/demo.exe       (Demo application)"
@echo off
REM ============================================================================
REM NEPHRO-DETECT - Build and Run Script
REM Sistem Deteksi Dini Batu Ginjal Berbasis μPADs
REM ============================================================================

echo.
echo ============================================================================
echo   NEPHRO-DETECT API Server
echo   Sistem Deteksi Dini Batu Ginjal (Nefrolitiasis) Berbasis μPADs
echo   Target Akurasi: 99%%
echo ============================================================================
echo.

REM Check Go installation
echo [1/5] Checking Go installation...
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: Go is not installed or not in PATH
    echo Please install Go 1.21+ from https://golang.org/dl/
    exit /b 1
)
echo OK: Go is installed

REM Download dependencies
echo.
echo [2/5] Downloading dependencies...
go mod download
if %errorlevel% neq 0 (
    echo ERROR: Failed to download dependencies
    exit /b 1
)
echo OK: Dependencies downloaded

REM Build application
echo.
echo [3/5] Building application...
go build -o nephro-detect.exe ./cmd/api
if %errorlevel% neq 0 (
    echo ERROR: Build failed
    exit /b 1
)
echo OK: Build successful - nephro-detect.exe created

REM Run tests
echo.
echo [4/5] Running code verification...
go vet ./...
if %errorlevel% neq 0 (
    echo WARNING: go vet found issues
) else (
    echo OK: go vet passed
)

REM Show build info
echo.
echo [5/5] Build Information
echo ----------------------------------------------------------------------------
echo Build Time: %DATE% %TIME%
echo Go Version: 
go version
echo Package: github.com/partayasa/nephro-detect
echo Output: nephro-detect.exe
echo ----------------------------------------------------------------------------
echo.

echo ============================================================================
echo   BUILD SUCCESSFUL
echo ============================================================================
echo.
echo Next Steps:
echo 1. Setup PostgreSQL database:
echo    - createdb nephro_detect
echo    - psql -d nephro_detect -f migrations/001_init_schema.sql
echo.
echo 2. Set environment variables:
echo    - set DATABASE_URL=postgres://user:pass@localhost:5432/nephro_detect?sslmode=disable
echo    - set ENCRYPTION_KEY=your-32-byte-secret-key
echo.
echo 3. Run the server:
echo    - nephro-detect.exe
echo    or
echo    - go run ./cmd/api
echo.
echo API will be available at: http://localhost:8080
echo Health check endpoint: http://localhost:8080/api/v1/health
echo.
echo ============================================================================

pause

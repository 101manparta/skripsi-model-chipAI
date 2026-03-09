@echo off
REM ============================================================================
REM NEPHRO-DETECT - Quick Start Script
REM ============================================================================

echo.
echo ============================================================================
echo   Starting NEPHRO-DETECT API Server...
echo ============================================================================
echo.

REM Set default environment variables if not set
if "%DATABASE_URL%"=="" set DATABASE_URL=postgres://nephro:nephro@localhost:5432/nephro_detect?sslmode=disable
if "%ENCRYPTION_KEY%"=="" set ENCRYPTION_KEY=default-dev-key-change-in-production
if "%PORT%"=="" set PORT=:8080
if "%ENVIRONMENT%"=="" set ENVIRONMENT=development

echo Configuration:
echo - Database: %DATABASE_URL%
echo - Port: %PORT%
echo - Environment: %ENVIRONMENT%
echo.
echo Starting server...
echo.

REM Run the application
go run ./cmd/api

pause

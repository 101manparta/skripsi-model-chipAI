@echo off
REM ============================================================================
REM NEPHRO-DETECT - GitHub Setup Script
REM Initializes Git repository and prepares for GitHub push
REM ============================================================================

echo.
echo ============================================================================
echo   NEPHRO-DETECT - GitHub Repository Setup
echo   Sistem Deteksi Dini Batu Ginjal Berbasis μPADs
echo ============================================================================
echo.

REM Check if Git is installed
git --version >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: Git is not installed or not in PATH
    echo Please install Git from https://git-scm.com/downloads
    pause
    exit /b 1
)

echo [1/6] Git is installed - OK
echo.

REM Check if already a Git repository
if exist .git (
    echo Repository already initialized.
    echo To reinitialize, delete the .git folder first.
    echo.
) else (
    echo [2/6] Initializing Git repository...
    git init
    if %errorlevel% neq 0 (
        echo ERROR: Failed to initialize Git repository
        pause
        exit /b 1
    )
    echo OK: Git repository initialized
    echo.
)

REM Configure Git user (if not already configured)
git config user.name >nul 2>&1
if %errorlevel% neq 0 (
    echo [3/6] Configuring Git user...
    echo.
    set /p GIT_USER_NAME="Enter your Git username (e.g., partayasa): "
    git config user.name "%GIT_USER_NAME%"
    
    set /p GIT_USER_EMAIL="Enter your Git email (e.g., email@example.com): "
    git config user.email "%GIT_USER_EMAIL%"
    
    echo OK: Git user configured
    echo.
) else (
    echo [3/6] Git user already configured - OK
    echo.
)

REM Create initial commit
echo [4/6] Creating initial commit...
git add .
if %errorlevel% neq 0 (
    echo ERROR: Failed to stage files
    pause
    exit /b 1
)

git commit -m "feat: Initial release of Nephro-Detect system

- Implemented Clean Architecture with Golang
- Added image processing (homomorphic filtering, color correction)
- Implemented RGB to CIELAB conversion for colorimetry
- Added polynomial regression for calcium concentration calculation
- Implemented JWT RSA-256 authentication
- Added AES-256 encryption for sensitive data
- Created PostgreSQL schema with audit trail
- Added Docker and CI/CD configuration
- Target accuracy: 99% clinical accuracy

Co-authored-by: I Nyoman Parta Yasa"
if %errorlevel% neq 0 (
    echo ERROR: Failed to create commit
    pause
    exit /b 1
)
echo OK: Initial commit created
echo.

REM Create main branch
echo [5/6] Setting up main branch...
git branch -M main
echo OK: Main branch created
echo.

echo [6/6] Setup Summary
echo ============================================================================
echo.
echo Git Repository Status:
git status
echo.
echo Recent Commits:
git log --oneline -5
echo.
echo ============================================================================
echo.
echo NEXT STEPS TO PUSH TO GITHUB:
echo.
echo 1. Create a new repository on GitHub:
echo    - Go to https://github.com/new
echo    - Repository name: skripsi-model-chipAI
echo    - Description: Sistem Deteksi Dini Batu Ginjal Berbasis μPADs
echo    - DO NOT initialize with README (we already have one)
echo.
echo 2. Link your local repository to GitHub:
echo    git remote add origin https://github.com/YOUR_USERNAME/skripsi-model-chipAI.git
echo.
echo 3. Push to GitHub:
echo    git push -u origin main
echo.
echo 4. Enable GitHub Actions:
echo    - Go to Actions tab on GitHub
echo    - Enable workflows if needed
echo.
echo 5. Configure repository secrets (for CI/CD):
echo    - Settings ^> Secrets and variables ^> Actions
echo    - Add: ENCRYPTION_KEY, DATABASE_URL, etc.
echo.
echo ============================================================================
echo.
echo For security, the following files are excluded from Git (.gitignore):
echo - .env (contains secrets)
echo - *.exe, *.key, *.pem (binaries and keys)
echo - logs/, data/ (runtime data)
echo.
echo IMPORTANT: Never commit .env file with real credentials!
echo Use .env.example as template and share that instead.
echo.
echo ============================================================================

pause

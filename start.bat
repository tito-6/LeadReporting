@echo off
echo ========================================
echo   LeadTrackerPro - Starting Server
echo ========================================
echo.

REM Check if Go is installed
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo [ERROR] Go is not installed or not in PATH!
    echo Please install Go from https://golang.org/dl/
    pause
    exit /b 1
)

echo [INFO] Go version:
go version
echo.

REM Check if dependencies are installed
echo [INFO] Installing dependencies...
go mod download
if %ERRORLEVEL% NEQ 0 (
    echo [ERROR] Failed to download dependencies!
    pause
    exit /b 1
)
echo [SUCCESS] Dependencies installed!
echo.

REM Start the server
echo [INFO] Starting LeadTrackerPro server...
echo [INFO] Server will be available at: http://localhost:8083
echo [INFO] Press Ctrl+C to stop the server
echo.
echo ========================================
echo.

go run cmd/server/main.go

pause

@echo off
REM GitHub Streaming Backup & Restore - Environment Setup Script for Windows
REM This script loads environment variables from .env file and runs the application

echo Loading environment variables from .env file...

if not exist .env (
    echo ERROR: .env file not found!
    echo Please copy .env.example to .env and configure it with your values.
    exit /b 1
)

REM Read and set environment variables from .env file
for /f "usebackq tokens=1,* delims==" %%a in (".env") do (
    REM Skip empty lines and comments
    echo %%a | findstr /r "^#" >nul
    if errorlevel 1 (
        if not "%%a"=="" (
            set "%%a=%%b"
        )
    )
)

echo Environment variables loaded successfully!
echo.

REM Check if we should just set variables or run the application
if "%1"=="--set-only" (
    echo Environment variables have been set for this session.
    exit /b 0
)

REM Run the application
echo Starting GitHub Streaming Backup & Restore...
echo.

go run .

if errorlevel 1 (
    echo.
    echo ERROR: Application failed! Check the error messages above.
    exit /b 1
)

echo.
echo Application completed successfully!

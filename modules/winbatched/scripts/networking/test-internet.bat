@echo off
echo Checking internet connection...
ping -n 1 8.8.8.8 >nul

if errorlevel 1 (
    echo ❌ No internet connection.
) else (
    echo ✅ Internet connection is active.
)
pause

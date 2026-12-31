@echo off
:: Check for admin
net session >nul 2>&1
if %errorlevel%==0 (
    echo âœ… Running as administrator.
) else (
    echo í´’ This script needs to run as administrator. Restarting with elevated privileges...
    powershell -Command "Start-Process '%~f0' -Verb runAs"
    exit /b
)
pause

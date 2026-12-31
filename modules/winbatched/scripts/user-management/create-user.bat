@echo off
set /p username=Enter the username:
set /p password=Enter the password:
net user %username% %password% /add
if %errorlevel%==0 (
    echo ✅ User %username% created successfully.
) else (
    echo ❌ Failed to create user.
)
pause

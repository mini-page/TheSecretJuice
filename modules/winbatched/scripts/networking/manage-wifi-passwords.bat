@echo off
setlocal enabledelayedexpansion
:: Show menu options
echo ================================
echo Wi-Fi Password Management
echo ================================
echo 1. Show saved Wi-Fi passwords
echo 2. Export Wi-Fi passwords to file
echo 3. Exit
echo ================================
set /p choice=Choose an option (1, 2, or 3):
:: Option 1: Show saved Wi-Fi passwords
if "%choice%"=="1" (
    echo === Showing Saved Wi-Fi Passwords ===
    set profilesFound=false
    
    :: Get list of all profiles
    for /f "tokens=2 delims=:" %%a in ('netsh wlan show profiles ^| findstr /C:"All User Profile"') do (
        set ssid=%%a
        :: Remove leading space
        set ssid=!ssid:~1!
        set profilesFound=true
        echo Found network: !ssid!
        
        :: Check and get password for the network
        for /f "tokens=2 delims=:" %%x in ('netsh wlan show profile name^="!ssid!" key^=clear ^| findstr /C:"Key Content"') do (
            set password=%%x
            :: Remove leading space
            set password=!password:~1!
            echo Password for !ssid!: !password!
            echo -------------------------------------
        )
    )
    
    if not !profilesFound! == true (
        echo No Wi-Fi profiles found or no saved passwords.
    )
    pause
)
:: Option 2: Export Wi-Fi passwords to a file
if "%choice%"=="2" (
    echo === Exporting Wi-Fi Passwords ===
    echo Wi-Fi Network Passwords > wifi-passwords.txt
    echo =============================== >> wifi-passwords.txt
    set profilesFound=false
    
    :: Get list of all profiles
    for /f "tokens=2 delims=:" %%a in ('netsh wlan show profiles ^| findstr /C:"All User Profile"') do (
        set ssid=%%a
        :: Remove leading space
        set ssid=!ssid:~1!
        set profilesFound=true
        echo Exporting: !ssid!
        
        :: Get password for the network
        for /f "tokens=2 delims=:" %%x in ('netsh wlan show profile name^="!ssid!" key^=clear ^| findstr /C:"Key Content"') do (
            set password=%%x
            :: Remove leading space
            set password=!password:~1!
            echo !ssid!: !password! >> wifi-passwords.txt
        )
    )
    
    if not !profilesFound! == true (
        echo No Wi-Fi profiles found or no saved passwords.
    ) else (
        echo Export complete. Wi-Fi passwords saved to wifi-passwords.txt
    )
    pause
)
:: Option 3: Exit
if "%choice%"=="3" (
    echo Exiting...
    exit /b
)
:: Invalid option
if not "%choice%"=="1" if not "%choice%"=="2" if not "%choice%"=="3" (
    echo Invalid choice. Please enter a valid option (1, 2, or 3).
    pause
)
endlocal
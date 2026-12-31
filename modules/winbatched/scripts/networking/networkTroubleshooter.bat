@echo off
setlocal enabledelayedexpansion

:: Network Troubleshooting Toolkit
:: All-in-one network diagnostic and repair tool
:: Author: WinBatched

:menu
cls
color 1F
echo ================================================
echo           NETWORK TROUBLESHOOTING TOOLKIT
echo ================================================
echo.
echo  [1] Quick Network Test
echo  [2] Reset Network Stack
echo  [3] DNS Cache Flush
echo  [4] Network Adapter Reset
echo  [5] Connection Speed Test
echo  [6] Show All Open Ports
echo  [7] Trace Route Tool
echo  [8] Complete Network Report
echo  [9] Exit
echo.
echo ================================================
echo.

set /p choice=Select an option (1-9): 

if "%choice%"=="1" goto quicktest
if "%choice%"=="2" goto resetstack
if "%choice%"=="3" goto dnsflush
if "%choice%"=="4" goto resetadapter
if "%choice%"=="5" goto speedtest
if "%choice%"=="6" goto openports
if "%choice%"=="7" goto traceroute
if "%choice%"=="8" goto networkreport
if "%choice%"=="9" goto exit

echo Invalid choice. Please try again.
timeout /t 2 >nul
goto menu

:quicktest
cls
echo ================================================
echo              QUICK NETWORK TEST
echo ================================================
echo.
echo Testing local connection...
ping 127.0.0.1 -n 2 | find "TTL="
if %errorlevel% == 0 (
    echo [√] Local connection: GOOD
) else (
    echo [X] Local connection: FAILED
)

echo.
echo Testing DNS resolution...
ping www.google.com -n 1 -w 3000 | find "TTL="
if %errorlevel% == 0 (
    echo [√] DNS resolution: GOOD
) else (
    echo [X] DNS resolution: FAILED
)

echo.
echo Testing internet connection...
ping 8.8.8.8 -n 4 | find "TTL="
if %errorlevel% == 0 (
    echo [√] Internet connection: GOOD
    for /f "tokens=5" %%a in ('ping 8.8.8.8 -n 4 ^| find "Average"') do set avgping=%%a
    echo     Average ping: %avgping%
) else (
    echo [X] Internet connection: FAILED
)

echo.
echo Testing current IP configuration:
ipconfig | find "IPv4"

echo.
pause
goto menu

:resetstack
cls
echo ================================================
echo              RESET NETWORK STACK
echo ================================================
echo.
echo This will reset TCP/IP stack, Winsock catalog, and IP addresses.
echo Your network connection will be temporarily disrupted.
echo.
set /p confirm=Are you sure you want to continue? (Y/N): 

if /i not "%confirm%"=="Y" goto menu

echo.
echo Resetting network stack, please wait...
echo.

echo Releasing IP addresses...
ipconfig /release >nul

echo Resetting Winsock catalog...
netsh winsock reset >nul

echo Resetting TCP/IP stack...
netsh int ip reset >nul

echo Flushing DNS cache...
ipconfig /flushdns >nul

echo Renewing IP addresses...
ipconfig /renew >nul

echo.
echo Network stack has been successfully reset!
echo It's recommended to restart your computer for changes to take full effect.
echo.
pause
goto menu

:dnsflush
cls
echo ================================================
echo                DNS CACHE FLUSH
echo ================================================
echo.
echo Flushing DNS resolver cache...
ipconfig /flushdns
echo.
echo Registering DNS...
ipconfig /registerdns
echo.
echo DNS cache has been successfully flushed and re-registered!
echo.
pause
goto menu

:resetadapter
cls
echo ================================================
echo             NETWORK ADAPTER RESET
echo ================================================
echo.
echo Available network adapters:
echo.
set counter=0
for /f "skip=3 tokens=3*" %%a in ('netsh interface show interface') do (
    set /a counter+=1
    echo  !counter!: %%a %%b
    set "adapter!counter!=%%a %%b"
)

echo.
set /p adapterChoice=Enter the number of the adapter to reset: 

if not defined adapter%adapterChoice% (
    echo Invalid adapter selection.
    pause
    goto resetadapter
)

call set selectedAdapter=%%adapter%adapterChoice%%%
echo.
echo Resetting adapter: %selectedAdapter%
echo.
echo Disabling network adapter...
netsh interface set interface name="%selectedAdapter%" admin=disable
timeout /t 5 >nul
echo Enabling network adapter...
netsh interface set interface name="%selectedAdapter%" admin=enable
echo.
echo Network adapter has been successfully reset!
echo.
pause
goto menu

:speedtest
cls
echo ================================================
echo               CONNECTION SPEED TEST
echo ================================================
echo.
echo Running speed test (basic version)...
echo.
echo Testing download speed (using ping method)...
for /f "tokens=7 delims== " %%a in ('ping www.google.com -n 20 ^| find "Average"') do set avgping=%%a
echo Average ping: %avgping%

echo.
echo Testing packet loss...
for /f "tokens=1 delims=( " %%a in ('ping 8.8.8.8 -n 25 ^| find "Lost = "') do set packetloss=%%a
echo Packet loss: %packetloss%

echo.
echo For more accurate speed testing, please use an online speed test service
echo such as speedtest.net or fast.com
echo.
pause
goto menu

:openports
cls
echo ================================================
echo                 OPEN PORTS SCAN
echo ================================================
echo.
echo Scanning for open ports and connections...
echo.
netstat -ano | find "LISTENING"
echo.
echo Displaying processes using network connections:
echo.
netstat -ano | find "ESTABLISHED"
echo.
pause
goto menu

:traceroute
cls
echo ================================================
echo                 TRACE ROUTE TOOL
echo ================================================
echo.
set /p target=Enter website or IP to trace (default: www.google.com): 
if "%target%"=="" set target=www.google.com
echo.
echo Tracing route to %target%...
echo.
tracert -d %target%
echo.
pause
goto menu

:networkreport
cls
echo ================================================
echo              COMPLETE NETWORK REPORT
echo ================================================
echo.

:: Create output file with timestamp
set timestamp=%date:~-4,4%%date:~-10,2%%date:~-7,2%_%time:~0,2%%time:~3,2%%time:~6,2%
set timestamp=%timestamp: =0%
set reportfile=NetworkReport_%timestamp%.txt

echo Generating complete network report... Please wait.
echo This may take a minute to complete.
echo.

:: Start collecting information
echo ================================================ > %reportfile%
echo           NETWORK DIAGNOSTIC REPORT >> %reportfile%
echo           Generated: %date% %time% >> %reportfile%
echo ================================================ >> %reportfile%
echo. >> %reportfile%

echo === IP CONFIGURATION === >> %reportfile%
ipconfig /all >> %reportfile%
echo. >> %reportfile%

echo === ROUTING TABLE === >> %reportfile%
route print >> %reportfile%
echo. >> %reportfile%

echo === ARP TABLE === >> %reportfile%
arp -a >> %reportfile%
echo. >> %reportfile%

echo === NETSTAT (ACTIVE CONNECTIONS) === >> %reportfile%
netstat -ano >> %reportfile%
echo. >> %reportfile%

echo === DNS CACHE === >> %reportfile%
ipconfig /displaydns >> %reportfile%
echo. >> %reportfile%

echo === PING TESTS === >> %reportfile%
echo Testing local connection... >> %reportfile%
ping 127.0.0.1 -n 4 >> %reportfile%
echo. >> %reportfile%

echo Testing default gateway... >> %reportfile%
for /f "tokens=3" %%i in ('ipconfig ^| find "Default Gateway"') do (
    ping %%i -n 4 >> %reportfile%
    goto :continue1
)
:continue1
echo. >> %reportfile%

echo Testing internet connection (Google DNS)... >> %reportfile%
ping 8.8.8.8 -n 4 >> %reportfile%
echo. >> %reportfile%

echo Testing DNS resolution... >> %reportfile%
ping www.google.com -n 4 >> %reportfile%
echo. >> %reportfile%

echo === TRACEROUTE TO GOOGLE === >> %reportfile%
tracert -d -h 15 www.google.com >> %reportfile%
echo. >> %reportfile%

echo === NETWORK ADAPTER INFORMATION === >> %reportfile%
wmic nic get Name, AdapterType, MACAddress, NetConnectionID, NetEnabled, Speed /format:list >> %reportfile%
echo. >> %reportfile%

echo Report generated successfully: %reportfile%
echo.
echo Opening report...
start notepad %reportfile%

pause
goto menu

:exit
cls
echo Thank you for using the Network Troubleshooting Toolkit!
echo Goodbye!
timeout /t 3 >nul
endlocal
exit /b 0
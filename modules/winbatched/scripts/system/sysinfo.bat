@echo off
setlocal enabledelayedexpansion

:: System Information Reporter
:: Collects comprehensive system information and saves to a file
:: Author: WinBatched

echo ================================================
echo        COMPREHENSIVE SYSTEM INFORMATION
echo ================================================
echo.

:: Create output file with timestamp
set timestamp=%date:~-4,4%%date:~-10,2%%date:~-7,2%_%time:~0,2%%time:~3,2%%time:~6,2%
set timestamp=%timestamp: =0%
set outputfile=SystemInfo_%timestamp%.txt

echo Generating system report... Please wait.
echo.

:: Start collecting information
echo ================================================ > %outputfile%
echo        SYSTEM INFORMATION REPORT >> %outputfile%
echo        Generated: %date% %time% >> %outputfile%
echo ================================================ >> %outputfile%
echo. >> %outputfile%

:: Basic System Information
echo === SYSTEM OVERVIEW === >> %outputfile%
systeminfo | findstr /C:"OS" /C:"System Type" /C:"System Model" /C:"Domain" /C:"Manufacturer" /C:"Total Physical Memory" >> %outputfile%
echo. >> %outputfile%

:: Processor Information
echo === PROCESSOR INFORMATION === >> %outputfile%
wmic cpu get Name, MaxClockSpeed, NumberOfCores, NumberOfLogicalProcessors /format:list >> %outputfile%
echo. >> %outputfile%

:: Disk Information
echo === DISK INFORMATION === >> %outputfile%
wmic diskdrive get Model, Size, Status /format:list >> %outputfile%
echo. >> %outputfile%

echo === DISK SPACE === >> %outputfile%
wmic logicaldisk get DeviceID, Size, FreeSpace, FileSystem, VolumeName /format:list >> %outputfile%
echo. >> %outputfile%

:: Network Information
echo === NETWORK ADAPTERS === >> %outputfile%
wmic nic get Name, MACAddress, AdapterType, NetConnectionID, NetEnabled /format:list >> %outputfile%
echo. >> %outputfile%

echo === IP CONFIGURATION === >> %outputfile%
ipconfig /all >> %outputfile%
echo. >> %outputfile%

:: Startup Programs
echo === STARTUP PROGRAMS === >> %outputfile%
wmic startup get Caption, Command, Location, User /format:list >> %outputfile%
echo. >> %outputfile%

:: Installed Software
echo === INSTALLED SOFTWARE === >> %outputfile%
wmic product get Name, Version, Vendor /format:list >> %outputfile%
echo. >> %outputfile%

:: Windows Updates
echo === INSTALLED UPDATES === >> %outputfile%
wmic qfe get HotFixID, InstalledOn, Description /format:list >> %outputfile%
echo. >> %outputfile%

:: Services
echo === SERVICES STATUS === >> %outputfile%
sc query type= service state= all | find /v "SERVICE_NAME" | find /v "DISPLAY_NAME" >> %outputfile%
echo. >> %outputfile%

:: Event Logs - System Errors
echo === RECENT SYSTEM ERRORS === >> %outputfile%
wmic nteventlog where LogFileName='System' GET /format:list | find "Error" /i >> %outputfile%
echo. >> %outputfile%

echo Report generated successfully: %outputfile%
echo.
echo Opening report...
start notepad %outputfile%

endlocal
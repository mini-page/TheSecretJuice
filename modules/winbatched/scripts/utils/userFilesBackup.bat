@echo off
setlocal enabledelayedexpansion

:: User Files Backup Tool
:: Creates a backup of user documents, pictures, and other important files
:: Author: WinBatched

cls
color 9F
echo ================================================
echo              USER FILES BACKUP TOOL
echo ================================================
echo.

:: Check for admin rights
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo This script works best with admin rights, but will continue anyway.
    echo Some files might not be accessible.
    echo.
)

:: Set date format for backup folder name
set day=%date:~-10,2%
set month=%date:~-7,2%
set year=%date:~-4,4%
set hour=%time:~0,2%
set hour=%hour: =0%
set min=%time:~3,2%
set sec=%time:~6,2%
set backupTime=%year%%month%%day%_%hour%%min%

:: Select backup destination
echo Select backup destination:
echo.
echo [1] External drive (Recommended)
echo [2] Network location
echo [3] Custom location
echo.
set /p backupChoice=Enter choice (1-3): 

if "%backupChoice%"=="1" (
    :: List available drives
    echo.
    echo Available drives:
    echo.
    wmic logicaldisk get caption, description | findstr /v "C:"
    echo.
    set /p driveLetter=Enter drive letter (e.g., D:): 
    set "backupDest=%driveLetter%\Backups\UserBackup_%backupTime%"
) else if "%backupChoice%"=="2" (
    set /p networkPath=Enter network path (e.g., \\server\share): 
    set "backupDest=%networkPath%\Backups\UserBackup_%backupTime%"
) else if "%backupChoice%"=="3" (
    set /p customPath=Enter custom path: 
    set "backupDest=%customPath%\UserBackup_%backupTime%"
) else (
    echo Invalid choice. Using default location...
    set "backupDest=%USERPROFILE%\Desktop\UserBackup_%backupTime%"
)

:: Create the backup directory
mkdir "%backupDest%" 2>nul
if not exist "%backupDest%" (
    echo Error: Could not create backup directory.
    echo Please check permissions and try again.
    pause
    exit /b 1
)

echo.
echo Backup will be created in: %backupDest%
echo.

:: Ask which data to back up
echo Select what to back up:
echo.
echo [1] Full backup (Documents, Pictures, Videos, Music, Desktop, Downloads)
echo [2] Documents only
echo [3] Pictures only
echo [4] Custom selection
echo.
set /p dataChoice=Enter choice (1-4): 

:: Set up backup log
set "logFile=%backupDest%\backup_log.txt"
echo Backup performed on %date% at %time% > "%logFile%"
echo User: %USERNAME% >> "%logFile%"
echo Computer: %COMPUTERNAME% >> "%logFile%"
echo. >> "%logFile%"
echo Files backed up: >> "%logFile%"
echo. >> "%logFile%"

:: Create backup function
:doBackup
set "sourceDir=%~1"
set "targetSubDir=%~2"
set "pattern=%~3"

if not exist "%sourceDir%" goto :eof

echo Creating backup of %targetSubDir%...
mkdir "%backupDest%\%targetSubDir%" 2>nul

if "%pattern%"=="" (
    echo Copying all files from %sourceDir% to %backupDest%\%targetSubDir%
    xcopy "%sourceDir%" "%backupDest%\%targetSubDir%" /E /H /C /I /Y /Q
    echo %targetSubDir% - Backed up at %time% >> "%logFile%"
) else (
    echo Copying %pattern% files from %sourceDir% to %backupDest%\%targetSubDir%
    xcopy "%sourceDir%\%pattern%" "%backupDest%\%targetSubDir%" /E /H /C /I /Y /Q
    echo %targetSubDir% (%pattern%) - Backed up at %time% >> "%logFile%"
)
goto :eof

:: Process backup choice
if "%dataChoice%"=="1" (
    echo.
    echo Starting full backup. This may take some time...
    echo.
    call :doBackup "%USERPROFILE%\Documents" "Documents"
    call :doBackup "%USERPROFILE%\Pictures" "Pictures"
    call :doBackup "%USERPROFILE%\Videos" "Videos"
    call :doBackup "%USERPROFILE%\Music" "Music"
    call :doBackup "%USERPROFILE%\Desktop" "Desktop"
    call :doBackup "%USERPROFILE%\Downloads" "Downloads"
    call :doBackup "%APPDATA%\Microsoft\Outlook" "Outlook" "*.pst"
    call :doBackup "%APPDATA%\Microsoft\Signatures" "Signatures"
    
    :: Backup browser bookmarks for popular browsers
    call :doBackup "%LOCALAPPDATA%\Google\Chrome\User Data\Default" "Chrome_Bookmarks" "Bookmarks"
    call :doBackup "%APPDATA%\Mozilla\Firefox\Profiles" "Firefox_Profiles"
    call :doBackup "%LOCALAPPDATA%\Microsoft\Edge\User Data\Default" "Edge_Bookmarks" "Bookmarks"
    
) else if "%dataChoice%"=="2" (
    echo.
    echo Backing up Documents folder...
    echo.
    call :doBackup "%USERPROFILE%\Documents" "Documents"
    
) else if "%dataChoice%"=="3" (
    echo.
    echo Backing up Pictures folder...
    echo.
    call :doBackup "%USERPROFILE%\Pictures" "Pictures"
    
) else if "%dataChoice%"=="4" (
    echo.
    echo Custom backup selected.
    echo Enter 'Y' for each item you wish to back up:
    echo.
    
    set /p doDocuments=Documents (Y/N): 
    if /i "%doDocuments%"=="Y" call :doBackup "%USERPROFILE%\Documents" "Documents"
    
    set /p doPictures=Pictures (Y/N): 
    if /i "%doPictures%"=="Y" call :doBackup "%USERPROFILE%\Pictures" "Pictures"
    
    set /p doVideos=Videos (Y/N): 
    if /i "%doVideos%"=="Y" call :doBackup "%USERPROFILE%\Videos" "Videos"
    
    set /p doMusic=Music (Y/N): 
    if /i "%doMusic%"=="Y" call :doBackup "%USERPROFILE%\Music" "Music"
    
    set /p doDesktop=Desktop (Y/N): 
    if /i "%doDesktop%"=="Y" call :doBackup "%USERPROFILE%\Desktop" "Desktop"
    
    set /p doDownloads=Downloads (Y/N): 
    if /i "%doDownloads%"=="Y" call :doBackup "%USERPROFILE%\Downloads" "Downloads"
    
    set /p doOutlook=Outlook PST files (Y/N): 
    if /i "%doOutlook%"=="Y" call :doBackup "%APPDATA%\Microsoft\Outlook" "Outlook" "*.pst"
    
    set /p doBookmarks=Browser Bookmarks (Y/N): 
    if /i "%doBookmarks%"=="Y" (
        call :doBackup "%LOCALAPPDATA%\Google\Chrome\User Data\Default" "Chrome_Bookmarks" "Bookmarks"
        call :doBackup "%APPDATA%\Mozilla\Firefox\Profiles" "Firefox_Profiles"
        call :doBackup "%LOCALAPPDATA%\Microsoft\Edge\User Data\Default" "Edge_Bookmarks" "Bookmarks"
    )
    
) else (
    echo Invalid choice. Backup aborted.
    pause
    exit /b 1
)

:: Create summary file
echo ================================================ >> "%logFile%"
echo Backup Summary: >> "%logFile%"
echo. >> "%logFile%"
echo Total space used: >> "%logFile%"
for /f "tokens=3" %%a in ('dir "%backupDest%" /-c ^| find "bytes"') do set backupSize=%%a
echo %backupSize% bytes >> "%logFile%"
echo. >> "%logFile%"
echo Backup completed at %time% on %date% >> "%logFile%"
echo ================================================ >> "%logFile%"

:: Optional: Create a ZIP archive of the backup
echo.
set /p createZip=Would you like to create a ZIP archive of this backup? (Y/N): 
if /i "%createZip%"=="Y" (
    echo.
    echo Creating ZIP archive. This might take a while for large backups...
    
    :: Check if PowerShell is available for better compression
    powershell $PSVersionTable.PSVersion.Major >nul 2>&1
    if %errorlevel% equ 0 (
        echo Using PowerShell for compression...
        powershell -Command "Compress-Archive -Path '%backupDest%\*' -DestinationPath '%backupDest%.zip'" >nul 2>&1
    ) else (
        :: Fallback to VBS zip method
        echo Using VBScript for compression...
        
        echo Set objFSO = CreateObject("Scripting.FileSystemObject") > "%temp%\zipmaker.vbs"
        echo InputFolder = "%backupDest%" >> "%temp%\zipmaker.vbs"
        echo ZipFile = "%backupDest%.zip" >> "%temp%\zipmaker.vbs"
        echo CreateZipFile ZipFile >> "%temp%\zipmaker.vbs"
        echo Sub CreateZipFile(zipFileName) >> "%temp%\zipmaker.vbs"
        echo   Set objShell = CreateObject("Shell.Application") >> "%temp%\zipmaker.vbs"
        echo   Set objSource = objShell.NameSpace(InputFolder) >> "%temp%\zipmaker.vbs"
        echo   Set objFSO = CreateObject("Scripting.FileSystemObject") >> "%temp%\zipmaker.vbs"
        echo   If objFSO.FileExists(zipFileName) Then objFSO.DeleteFile zipFileName >> "%temp%\zipmaker.vbs"
        echo   Set objZip = objShell.NameSpace(zipFileName) >> "%temp%\zipmaker.vbs"
        echo   If Not objZip Is Nothing Then >> "%temp%\zipmaker.vbs"
        echo     If Not objSource Is Nothing Then >> "%temp%\zipmaker.vbs"
        echo       objZip.CopyHere objSource.Items >> "%temp%\zipmaker.vbs"
        echo       Do Until objZip.Items.Count = objSource.Items.Count >> "%temp%\zipmaker.vbs"
        echo         WScript.Sleep 1000 >> "%temp%\zipmaker.vbs"
        echo       Loop >> "%temp%\zipmaker.vbs"
        echo     End If >> "%temp%\zipmaker.vbs"
        echo   End If >> "%temp%\zipmaker.vbs"
        echo End Sub >> "%temp%\zipmaker.vbs"
        
        cscript //nologo "%temp%\zipmaker.vbs"
        del "%temp%\zipmaker.vbs" >nul 2>&1
    )
    
    if exist "%backupDest%.zip" (
        echo ZIP archive created successfully: %backupDest%.zip
        
        set /p deleteOriginal=Would you like to delete the original uncompressed backup? (Y/N): 
        if /i "%deleteOriginal%"=="Y" (
            rmdir /S /Q "%backupDest%"
            echo Original backup folder deleted.
        )
    ) else (
        echo Failed to create ZIP archive.
    )
)

:: Optional: Create a verification report
echo.
set /p verifyBackup=Would you like to verify the backup? (Y/N): 
if /i "%verifyBackup%"=="Y" (
    echo.
    echo Verifying backup files integrity...
    
    set "verifyLog=%backupDest%\verification_log.txt"
    echo Backup Verification Report > "%verifyLog%"
    echo Performed on %date% at %time% >> "%verifyLog%"
    echo. >> "%verifyLog%"
    
    set verifyErrors=0
    
    :: Simple verification by checking folder sizes
    for /d %%d in ("%backupDest%\*") do (
        set "folderName=%%~nxd"
        echo Verifying %%~nxd folder... 
        
        :: Get source and destination sizes
        set sourceSize=0
        set destSize=0
        
        if "!folderName!"=="Documents" (
            for /f "tokens=3" %%s in ('dir "%USERPROFILE%\Documents" /-c 2^>nul ^| find "bytes"') do set sourceSize=%%s
        ) else if "!folderName!"=="Pictures" (
            for /f "tokens=3" %%s in ('dir "%USERPROFILE%\Pictures" /-c 2^>nul ^| find "bytes"') do set sourceSize=%%s
        ) else if "!folderName!"=="Videos" (
            for /f "tokens=3" %%s in ('dir "%USERPROFILE%\Videos" /-c 2^>nul ^| find "bytes"') do set sourceSize=%%s
        ) else if "!folderName!"=="Music" (
            for /f "tokens=3" %%s in ('dir "%USERPROFILE%\Music" /-c 2^>nul ^| find "bytes"') do set sourceSize=%%s
        ) else if "!folderName!"=="Desktop" (
            for /f "tokens=3" %%s in ('dir "%USERPROFILE%\Desktop" /-c 2^>nul ^| find "bytes"') do set sourceSize=%%s
        ) else if "!folderName!"=="Downloads" (
            for /f "tokens=3" %%s in ('dir "%USERPROFILE%\Downloads" /-c 2^>nul ^| find "bytes"') do set sourceSize=%%s
        )
        
        for /f "tokens=3" %%d in ('dir "%%d" /-c 2^>nul ^| find "bytes"') do set destSize=%%d
        
        echo   Source size: !sourceSize! bytes >> "%verifyLog%"
        echo   Backup size: !destSize! bytes >> "%verifyLog%"
        
        if !sourceSize! NEQ 0 (
            if !destSize! LSS !sourceSize! (
                echo   [WARNING] Backup size is smaller than source >> "%verifyLog%"
                set /a verifyErrors+=1
            ) else (
                echo   [OK] Size verification passed >> "%verifyLog%"
            )
        ) else (
            echo   [INFO] Source folder not found or empty >> "%verifyLog%"
        )
        echo. >> "%verifyLog%"
    )
    
    echo Verification complete with !verifyErrors! potential issues.
    echo Check %verifyLog% for details.
)

:: Notify user that backup is complete
echo.
echo ================================================
echo Backup process completed successfully!
echo.
echo Summary:
echo  - Backup location: %backupDest%
echo  - Log file: %logFile%
if exist "%backupDest%.zip" echo  - ZIP archive: %backupDest%.zip
if exist "%verifyLog%" echo  - Verification report: %verifyLog%
echo ================================================
echo.

pause
endlocal
exit /b 0
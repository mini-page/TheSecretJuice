@echo off
setlocal enabledelayedexpansion

:: Automatic File Organizer
:: Organizes files in a folder by type into appropriate subfolders
:: Author: WinBatched

cls
color 2F
echo ================================================
echo             AUTOMATIC FILE ORGANIZER
echo ================================================
echo.

:: Get the target directory
set /p "targetDir=Enter directory path to organize (or press Enter for current directory): "

:: If no input, use current directory
if "!targetDir!"=="" set "targetDir=%CD%"

:: Check if directory exists
if not exist "!targetDir!\" (
    echo Error: Directory does not exist.
    echo Please check the path and try again.
    pause
    exit /b 1
)

echo.
echo Organizing files in: !targetDir!
echo.

:: Create organizing folders if they don't exist
set "folders=Documents Images Videos Audio Archives Applications Spreadsheets Presentations PDFs Other"
for %%f in (%folders%) do (
    if not exist "!targetDir!\%%f\" (
        mkdir "!targetDir!\%%f"
        echo Created folder: %%f
    )
)

echo.
echo Moving files to appropriate folders...
echo.

:: Counter for moved files
set movedFiles=0

:: Move Documents
for %%x in (doc docx txt rtf odt wpd) do (
    for %%f in ("!targetDir!\*.%%x") do (
        if exist "%%f" (
            move "%%f" "!targetDir!\Documents\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Documents
        )
    )
)

:: Move Images
for %%x in (jpg jpeg png gif bmp tiff svg webp raw) do (
    for %%f in ("!targetDir!\*.%%x") do (
        if exist "%%f" (
            move "%%f" "!targetDir!\Images\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Images
        )
    )
)

:: Move Videos
for %%x in (mp4 avi mov wmv flv mkv webm m4v mpg 3gp) do (
    for %%f in ("!targetDir!\*.%%x") do (
        if exist "%%f" (
            move "%%f" "!targetDir!\Videos\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Videos
        )
    )
)

:: Move Audio
for %%x in (mp3 wav ogg flac aac wma m4a aiff) do (
    for %%f in ("!targetDir!\*.%%x") do (
        if exist "%%f" (
            move "%%f" "!targetDir!\Audio\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Audio
        )
    )
)

:: Move Archives
for %%x in (zip rar 7z tar gz bz2 iso) do (
    for %%f in ("!targetDir!\*.%%x") do (
        if exist "%%f" (
            move "%%f" "!targetDir!\Archives\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Archives
        )
    )
)

:: Move Applications
for %%x in (exe msi bat cmd ps1 vbs) do (
    for %%f in ("!targetDir!\*.%%x") do (
        if exist "%%f" (
            move "%%f" "!targetDir!\Applications\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Applications
        )
    )
)

:: Move Spreadsheets
for %%x in (xls xlsx csv ods) do (
    for %%f in ("!targetDir!\*.%%x") do (
        if exist "%%f" (
            move "%%f" "!targetDir!\Spreadsheets\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Spreadsheets
        )
    )
)

:: Move Presentations
for %%x in (ppt pptx odp) do (
    for %%f in ("!targetDir!\*.%%x") do (
        if exist "%%f" (
            move "%%f" "!targetDir!\Presentations\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Presentations
        )
    )
)

:: Move PDFs
for %%f in ("!targetDir!\*.pdf") do (
    if exist "%%f" (
        move "%%f" "!targetDir!\PDFs\" >nul
        set /a movedFiles+=1
        echo Moved: %%~nxf to PDFs
    )
)

:: Move remaining files (excluding directories and this script)
for %%f in ("!targetDir!\*.*") do (
    if exist "%%f" (
        if /i not "%%~nxf"=="%~nx0" (
            move "%%f" "!targetDir!\Other\" >nul
            set /a movedFiles+=1
            echo Moved: %%~nxf to Other
        )
    )
)

:: Remove empty directories
echo.
echo Checking for empty directories...
for %%d in (%folders%) do (
    dir /a /b "!targetDir!\%%d\*" >nul 2>&1
    if errorlevel 1 (
        rmdir "!targetDir!\%%d\"
        echo Removed empty folder: %%d
    )
)

echo.
echo ================================================
echo Organization complete!
echo Moved %movedFiles% files.
echo ================================================

echo.
echo Would you like to view the organized folders?
set /p "viewFolders=Enter Y to open the folder, N to exit: "
if /i "!viewFolders!"=="Y" start explorer "!targetDir!"

echo.
pause
endlocal
exit /b 0
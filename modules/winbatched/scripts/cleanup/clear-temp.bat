@echo off
echo Cleaning temporary files in %TEMP%...
del /q /f /s "%TEMP%\*"
echo Temp folder cleaned.
pause

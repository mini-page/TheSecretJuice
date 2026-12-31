@echo off
echo === System Information ===
systeminfo | findstr /C:"OS Name" /C:"OS Version" /C:"System Type" /C:"Total Physical Memory"
echo.
echo === Processor Info ===
wmic cpu get name
echo.
echo === Disk Space ===
wmic logicaldisk get name,size,freespace
pause

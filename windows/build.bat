@echo off
rem Builds ChartOfNuclides.exe from source. Needs Go 1.21 or newer: https://go.dev/dl/
cd /d "%~dp0src"
set GOOS=windows
set GOARCH=amd64
go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o ..\ChartOfNuclides.exe .
if errorlevel 1 (echo Build failed & pause & exit /b 1)
echo Built ChartOfNuclides.exe
pause

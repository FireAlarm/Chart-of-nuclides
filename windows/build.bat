@echo off
rem Builds ChartOfNuclides.exe from source. Needs Go 1.21 or newer: https://go.dev/dl/
cd /d "%~dp0src"
go build -trimpath -ldflags="-s -w -H windowsgui" -o ..\ChartOfNuclides.exe .
if errorlevel 1 (echo Build failed & pause & exit /b 1)
echo Built ChartOfNuclides.exe
pause

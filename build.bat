@echo off
setlocal enabledelayedexpansion

set "BUILD_DIR=build"
if not exist "%BUILD_DIR%" mkdir "%BUILD_DIR%"

set "MAIN_GO=main.go"
if not exist "%MAIN_GO%" (
    echo Error: %MAIN_GO% not found.
    exit /b 1
)

echo Building %MAIN_GO%...

where go >nul 2>&1
if %errorlevel% neq 0 (
    echo Go compiler not found. Install Go and ensure "go" is on PATH.
    exit /b 1
)

go build -o "%BUILD_DIR%\WebServer.exe" "%MAIN_GO%"
if errorlevel 1 exit /b 1

echo Build complete: %BUILD_DIR%\WebServer.exe
exit /b 0

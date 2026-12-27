@echo off
setlocal EnableExtensions
chcp 65001 >nul 2>&1
cd /d "%~dp0"
title Elish HyperOS 4 (D09) Open-Source Flasher v1.1.0

if not exist "%~dp0elish_flasher.ps1" (
  echo [ERROR] Missing elish_flasher.ps1 next to elish_flasher.bat.
  pause
  exit /b 1
)

powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0elish_flasher.ps1" %*
set "RC=%ERRORLEVEL%"

if "%~1"=="" (
  echo.
  pause
)
exit /b %RC%

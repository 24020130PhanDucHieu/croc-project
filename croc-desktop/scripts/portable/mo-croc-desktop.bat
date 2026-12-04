@echo off
chcp 65001 >nul
title croc-desktop
rem Kiem tra WebView2 (can de hien giao dien). Windows 11 co san.
reg query "HKLM\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" >nul 2>&1
if errorlevel 1 reg query "HKCU\Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" >nul 2>&1
if errorlevel 1 (
  echo Chua thay Microsoft Edge WebView2 Runtime.
  echo Tai ban Evergreen Bootstrapper tai: https://go.microsoft.com/fwlink/p/?LinkId=2124703
  echo roi cai dat, sau do chay lai file nay.
  pause
  exit /b 1
)
start "" "%~dp0croc-desktop.exe"

@echo off
chcp 65001 >nul
title Nhan file bang croc
if not exist "D:\croc-test\received" mkdir "D:\croc-test\received"
cd /d "D:\croc-test\received"
echo ==============================
echo   NHAN FILE BANG CROC v11.5.4
echo   File se luu vao: %cd%
echo ==============================
echo.
set /p CODE=Nhap ma (vi du stem-mash-trout):
if "%CODE%"=="" (
  echo Ban chua nhap ma.
  pause
  exit /b 1
)
echo.
set CROC_SECRET=%CODE%
"%~dp0tools\croc11.exe" --yes --overwrite
echo.
echo ===== XONG. Bam phim bat ky de dong =====
pause >nul


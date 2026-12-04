# Dong goi croc-desktop thanh mot thu muc (va file zip) chay duoc tren may Windows khac.
# Chay tu thu muc croc-desktop:  powershell -ExecutionPolicy Bypass -File scripts\make-portable.ps1
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$out = Join-Path $root "dist\croc-desktop-portable"
$exe = Join-Path $root "croc-desktop.exe"
if (-not (Test-Path $exe)) { throw "Chua co croc-desktop.exe - hay build truoc (go build -o croc-desktop.exe .)" }
if (Test-Path $out) { Remove-Item $out -Recurse -Force }
New-Item -ItemType Directory -Path $out | Out-Null
Copy-Item $exe $out
Copy-Item (Join-Path $PSScriptRoot "portable\HUONG-DAN.txt") $out
Copy-Item (Join-Path $PSScriptRoot "portable\mo-croc-desktop.bat") $out
$zip = Join-Path $root "dist\croc-desktop-portable.zip"
if (Test-Path $zip) { Remove-Item $zip -Force }
Compress-Archive -Path (Join-Path $out "*") -DestinationPath $zip
$size = [math]::Round((Get-Item $zip).Length / 1MB, 1)
Write-Host "Xong: $out"
Write-Host "Zip : $zip ($size MB)"

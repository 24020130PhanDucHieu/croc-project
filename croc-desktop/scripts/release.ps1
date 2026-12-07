<#
.SYNOPSIS
  One-command Windows release build of croc-desktop.

.EXAMPLE
  powershell -File scripts\release.ps1 -Version 0.4.0

.DESCRIPTION
  Builds the frontend, builds the production exe with the version embedded
  (the same flags as build/windows/Taskfile.yml), starts it for a few seconds
  to prove it launches, and checks that the version is in the binary.
  It does NOT commit or push: do that yourself once you have looked at the result.
#>
param(
  [Parameter(Mandatory = $true)][string]$Version,
  # where the exe is written; the repository's release folder by default
  [string]$OutDir = "",
  # build even when the working tree has uncommitted changes
  [switch]$AllowDirty,
  [int]$SmokeSeconds = 6
)
$ErrorActionPreference = "Stop"
if ($Version -notmatch '^\d+\.\d+\.\d+([-+][0-9A-Za-z.-]+)?$') {
  throw "Version '$Version' is not like 1.2.3"
}
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$root = Resolve-Path (Join-Path $here "..")
if (-not $OutDir) { $OutDir = Join-Path $root "..\release" }
Set-Location $root

if (-not $AllowDirty) {
  $dirty = git status --porcelain -- . ":(exclude)graphify-out" ":(exclude)../release"
  if ($dirty) { throw "Working tree has uncommitted changes (use -AllowDirty to build anyway):`n$dirty" }
}

Write-Host "==> frontend build"
npm --prefix frontend run build
if ($LASTEXITCODE -ne 0) { throw "frontend build failed" }

New-Item -ItemType Directory -Force $OutDir | Out-Null
$out = Join-Path (Resolve-Path $OutDir) "croc-desktop.exe"
$tmp = Join-Path (Split-Path $out) "croc-desktop-new.exe"
Write-Host "==> go build $Version"
$env:CGO_ENABLED = "0"
# optional private defaults (never committed): $env:CROC_BUILTIN_RELAY / $env:CROC_BUILTIN_RELAY_PASS
$extra = ""
if ($env:CROC_BUILTIN_RELAY) { $extra += " -X main.BuiltinRelay=$($env:CROC_BUILTIN_RELAY)" }
if ($env:CROC_BUILTIN_RELAY_PASS) { $extra += " -X main.BuiltinRelayPass=$($env:CROC_BUILTIN_RELAY_PASS)" }
go build -tags production -trimpath -buildvcs=false `
  -ldflags "-w -s -H windowsgui -X main.AppVersion=$Version$extra" -o $tmp .
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

# the version must be inside the binary
$bytes = [IO.File]::ReadAllBytes($tmp)
$text = [Text.Encoding]::GetEncoding(28591).GetString($bytes)
if (-not $text.Contains($Version)) { Remove-Item $tmp; throw "version $Version not found in the built exe" }

Write-Host "==> smoke test ($SmokeSeconds s)"
$p = Start-Process -FilePath $tmp -PassThru
Start-Sleep -Seconds $SmokeSeconds
if ($p.HasExited) { $code = $p.ExitCode; Remove-Item $tmp; throw "the exe exited early (code $code)" }
Stop-Process -Id $p.Id -Force
Start-Sleep -Milliseconds 500

Move-Item -Force $tmp $out
$f = Get-Item $out
$hash = (Get-FileHash $out -Algorithm SHA256).Hash
Write-Host ("OK {0}  {1:N1} MB  version {2}  sha256 {3}" -f $f.FullName, ($f.Length / 1MB), $Version, $hash)

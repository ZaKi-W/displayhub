$ErrorActionPreference = "Stop"
Set-Location (Split-Path -Parent $PSScriptRoot)
go build -trimpath -ldflags "-H=windowsgui -s -w" -o bin\displayhub.exe .
Write-Host "built bin\displayhub.exe"

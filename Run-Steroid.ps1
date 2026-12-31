# Run-Steroid.ps1
# Manual one-command runner for TheSecretJuice plugin suite.
# Works with or without $PROFILE configured:
#   . "$HOME\Documents\PowerShell\Scripts\TheSecretJuice\Run-Steroid.ps1"
#   . "$HOME\Documents\PowerShell\Scripts\TheSecretJuice\Run-Steroid.ps1" nav git sys

param(
    [Parameter(Position = 0, ValueFromRemainingArguments = $true)]
    [string[]]$Modules
)

$loader = Join-Path $PSScriptRoot 'Load-Juice.ps1'
if (-not (Test-Path -LiteralPath $loader)) {
    Write-Error "Load-Juice.ps1 not found at $loader"
    return
}

. $loader -Silent
Invoke-SteroidRunner @Modules

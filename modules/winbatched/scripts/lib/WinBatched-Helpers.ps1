# WinBatched-Helpers.ps1
# Standalone shared helper functions for WinBatched PowerShell scripts

function Write-Color {
    param(
        [Parameter(Mandatory)][string]$Message,
        [ValidateSet('Gray', 'DarkGray', 'Red', 'Green', 'Yellow', 'Cyan', 'Blue', 'Magenta', 'White')]
        [string]$Color = 'White',
        [switch]$NoNewLine
    )
    if ($NoNewLine) {
        Write-Host -ForegroundColor $Color -NoNewline $Message
    } else {
        Write-Host -ForegroundColor $Color $Message
    }
}

function Confirm-Action {
    param([string]$Message = "Proceed?", [switch]$AutoYes)
    if ($AutoYes) { return $true }
    $ans = Read-Host "$Message (Y/N)"
    return ($ans -match '^(?i)y(es)?$')
}

function Wait-Input {
    Read-Host "Press Enter to continue..." | Out-Null
}

function Write-JuiceBanner {
    param([string]$Title, [int]$Width = 44)
    $inner = $Width - 2
    $line  = '=' * $inner
    $text  = if ($Title.Length -gt ($inner - 2)) { $Title.Substring(0, $inner - 2) } else { $Title }
    $pad   = $text.PadRight($inner - 2)
    Write-Host "`n+$line+" -ForegroundColor Cyan
    Write-Host "| $pad |" -ForegroundColor Cyan
    Write-Host "+$line+`n" -ForegroundColor Cyan
}

# TheSecretJuice v4 — Thin Cached PowerShell Hook
# Zero bloat: delegates to native Go binaries in ~/.juice/bin (or repo/bin).
# Add to your $PROFILE:
#   . "C:\Users\umang\Documents\GitHub\TheSecretJuice\shell\juice.ps1"

$__t0 = [System.Diagnostics.Stopwatch]::StartNew()
$__juiceHome  = if ($env:JUICE_HOME) { $env:JUICE_HOME } else { Join-Path $HOME '.juice' }
$__juiceCache = Join-Path $__juiceHome 'shell\juice.ps1'
$__juiceBin   = Join-Path $__juiceHome 'bin'
$__repoBin    = Join-Path (Split-Path $PSScriptRoot -Parent) 'bin'

if ((Test-Path -LiteralPath $__juiceBin) -and ($env:Path -notlike "*$__juiceBin*")) {
    $env:Path = "$__juiceBin;$env:Path"
} elseif ((Test-Path -LiteralPath $__repoBin) -and ($env:Path -notlike "*$__repoBin*")) {
    $env:Path = "$__repoBin;$env:Path"
}

if (Test-Path -LiteralPath $__juiceCache) {
    . $__juiceCache
} elseif (Get-Command juice -CommandType Application -ErrorAction SilentlyContinue) {
    $__init = (juice shell init pwsh) | Out-String
    if ($__init) {
        New-Item -ItemType Directory -Path (Split-Path $__juiceCache -Parent) -Force | Out-Null
        Set-Content -LiteralPath $__juiceCache -Value $__init -Encoding UTF8
        . $__juiceCache
    }
}

$__t0.Stop()
$global:JuiceBootMs = [math]::Round($__t0.Elapsed.TotalMilliseconds, 2)

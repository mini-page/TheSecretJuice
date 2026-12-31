# pdfy-enhance.ps1
# Optional wrapper for mini-page/PDFy (https://github.com/mini-page/PDFy.git)

$script:JuiceRoot  = Split-Path $PSScriptRoot -Parent
$script:VendorPdfy = Join-Path $script:JuiceRoot 'Vendor\PDFy\pdfy.ps1'
$script:PdfyRepo   = 'https://github.com/mini-page/PDFy.git'

function Install-PDFy {
    param([switch]$Force)
    $targetDir = Split-Path $script:VendorPdfy -Parent
    if ((Test-Path -LiteralPath $targetDir) -and -not $Force) {
        Write-Host "PDFy already installed at: $targetDir" -ForegroundColor Green
        return $true
    }
    if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
        Write-Host "Git is required to fetch PDFy." -ForegroundColor Red
        return $false
    }
    New-Item -ItemType Directory -Path (Split-Path $targetDir -Parent) -Force | Out-Null
    if (Test-Path -LiteralPath $targetDir) { Remove-Item -LiteralPath $targetDir -Recurse -Force }
    git clone --depth 1 $script:PdfyRepo $targetDir
    return ($LASTEXITCODE -eq 0)
}

function pdfy {
    param([Parameter(ValueFromRemainingArguments = $true)]$PassArgs)
    if (-not (Test-Path -LiteralPath $script:VendorPdfy)) {
        Write-Host "PDFy is optional and not installed yet." -ForegroundColor Yellow
        $ans = Read-Host "Clone mini-page/PDFy into Vendor\PDFy now? (Y/N)"
        if ($ans -match '^(?i)y(es)?$') {
            if (-not (Install-PDFy)) { return }
        } else {
            return
        }
    }
    if ($PassArgs) { & $script:VendorPdfy @PassArgs } else { & $script:VendorPdfy }
}

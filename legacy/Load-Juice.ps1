# Load-Juice.ps1
# Fast, portable plugin loader for TheSecretJuice
# Drop this folder anywhere and dot-source this file in your $PROFILE:
#   . "$HOME\Documents\PowerShell\Scripts\TheSecretJuice\Load-Juice.ps1"

param(
    [string[]]$Plugins = @('nav', 'git', 'fzf'),
    [switch]$All,
    [switch]$Silent = $true,
    [switch]$ShowBanner
)

$script:JuiceRoot   = $PSScriptRoot
$script:JuiceCore   = Join-Path $script:JuiceRoot 'Core'
$script:JuicePlugin = Join-Path $script:JuiceRoot 'Plugins'
if (-not $script:JuiceLoaded) {
    $script:JuiceLoaded = [System.Collections.Generic.List[string]]::new()
}

# 1. Load shared lightweight helpers + registry + master help
$helpers = Join-Path $script:JuiceCore 'Juice-Helpers.ps1'
if ([System.IO.File]::Exists($helpers)) { . $helpers }

$helpSummary = Join-Path $script:JuiceCore 'Help-Summary.ps1'
if ([System.IO.File]::Exists($helpSummary)) { . $helpSummary }

$juiceBar = Join-Path $script:JuiceCore 'Juice-Bar.ps1'
if ([System.IO.File]::Exists($juiceBar)) { . $juiceBar }

# Internal helper: dot-source a module file and promote its functions/aliases to global scope
function Import-JuiceModuleFile {
    param(
        [Parameter(Mandatory)][string]$Name,
        [Parameter(Mandatory)][string]$FilePath
    )
    if (-not [System.IO.File]::Exists($FilePath)) { return $false }

    $beforeFuncs   = @(Get-ChildItem Function:\ | Select-Object -ExpandProperty Name)
    $beforeAliases = @(Get-ChildItem Alias:\    | Select-Object -ExpandProperty Name)

    . $FilePath

    Get-ChildItem Function:\ | Where-Object { $beforeFuncs -notcontains $_.Name } | ForEach-Object {
        Set-Item -Path "Function:\global:$($_.Name)" -Value $_.ScriptBlock -Force
    }
    Get-ChildItem Alias:\ | Where-Object { $beforeAliases -notcontains $_.Name } | ForEach-Object {
        Set-Alias -Name $_.Name -Value $_.Definition -Scope Global -Force -ErrorAction SilentlyContinue
    }

    if (-not $script:JuiceLoaded.Contains($Name)) {
        $script:JuiceLoaded.Add($Name)
    }
    return $true
}

# Internal helper: register lazy-load stub for a module entry
function Register-JuiceLazyEntry {
    param([Parameter(Mandatory)]$Entry)

    $fullPath = Join-Path $script:JuiceRoot $Entry.RelPath
    if (-not [System.IO.File]::Exists($fullPath)) { return }

    foreach ($cmd in $Entry.Commands) {
        $sb = [scriptblock]::Create(@"
param([Parameter(ValueFromRemainingArguments=`$true)]`$Args)
Import-JuiceModuleFile -Name '$($Entry.Name)' -FilePath '$fullPath' | Out-Null
& '$cmd' @Args
"@)
        Set-Item -Path "Function:\global:$cmd" -Value $sb -Force
    }

    foreach ($aliasName in $Entry.Aliases.Keys) {
        $targetCmd = $Entry.Aliases[$aliasName]
        Set-Alias -Name $aliasName -Value $targetCmd -Scope Global -Force -ErrorAction SilentlyContinue
    }
}

# 2. Load eager plugins (or all if -All is passed)
$registry = Get-JuiceRegistry
$eagerList = if ($All) { $registry | Select-Object -ExpandProperty Name } else { $Plugins }

foreach ($entry in $registry) {
    if ($eagerList -contains $entry.Name) {
        $fullPath = Join-Path $script:JuiceRoot $entry.RelPath
        if (Import-JuiceModuleFile -Name $entry.Name -FilePath $fullPath) {
            foreach ($aliasName in $entry.Aliases.Keys) {
                Set-Alias -Name $aliasName -Value $entry.Aliases[$aliasName] -Scope Global -Force -ErrorAction SilentlyContinue
            }
        } elseif (-not $Silent) {
            Write-Warning "TheSecretJuice module not found: $($entry.Name) ($fullPath)"
        }
    } else {
        Register-JuiceLazyEntry -Entry $entry
    }
}

# 3. Steroid runner: `run steroid` (full) or `run steroid <module...>` (selective)
function global:Invoke-SteroidRunner {
    param([Parameter(ValueFromRemainingArguments=$true)][string[]]$Modules)

    $reg = Get-JuiceRegistry

    if ($Modules -and ($Modules[0] -in @('list', 'ls', 'status'))) {
        juice plugins
        return
    }

    if (-not $Modules -or $Modules.Count -eq 0 -or ($Modules -contains 'all') -or ($Modules -contains 'full')) {
        $targets = $reg
        $modeLabel = 'Full Steroid Suite'
    } else {
        $wanted = $Modules | ForEach-Object { $_.ToLower() }
        $targets = @($reg | Where-Object {
            ($wanted -contains $_.Name.ToLower()) -or ($wanted -contains $_.Category.ToLower())
        })
        if ($targets.Count -eq 0) {
            Write-Host "No matching steroid module(s) for: $($Modules -join ', ')" -ForegroundColor Red
            Write-Host "Available: $($reg.Name -join ', ')" -ForegroundColor Yellow
            return
        }
        $modeLabel = "Selected Modules ($($targets.Name -join ', '))"
    }

    Write-JuiceBanner -Title "Steroid Loader :: $modeLabel"
    $total = $targets.Count
    $i = 0
    $loadedNow = [System.Collections.Generic.List[string]]::new()

    foreach ($entry in $targets) {
        $i++
        Show-JuiceProgress -Current $i -Total $total -Activity 'Loading Steroids' -Status $entry.Name
        $fullPath = Join-Path $script:JuiceRoot $entry.RelPath
        if (Import-JuiceModuleFile -Name $entry.Name -FilePath $fullPath) {
            foreach ($aliasName in $entry.Aliases.Keys) {
                Set-Alias -Name $aliasName -Value $entry.Aliases[$aliasName] -Scope Global -Force -ErrorAction SilentlyContinue
            }
            $loadedNow.Add($entry.Name)
        }
    }

    Write-Host "`n  ✓ Loaded $($loadedNow.Count)/$total steroid module(s). Run 'juice-help' to explore.`n" -ForegroundColor Green
}

function global:run {
    param(
        [Parameter(Position = 0)][string]$Target = 'steroid',
        [Parameter(Position = 1, ValueFromRemainingArguments = $true)][string[]]$Modules
    )
    switch ($Target.ToLower()) {
        'steroid'  { Invoke-SteroidRunner @Modules }
        'steroids' { Invoke-SteroidRunner @Modules }
        'juice'    { Invoke-SteroidRunner @Modules }
        default    {
            # Allow shorthand: `run nav`, `run sys`, etc.
            $allTargets = @($Target) + @($Modules)
            Invoke-SteroidRunner @allTargets
        }
    }
}

Set-Alias -Name 'run-steroid' -Value Invoke-SteroidRunner -Scope Global -Force -ErrorAction SilentlyContinue

# 4. Curated hub command
function global:juice {
    param(
        [Parameter(Position = 0)][string]$Action = 'help',
        [Parameter(Position = 1, ValueFromRemainingArguments = $true)][string[]]$Rest
    )
    switch ($Action.ToLower()) {
        'bar'     { Show-JuiceBar }
        'shop'    { Show-JuiceBar }
        'add'     { Install-JuiceMuscle @Rest }
        'upgrade' { Update-JuiceBar }
        'flex'    { Show-JuiceFlex }
        'plugins' {
            Write-Host "`nTheSecretJuice Modules (in $script:JuiceRoot):" -ForegroundColor Cyan
            foreach ($entry in (Get-JuiceRegistry)) {
                $state = if ($script:JuiceLoaded.Contains($entry.Name)) { 'live' } else { 'lazy' }
                $col   = if ($state -eq 'live') { 'Green' } else { 'DarkGray' }
                Write-Host ("  {0,-12} [{1,-4}] ({2,-6}) {3}" -f $entry.Name, $state, $entry.Category, $entry.Desc) -ForegroundColor $col
            }
            Write-Host ""
        }
        'scripts' {
            Write-Host "`nCurated Script Categories:" -ForegroundColor Cyan
            foreach ($cat in 'Core','Plugins','Terminal') {
                $dir = Join-Path $script:JuiceRoot $cat
                if (Test-Path -LiteralPath $dir) {
                    $files = (Get-ChildItem -LiteralPath $dir -File -ErrorAction SilentlyContinue | Select-Object -ExpandProperty BaseName) -join ', '
                    Write-Host ("  {0,-10} : {1}" -f $cat, $files) -ForegroundColor Gray
                }
            }
            Write-Host ""
        }
        'tui' {
            juice-help -Interactive
        }
        default {
            juice-help
        }
    }
}

if ($ShowBanner -and -not $Silent) {
    Write-Host "TheSecretJuice loaded ($($script:JuiceLoaded -join ', '))" -ForegroundColor Green
}

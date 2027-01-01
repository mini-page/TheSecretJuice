# ============================================================================
# nav-enhance.ps1 — Navigation, eza Listings, zoxide Jumps & Bookmarks
# Part of TheSecretJuice v5 (silent load, PS 5.1 & 7+ compatible)
# ============================================================================

# ---------- Zoxide Cached Init ----------
$__zoxExe = Get-JuiceToolPath 'zoxide'
if ($__zoxExe) {
    Invoke-JuiceCachedInit -Name 'zoxide-init' -Generator {
        & $__zoxExe init powershell
    }
}
Remove-Variable __zoxExe -ErrorAction SilentlyContinue

# ---------- Internal eza Runner with Graceful Fallback ----------
function Invoke-JuiceEza {
    param(
        [string[]]$EzaFlags,
        [Parameter(ValueFromRemainingArguments = $true)][object[]]$UserArgs
    )
    $ezaExe = Get-JuiceToolPath 'eza'
    if ($ezaExe) {
        $allArgs = @()
        if ($EzaFlags) { $allArgs += $EzaFlags }
        if ($UserArgs) { $allArgs += $UserArgs }
        & $ezaExe @allArgs
    } else {
        Write-Host "Tip: Install eza for icons & trees -> juice-add eza" -ForegroundColor DarkGray
        if ($UserArgs) { Get-ChildItem @UserArgs } else { Get-ChildItem }
    }
}

# ---------- Optional Smart `ls` Wrapper (keeps PS Get-ChildItem flags intact) ----------
if ($global:JuiceConfig -and $global:JuiceConfig.overrideLs -eq $true -and (Get-JuiceToolPath 'eza')) {
    if (Test-Path 'Alias:\ls') {
        Remove-Item 'Alias:\ls' -Force -ErrorAction SilentlyContinue
    }
    function global:ls {
        $psFlags = @(
            '-Recurse', '-Filter', '-Include', '-Exclude', '-File', '-Directory',
            '-Force', '-Name', '-LiteralPath', '-Depth', '-Attributes', '-Hidden',
            '-System', '-ReadOnly', '-ErrorAction', '-ea', '-WarningAction', '-wa',
            '-PipelineVariable', '-pv', '-OutVariable', '-ov', '-FollowSymlink'
        )
        $useGci = $false
        foreach ($a in $args) {
            if ($a -is [string] -and $a.StartsWith('-')) {
                foreach ($pf in $psFlags) {
                    if ($a -ieq $pf -or $a -like "${pf}:*") { $useGci = $true; break }
                }
            }
            if ($useGci) { break }
        }
        if ($useGci) {
            Microsoft.PowerShell.Management\Get-ChildItem @args
        } else {
            $ezaExe = Get-JuiceToolPath 'eza'
            & $ezaExe --icons --group-directories-first --color=auto @args
        }
    }
}

# ---------- Eza Enhanced Listings ----------
function lb  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto') @args }
function ll  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lh') @args }
function la  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha') @args }
function lt  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '--tree', '--level=2') @args }
function ltt { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '--tree', '--level=4') @args }
function ld  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha', '--git', '--tree', '--level=3', '--sort=ext', '--time-style=long-iso') @args }
function lz  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha', '--sort=size', '--reverse') @args }
function lm  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha', '--sort=modified', '--reverse') @args }
function lc  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha', '--sort=created', '--reverse') @args }
function ldo { Invoke-JuiceEza @('--icons', '--color=auto', '-lhD') @args }
function lg  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha', '--git', '--git-ignore') @args }
function lp  { Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha', '--octal-permissions') @args }

function lf {
    $ezaExe = Get-JuiceToolPath 'eza'
    if ($ezaExe) {
        & $ezaExe --icons --color=auto -lha --only-files @args
    } else {
        Get-ChildItem -File @args
    }
}

function lmedia {
    $ezaExe = Get-JuiceToolPath 'eza'
    if ($ezaExe) {
        & $ezaExe --icons --group-directories-first --color=always -lha @args |
            Select-String -Pattern '\.(jpg|jpeg|png|gif|webp|bmp|svg|mp4|mkv|avi|mov|webm|mp3|wav|flac|ogg)$'
    } else {
        Get-ChildItem -File @args | Where-Object { $_.Extension -match '^\.(jpg|jpeg|png|gif|webp|bmp|svg|mp4|mkv|avi|mov|webm|mp3|wav|flac|ogg)$' }
    }
}

function lcode {
    $ezaExe = Get-JuiceToolPath 'eza'
    if ($ezaExe) {
        & $ezaExe --icons --group-directories-first --color=always -lha @args |
            Select-String -Pattern '\.(ps1|psm1|py|js|ts|jsx|tsx|java|kt|c|cpp|cs|go|rs|rb|php|html|css|json|xml|toml|yml|yaml|md|sh|sql)$'
    } else {
        Get-ChildItem -File @args | Where-Object { $_.Extension -match '^\.(ps1|psm1|py|js|ts|jsx|tsx|java|kt|c|cpp|cs|go|rs|rb|php|html|css|json|xml|toml|yml|yaml|md|sh|sql)$' }
    }
}

function ldoc {
    $ezaExe = Get-JuiceToolPath 'eza'
    if ($ezaExe) {
        & $ezaExe --icons --group-directories-first --color=always -lha @args |
            Select-String -Pattern '\.(pdf|doc|docx|txt|md|xlsx|xls|csv|ppt|pptx|odt)$'
    } else {
        Get-ChildItem -File @args | Where-Object { $_.Extension -match '^\.(pdf|doc|docx|txt|md|xlsx|xls|csv|ppt|pptx|odt)$' }
    }
}

function lr {
    Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha', '--sort=modified', '--reverse') @args |
        Select-Object -First 20
}

function lbig {
    Invoke-JuiceEza @('--icons', '--group-directories-first', '--color=auto', '-lha', '--sort=size', '--reverse') @args |
        Select-Object -First 20
}

# ---------- Quick Parent Navigation ----------
function ..   { Set-Location -LiteralPath '..'; lb }
function ...  { Set-Location -LiteralPath '..\..'; lb }
function .... { Set-Location -LiteralPath '..\..\..'; lb }

function cdg {
    param([Parameter(Mandatory)][string]$Path)
    Set-Location -LiteralPath $Path
    if (Get-JuiceToolPath 'git') { & (Get-JuiceToolPath 'git') status -sb }
}

# ---------- Zoxide Enhanced Navigation ----------
function zz {
    $zox = Get-JuiceToolPath 'zoxide'
    if (-not $zox) { Write-Host "zoxide not installed -> juice-add zoxide" -ForegroundColor Yellow; return }
    $target = & $zox query @args
    if ($target) { Set-Location -LiteralPath $target; lb }
}

function zi {
    $zox = Get-JuiceToolPath 'zoxide'
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $zox -or -not $fzf) {
        Write-Host "Requires zoxide + fzf -> juice-add zoxide fzf" -ForegroundColor Yellow
        return
    }
    $preview = if (Get-JuiceToolPath 'eza') { 'eza --icons --color=always -lh {}' } else { 'dir {}' }
    $selection = & $zox query --list | & $fzf --height 45% --reverse --border --preview $preview --prompt 'jump> '
    if ($selection) { Set-Location -LiteralPath $selection; lb }
}

function zc {
    $zox = Get-JuiceToolPath 'zoxide'
    $code = Get-JuiceToolPath 'code'
    if (-not $zox) { Write-Host "zoxide not installed -> juice-add zoxide" -ForegroundColor Yellow; return }
    if (-not $code) { Write-Host "VS Code ('code') not found in PATH." -ForegroundColor Yellow; return }
    $target = & $zox query @args
    if ($target) { Set-Location -LiteralPath $target; & $code . }
}

function ze {
    $zox = Get-JuiceToolPath 'zoxide'
    if (-not $zox) { Write-Host "zoxide not installed -> juice-add zoxide" -ForegroundColor Yellow; return }
    $target = & $zox query @args
    if ($target) { Start-Process -FilePath 'explorer.exe' -ArgumentList $target }
}

function zn {
    $zox = Get-JuiceToolPath 'zoxide'
    if (-not $zox) { Write-Host "zoxide not installed -> juice-add zoxide" -ForegroundColor Yellow; return }
    $dirs = @(& $zox query --list | Select-Object -First 10)
    if ($dirs.Count -eq 0) { Write-Host "No zoxide entries yet." -ForegroundColor Yellow; return }
    for ($i = 0; $i -lt $dirs.Count; $i++) {
        Write-Host ("  {0,2}. " -f ($i + 1)) -ForegroundColor Cyan -NoNewline
        Write-Host $dirs[$i] -ForegroundColor White
    }
    $choice = Read-Host "`nJump to (1-$($dirs.Count))"
    $num = 0
    if ([int]::TryParse($choice, [ref]$num) -and $num -ge 1 -and $num -le $dirs.Count) {
        Set-Location -LiteralPath $dirs[$num - 1]
        lb
    }
}

function z- { Set-Location -; lb }

function za {
    $zox = Get-JuiceToolPath 'zoxide'
    if (-not $zox) { Write-Host "zoxide not installed -> juice-add zoxide" -ForegroundColor Yellow; return }
    & $zox add (Get-Location).Path
}

function zx {
    $zox = Get-JuiceToolPath 'zoxide'
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $zox -or -not $fzf) {
        Write-Host "Requires zoxide + fzf -> juice-add zoxide fzf" -ForegroundColor Yellow
        return
    }
    $preview = if (Get-JuiceToolPath 'eza') { 'eza --icons --color=always -lh {}' } else { 'dir {}' }
    $selection = & $zox query --list | & $fzf --height 45% --reverse --border --preview $preview --prompt 'pick> '
    if (-not $selection) { return }
    Write-Host "`nActions for $selection :" -ForegroundColor Cyan
    Write-Host "  1. Navigate (cd)   2. Open in VS Code   3. Explorer   4. Tree   5. Git status" -ForegroundColor White
    $action = Read-Host "Choice (1-5, Enter=1)"
    switch ($action) {
        '2' { if (Get-JuiceToolPath 'code') { & (Get-JuiceToolPath 'code') $selection } else { Write-Host "code not found." -ForegroundColor Yellow } }
        '3' { Start-Process -FilePath 'explorer.exe' -ArgumentList $selection }
        '4' { Invoke-JuiceEza @('--icons', '--tree', '--level=3', '--color=auto') $selection }
        '5' { Set-Location -LiteralPath $selection; if (Get-JuiceToolPath 'git') { & (Get-JuiceToolPath 'git') status -sb } }
        default { Set-Location -LiteralPath $selection; lb }
    }
}

# ---------- Combined Power Commands ----------
function pj {
    param([string]$SearchPath = (Join-Path $HOME 'Documents'))
    $fzf = Get-JuiceToolPath 'fzf'
    $fd = Get-JuiceToolPath 'fd'
    $repos = @()
    if ($fd) {
        $repos = @(& $fd --hidden --no-ignore --type d --max-depth 4 '^\.git$' $SearchPath 2>$null | ForEach-Object { Split-Path -Parent $_ } | Sort-Object -Unique)
    } else {
        $repos = @(Get-ChildItem -Path $SearchPath -Directory -Recurse -Depth 3 -ErrorAction SilentlyContinue |
            Where-Object { Test-Path -LiteralPath (Join-Path $_.FullName '.git') } |
            Select-Object -ExpandProperty FullName)
    }
    if ($repos.Count -eq 0) { Write-Host "No git repos found under $SearchPath." -ForegroundColor Yellow; return }
    if ($fzf) {
        $preview = if (Get-JuiceToolPath 'eza') { 'eza --icons --color=always -lh {}' } else { 'dir {}' }
        $pick = $repos | & $fzf --height 45% --reverse --border --preview $preview --prompt 'project> '
        if ($pick) { Set-Location -LiteralPath $pick; lb }
    } else {
        for ($i = 0; $i -lt [math]::Min(15, $repos.Count); $i++) {
            Write-Host ("  {0,2}. {1}" -f ($i + 1), $repos[$i]) -ForegroundColor Cyan
        }
    }
}

function fn {
    param([Parameter(Mandatory)][string]$Pattern)
    $fzf = Get-JuiceToolPath 'fzf'
    $dirs = @(Get-ChildItem -Directory -Recurse -Filter "*$Pattern*" -Depth 3 -ErrorAction SilentlyContinue |
        Select-Object -ExpandProperty FullName)
    if ($dirs.Count -eq 0) { Write-Host "No directories matching '$Pattern'." -ForegroundColor Yellow; return }
    if ($fzf) {
        $preview = if (Get-JuiceToolPath 'eza') { 'eza --icons --color=always -lh {}' } else { 'dir {}' }
        $pick = $dirs | & $fzf --height 45% --reverse --border --preview $preview --prompt 'dir> '
        if ($pick) { Set-Location -LiteralPath $pick; lb }
    } else {
        $dirs | ForEach-Object { Write-Host $_ -ForegroundColor Cyan }
    }
}

function lgrep {
    param([Parameter(Mandatory)][string]$Pattern)
    $rg = Get-JuiceToolPath 'rg'
    if (-not $rg) { Write-Host "ripgrep not installed -> juice-add ripgrep" -ForegroundColor Yellow; return }
    $matches = @(& $rg --files-with-matches -- $Pattern)
    if ($matches.Count -eq 0) { Write-Host "No files matched '$Pattern'." -ForegroundColor DarkGray; return }
    $eza = Get-JuiceToolPath 'eza'
    if ($eza) {
        & $eza --icons --color=auto -lh @matches
    } else {
        $matches
    }
}

function lst {
    $path = (Get-Location).Path
    $files = @(Get-ChildItem -File -Recurse -ErrorAction SilentlyContinue)
    $dirs = @(Get-ChildItem -Directory -Recurse -ErrorAction SilentlyContinue)
    $sum = ($files | Measure-Object -Property Length -Sum).Sum
    if (-not $sum) { $sum = 0 }
    Write-Host "`nDirectory Stats:" -ForegroundColor Cyan
    Write-Host "  Path       : $path" -ForegroundColor White
    Write-Host "  Files      : $($files.Count)" -ForegroundColor Green
    Write-Host "  Directories: $($dirs.Count)" -ForegroundColor Green
    Write-Host "  Total Size : $([math]::Round($sum / 1MB, 2)) MB`n" -ForegroundColor Yellow
}

# ---------- PS 5.1 & 7+ Compatible Bookmarks (~/.nav_bookmarks.json) ----------
function Get-JuiceBookmarksPath {
    return (Join-Path $HOME '.nav_bookmarks.json')
}

function Read-JuiceBookmarks {
    $file = Get-JuiceBookmarksPath
    $map = @{}
    if ([System.IO.File]::Exists($file)) {
        try {
            $raw = [System.IO.File]::ReadAllText($file, [System.Text.Encoding]::UTF8)
            $obj = $raw | ConvertFrom-Json
            if ($null -ne $obj) {
                foreach ($p in $obj.PSObject.Properties) {
                    $map[$p.Name] = [string]$p.Value
                }
            }
        } catch { }
    }
    return $map
}

function Write-JuiceBookmarks {
    param([Parameter(Mandatory)][hashtable]$Bookmarks)
    $file = Get-JuiceBookmarksPath
    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
    $json = $Bookmarks | ConvertTo-Json -Depth 3
    [System.IO.File]::WriteAllText($file, $json, $utf8NoBom)
}

function bm-add {
    param([string]$Name)
    if (-not $Name) { $Name = Split-Path -Leaf (Get-Location).Path }
    $bookmarks = Read-JuiceBookmarks
    $bookmarks[$Name] = (Get-Location).Path
    Write-JuiceBookmarks -Bookmarks $bookmarks
    Write-Host "Bookmarked: $Name -> $($bookmarks[$Name])" -ForegroundColor Green
}

function bm {
    param([string]$Name)
    $bookmarks = Read-JuiceBookmarks
    if ($bookmarks.Count -eq 0) {
        Write-Host "No bookmarks yet. Use 'bm-add [name]' to create one." -ForegroundColor Yellow
        return
    }
    if (-not $Name) {
        $fzf = Get-JuiceToolPath 'fzf'
        if ($fzf) {
            $rows = $bookmarks.GetEnumerator() | Sort-Object Name | ForEach-Object { "$($_.Key)`t$($_.Value)" }
            $preview = if (Get-JuiceToolPath 'eza') { 'eza --icons --color=always -lh {2}' } else { 'dir {2}' }
            $picked = $rows | & $fzf --height 45% --reverse --border --delimiter "`t" --with-nth '1,2' --preview $preview --prompt 'bookmark> '
            if ($picked) {
                $targetPath = ($picked -split "`t", 2)[1]
                if ($targetPath -and (Test-Path -LiteralPath $targetPath)) { Set-Location -LiteralPath $targetPath; lb }
            }
        } else {
            bm-list
        }
        return
    }
    if ($bookmarks.ContainsKey($Name)) {
        Set-Location -LiteralPath $bookmarks[$Name]
        lb
    } else {
        Write-Host "Bookmark '$Name' not found." -ForegroundColor Red
    }
}

function bm-list {
    $bookmarks = Read-JuiceBookmarks
    if ($bookmarks.Count -eq 0) { Write-Host "No bookmarks yet." -ForegroundColor Yellow; return }
    Write-Host "`nBookmarks:" -ForegroundColor Cyan
    foreach ($entry in ($bookmarks.GetEnumerator() | Sort-Object Name)) {
        Write-Host ("  {0,-16} -> {1}" -f $entry.Key, $entry.Value) -ForegroundColor Green
    }
    Write-Host ""
}

function bm-rm {
    param([Parameter(Mandatory)][string]$Name)
    $bookmarks = Read-JuiceBookmarks
    if ($bookmarks.ContainsKey($Name)) {
        $bookmarks.Remove($Name)
        Write-JuiceBookmarks -Bookmarks $bookmarks
        Write-Host "Removed bookmark: $Name" -ForegroundColor Green
    } else {
        Write-Host "Bookmark '$Name' not found." -ForegroundColor Red
    }
}

# ---------- Help ----------
function nav-help {
    Write-Host "`nnav-enhance :: Navigation, eza & zoxide" -ForegroundColor Magenta
    $lsMode = if ($global:JuiceConfig -and $global:JuiceConfig.overrideLs -and (Get-JuiceToolPath 'eza')) { 'ON (eza with PS flag passthrough)' } else { 'OFF (run: juice-toggle ls on)' }
    Write-Host "  Smart ls override: $lsMode`n" -ForegroundColor DarkGray
    Write-Host "  Listings : lb, ll, la, lt (2-lvl), ltt (4-lvl), ld, lg, ldo, lf, lz, lm, lc, lp, lr, lbig" -ForegroundColor Cyan
    Write-Host "  Filters  : lmedia, lcode, ldoc, lgrep <pattern>, lst (dir stats)" -ForegroundColor Cyan
    Write-Host "  Parents  : .., ..., ...., cdg <path>" -ForegroundColor Cyan
    Write-Host "  Zoxide   : zz, zi (fzf), zc (VS Code), ze (Explorer), zn (numbered), z-, za, zx (menu)" -ForegroundColor Cyan
    Write-Host "  Projects : pj [path] (git repos), fn <pattern> (fuzzy dir search)" -ForegroundColor Cyan
    Write-Host "  Bookmarks: bm-add [name], bm [name], bm-list, bm-rm <name>`n" -ForegroundColor Cyan
}

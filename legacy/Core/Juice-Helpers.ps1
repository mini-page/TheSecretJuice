# Juice-Helpers.ps1
# Shared lightweight helper & TUI functions for TheSecretJuice ecosystem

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
    $line  = '═' * $inner
    $text  = if ($Title.Length -gt ($inner - 2)) { $Title.Substring(0, $inner - 2) } else { $Title }
    $pad   = $text.PadRight($inner - 2)
    Write-Host "`n╔$line╗" -ForegroundColor Magenta
    Write-Host "║ $pad ║" -ForegroundColor Magenta
    Write-Host "╚$line╝`n" -ForegroundColor Magenta
}

function Show-JuiceProgress {
    param(
        [Parameter(Mandatory)][int]$Current,
        [Parameter(Mandatory)][int]$Total,
        [string]$Activity = 'Loading',
        [string]$Status = '',
        [int]$BarWidth = 24
    )
    if ($Total -le 0) { return }
    $pct    = [math]::Min(100, [math]::Max(0, [math]::Round(($Current / $Total) * 100)))
    $filled = [math]::Round(($pct / 100) * $BarWidth)
    $empty  = $BarWidth - $filled
    $bar    = ('█' * $filled) + ('░' * $empty)
    $msg    = "`r  [$bar] $($pct.ToString().PadLeft(3))% | $Activity"
    if ($Status) { $msg += " :: $Status" }
    $padded = $msg.PadRight(78)
    if ($Current -ge $Total) {
        Write-Host $padded -ForegroundColor Green
    } else {
        Write-Host $padded -NoNewline -ForegroundColor Cyan
    }
}

function Show-JuiceHelp {
    param(
        [string]$Title,
        [array]$Commands # Array of hashtables: @{ Cmd="..."; Desc="..." }
    )
    Write-JuiceBanner -Title $Title
    Write-Host "Available Commands:" -ForegroundColor Yellow
    foreach ($c in $Commands) {
        Write-Host "  • " -NoNewline -ForegroundColor Gray
        Write-Host ($c.Cmd.PadRight(18)) -ForegroundColor Green -NoNewline
        Write-Host " : " -NoNewline -ForegroundColor White
        Write-Host $c.Desc -ForegroundColor Gray
    }
    Write-Host ""
}

function Get-JuiceRegistry {
    @(
        [pscustomobject]@{
            Name     = 'nav'
            Category = 'Plugin'
            RelPath  = 'Plugins\nav-enhance.ps1'
            Commands = @('zz','zi','zc','ze','zn','z-','za','lb','ll','la','lt','ld','lz','lm','lc','ldo','lf','lg','lt3','lta','ltt','lp','lmedia','lcode','ldoc','lr','lbig','zlt','zx','pj','fn','cdg','lgrep','bm','bm-add','bm-list','bm-rm','nav-help')
            Aliases  = @{}
            HelpCmd  = 'nav-help'
            Desc     = 'zoxide + eza listings, size filters (lbig +10/-10), bookmarks'
        }
        [pscustomobject]@{
            Name     = 'git'
            Category = 'Plugin'
            RelPath  = 'Plugins\git-enhance.ps1'
            Commands = @('g','g-status','g-log','g-commit','g-branch','git-help')
            Aliases  = @{}
            HelpCmd  = 'git-help'
            Desc     = 'Interactive git menu, conventional commits & branch switcher'
        }
        [pscustomobject]@{
            Name     = 'fzf'
            Category = 'Plugin'
            RelPath  = 'Plugins\fzf-enhance.ps1'
            Commands = @('fz','Invoke-FzfFileSearch','Invoke-FzfProcessKiller','Invoke-FzfHistorySearch','fzf-help')
            Aliases  = @{}
            HelpCmd  = 'fzf-help'
            Desc     = 'Fuzzy file search, process killer & safe history recall'
        }
        [pscustomobject]@{
            Name     = 'cipher'
            Category = 'Plugin'
            RelPath  = 'Plugins\cipher-enhance.ps1'
            Commands = @('cipher','cipher-encrypt','cipher-decrypt','cipher-status','cipher-wipe','cipher-help')
            Aliases  = @{}
            HelpCmd  = 'cipher-help'
            Desc     = 'EFS file/folder encryption and secure wipe (lazy-loaded)'
        }
        [pscustomobject]@{
            Name     = 'acllock'
            Category = 'Plugin'
            RelPath  = 'Plugins\acllock-enhance.ps1'
            Commands = @('acllock','acl-help','Install-AclLock')
            Aliases  = @{ 'acl' = 'acllock'; 'lock' = 'acllock' }
            HelpCmd  = 'acl-help'
            Desc     = 'Wrapper for mini-page/asllock (NTFS ACL lock + Vault auth)'
        }
        [pscustomobject]@{
            Name     = 'winbatched'
            Category = 'Plugin'
            RelPath  = 'Plugins\winbatched-enhance.ps1'
            Commands = @('winbatched','winbatched-help','Install-WinBatched')
            Aliases  = @{}
            HelpCmd  = 'winbatched-help'
            Desc     = 'Optional mini-page/WinBatched .bat pack (cleanup/net/sys/utils)'
        }
        [pscustomobject]@{
            Name     = 'sniprun'
            Category = 'Muscle'
            RelPath  = 'Plugins\go-muscles-enhance.ps1'
            Commands = @('sniprun')
            Aliases  = @{ 'snips' = 'sniprun' }
            HelpCmd  = ''
            Desc     = 'Zoxide-style command snippet runner & alias DB (mini-page/sniprun)'
        }
        [pscustomobject]@{
            Name     = 'typer'
            Category = 'Muscle'
            RelPath  = 'Plugins\go-muscles-enhance.ps1'
            Commands = @('typer')
            Aliases  = @{}
            HelpCmd  = ''
            Desc     = 'Terminal typing speed game & test TUI (mini-page/typer)'
        }
        [pscustomobject]@{
            Name     = 'mean'
            Category = 'Muscle'
            RelPath  = 'Plugins\go-muscles-enhance.ps1'
            Commands = @('mean')
            Aliases  = @{ 'mean-cli' = 'mean' }
            HelpCmd  = ''
            Desc     = 'Terminal dictionary & active-recall vocab TUI (mini-page/mean-cli)'
        }
        [pscustomobject]@{
            Name     = 'syncmaster'
            Category = 'Muscle'
            RelPath  = 'Plugins\syncmaster-enhance.ps1'
            Commands = @('syncmaster','Install-SyncMaster')
            Aliases  = @{ 'sync' = 'syncmaster'; 'syncui' = 'syncmaster' }
            HelpCmd  = ''
            Desc     = 'Robocopy file sync TUI & saved profiles (mini-page/SyncMaster)'
        }
        [pscustomobject]@{
            Name     = 'pdfy'
            Category = 'Muscle'
            RelPath  = 'Plugins\pdfy-enhance.ps1'
            Commands = @('pdfy','Install-PDFy')
            Aliases  = @{}
            HelpCmd  = ''
            Desc     = 'PDF malware analysis API, Web UI & TUI (mini-page/PDFy)'
        }
        [pscustomobject]@{
            Name     = 'man'
            Category = 'Core'
            RelPath  = 'Dev\Man-Pwsh.ps1'
            Commands = @('Get-FormattedHelp')
            Aliases  = @{ 'man' = 'Get-FormattedHelp' }
            HelpCmd  = ''
            Desc     = 'Enhanced formatted PowerShell help viewer'
        }
        [pscustomobject]@{
            Name     = 'profile'
            Category = 'Core'
            RelPath  = 'Core\Profile-Management.ps1'
            Commands = @('Profile')
            Aliases  = @{ 'profile-manage' = 'Profile' }
            HelpCmd  = ''
            Desc     = 'Edit, reload, backup & compare PowerShell profile'
        }
        [pscustomobject]@{
            Name     = 'dashboard'
            Category = 'Core'
            RelPath  = 'Core\Juice-Dashboard.ps1'
            Commands = @('Start-JuiceDashboard')
            Aliases  = @{ 'juice-dashboard' = 'Start-JuiceDashboard' }
            HelpCmd  = ''
            Desc     = 'Local token-secured web Control Center'
        }
    )
}

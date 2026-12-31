package manifest

// BuiltinCatalog returns the official TheSecretJuice v4 module metadata so a
// standalone downloaded juice.exe works out of the box even with no repo cloned.
// Files on disk (modules/*/juice.module.json or ~/.juice/plugins/*) always override these entries.
func BuiltinCatalog() []ModuleManifest {
	return []ModuleManifest{
		{
			Name: "mean", Version: "2.0.0", Category: "Knowledge", Binary: "mean",
			Description: "Terminal Dictionary OS & A-Z Browser with free fallbacks (dictionaryapi.dev, Wiktionary, Datamuse, offline SQLite)",
			Commands: []string{"mean", "mean-cli"}, Aliases: []string{"mean-cli"}, DefaultEnabled: true, BuildPkg: "./cmd/mean",
			Help: HelpSpec{Title: "mean v2 — Dictionary OS", Tagline: "Multi-source free dictionary browser, Leitner SRM & games", Usage: "mean [word | browse | dict | learn | review | game]"},
		},
		{
			Name: "pdfy", Version: "2.0.0", Category: "Security", Binary: "pdfy",
			Description: "Native multi-format document malware & threat analyzer (PDF, Office, archives, scripts, PE/LNK, images)",
			Commands: []string{"pdfy"}, Aliases: []string{"docscan"}, DefaultEnabled: true, BuildPkg: "./cmd/pdfy",
			Help: HelpSpec{Title: "PDFy v2 — Document Threat Analyzer", Tagline: "Static multi-format scanner with structured TUI/MD/JSON reports", Usage: "pdfy [scan] <file-or-dir> [--deep] [--export md|json|txt]"},
		},
		{
			Name: "sniprun", Version: "2.0.0", Category: "Productivity", Binary: "sniprun",
			Description: "Zoxide-style command snippet runner, frecency DB & Bubble Tea browser with offline static safety checks",
			Commands: []string{"sniprun", "snips"}, Aliases: []string{"snips"}, RiskLevel: "warning", DefaultEnabled: true, BuildPkg: ".",
			Help: HelpSpec{Title: "sniprun (snips)", Tagline: "Command alias DB & Bubble Tea TUI", Usage: "snips [alias | command... alias | search | list | save]"},
		},
		{
			Name: "typer", Version: "1.3.0", Category: "Productivity", Binary: "typer",
			Description: "Modern Bubble Tea typing speed test, game modes, themes & trouble-key analytics",
			Commands: []string{"typer"}, DefaultEnabled: true, BuildPkg: ".",
			Help: HelpSpec{Title: "typer — Typing Speed TUI", Tagline: "Offline-first typing game & analytics", Usage: "typer"},
		},
		{
			Name: "acllock", Version: "2.0.0", Category: "Security", Binary: "acllock",
			Description: "Windows NTFS ACL lock/unlock/backup/restore/recover + audit log TUI",
			Commands: []string{"acllock", "acl", "lock"}, Aliases: []string{"acl", "lock"}, RiskLevel: "warning", DefaultEnabled: true, BuildPkg: "./cmd/acllock",
			Help: HelpSpec{Title: "acllock — NTFS ACL Manager", Tagline: "Safe permission locking with backups & recovery", Usage: "acllock [tui | lock | unlock | status | backup | restore | recover]"},
		},
		{
			Name: "syncmaster", Version: "2.0.0", Category: "System", Binary: "syncmaster",
			Description: "Robocopy sync TUI (One-Way, Mirror, Two-Way, Restore) with profiles & dry-run preview",
			Commands: []string{"syncmaster", "sync", "syncui"}, Aliases: []string{"sync", "syncui"}, RiskLevel: "warning", DefaultEnabled: true, BuildPkg: "./cmd/syncmaster",
			Help: HelpSpec{Title: "SyncMaster v2 — Robocopy Sync TUI", Tagline: "Multi-threaded sync with saved profiles", Usage: "syncmaster [tui | oneway | mirror | twoway | restore | profiles | drives]"},
		},
		{
			Name: "winbatched", Version: "2.0.0", Category: "System", Binary: "winbatched",
			Description: "Grouped Windows toolkit TUI with risk previews + instant native sys/net/tools probes",
			Commands: []string{"winbatched", "sys", "net", "tools"}, Aliases: []string{"wb"}, RiskLevel: "warning", DefaultEnabled: true, BuildPkg: "./cmd/winbatched",
			Help: HelpSpec{Title: "WinBatched v2", Tagline: "Native sys/net/tools + Windows script launcher", Usage: "winbatched [tui | sys | net | tools | list | <script>]"},
		},
		{
			Name: "git", Version: "2.0.0", Category: "Dev", Binary: "jgit",
			Description: "Bubble Tea Git status/stage/diff viewer, graph log, branch switcher & conventional commits",
			Commands: []string{"jgit", "g"}, Aliases: []string{"g"}, ExternalDeps: []string{"git"}, DefaultEnabled: true, BuildPkg: "./cmd/jgit",
			Help: HelpSpec{Title: "jgit (g) — Interactive Git TUI", Tagline: "Status, diff, graph log & branches", Usage: "jgit [tui | status | log | commit | branch]"},
		},
		{
			Name: "nav", Version: "2.0.0", Category: "Productivity", Binary: "jnav",
			Description: "Bookmarks, Git project finder & lbig size explorer paired with thin zoxide cd hook",
			Commands: []string{"jnav", "lbig", "bm"}, Aliases: []string{"lbig", "bm"}, RequiresShellHook: true, ExternalDeps: []string{"zoxide", "eza"}, DefaultEnabled: true, BuildPkg: "./cmd/jnav",
			Help: HelpSpec{Title: "jnav — Navigation & Bookmarks", Tagline: "Size filters, bookmarks & project finder", Usage: "jnav [tui | lbig | bm | projects]"},
		},
		{
			Name: "fzf", Version: "2.0.0", Category: "Productivity", Binary: "jfzf",
			Description: "Zero-dependency native Go fuzzy file finder & process list TUI",
			Commands: []string{"jfzf", "fz"}, Aliases: []string{"fz"}, RiskLevel: "warning", DefaultEnabled: true, BuildPkg: "./cmd/jfzf",
			Help: HelpSpec{Title: "jfzf (fz) — Native Fuzzy Finder", Tagline: "Zero-dep file & process browser", Usage: "jfzf [files [dir] | procs]"},
		},
		{
			Name: "cipher", Version: "2.0.0", Category: "Security", Binary: "jcipher",
			Description: "Preview-first Windows EFS encryption, decryption, status & free-space wipe wrapper",
			Commands: []string{"jcipher", "cipher"}, ExternalDeps: []string{"cipher"}, RiskLevel: "warning", DefaultEnabled: true, BuildPkg: "./cmd/jcipher",
			Help: HelpSpec{Title: "jcipher — Windows EFS Wrapper", Tagline: "Safe encrypt, decrypt, status & wipe", Usage: "jcipher [status | encrypt | decrypt | wipe] <path>"},
		},
		{
			Name: "ytdlp", Version: "2.0.0", Category: "Media", Binary: "jytdlp",
			Description: "Preset wrapper around yt-dlp (video, audio, playlist, browser cookies)",
			Commands: []string{"jytdlp", "yt"}, Aliases: []string{"yt"}, ExternalDeps: []string{"yt-dlp"}, DefaultEnabled: false, BuildPkg: "./cmd/jytdlp",
			Help: HelpSpec{Title: "jytdlp (yt) — Media Wrapper", Tagline: "Video, audio & playlist presets", Usage: "jytdlp [video | audio | playlist | config] <url>"},
		},
		{
			Name: "profile", Version: "2.0.0", Category: "Core", Binary: "jprofile",
			Description: "PowerShell profile backup, inspection & shell boot benchmarker",
			Commands: []string{"jprofile"}, DefaultEnabled: true, BuildPkg: "./cmd/jprofile",
			Help: HelpSpec{Title: "jprofile — Profile Manager", Tagline: "Backup, inspect & benchmark startup", Usage: "jprofile [path | backup | bench | show]"},
		},
	}
}

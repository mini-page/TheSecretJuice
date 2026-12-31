package winbatched

import "embed"

// ScriptsFS embeds the bundled Windows automation scripts so standalone
// winbatched.exe works identically with or without a cloned monorepo.
//
//go:embed all:scripts
var ScriptsFS embed.FS

# Legacy v2 / v3 PowerShell Scripts (Archived)

This folder archives the **historical PowerShell v2/v3 implementation** of **TheSecretJuice**.

> **⚠️ Do not add new features or install from here.**
> All v4 tools are native, zero-web Go binaries located under [`../modules/`](../modules/) and orchestrated by [`../cmd/juice/`](../cmd/juice/).

## Use v4 Instead

| Legacy v2/v3 | v4 Replacement |
| :--- | :--- |
| `legacy/install.ps1` | [`scripts/install.ps1`](../scripts/install.ps1) (or release ZIP / `juice add`) |
| `legacy/Load-Juice.ps1` | [`shell/juice.ps1`](../shell/juice.ps1) (thin cached shim loader) |
| `legacy/Run-Steroid.ps1` | `juice run <module>` or direct binary execution |
| `legacy/Install-Prereqs.ps1` | Optional external tool checks via `juice doctor` |
| `legacy/test.ps1` | `scripts/verify-parity.ps1` and `go test ./...` |
| `legacy/Core/` | [`cmd/juice/`](../cmd/juice/) & [`pkg/juicekit/`](../pkg/juicekit/) |
| `legacy/Plugins/` | [`modules/<name>/`](../modules/) (standalone Go modules with `juice.module.json`) |
| `legacy/Steroids/` | Consolidated into [`modules/`](../modules/) (`winbatched`, `git`, `nav`, `fzf`, `cipher`, `acllock`, `syncmaster`, `ytdlp`, `profile`) |

## Historical URLs Note

Scripts inside `legacy/Core/` and `legacy/Plugins/` reference pre-monorepo GitHub repositories (`mini-page/asllock`, `mini-page/WinBatched`, `mini-page/SyncMaster`, `mini-page/PDFy`, `mini-page/sniprun`, `mini-page/typer`, `mini-page/mean-cli`). Those repositories have been consolidated into [`https://github.com/mini-page/TheSecretJuice`](https://github.com/mini-page/TheSecretJuice) under `modules/<name>/`.

These files are kept purely for historical reference and migration verification.

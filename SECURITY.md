# 🔒 Security Policy

## Supported Versions

| Version | Supported | Notes |
| :--- | :---: | :--- |
| **v4.x** | ✅ Yes | Active native Go + Bubble Tea monorepo |
| v3.x / v2.x | ⚠️ Legacy only | PowerShell scripts kept for reference in `Core/`, `Plugins/`, `Steroids/` |

---

## 🚨 Reporting a Vulnerability

If you discover a security vulnerability in TheSecretJuice (or any module under `modules/`), **please do not open a public issue with exploit details**.

1. **Preferred:** Report privately via **GitHub Security Advisories** (`Security` tab → *Report a vulnerability* on `mini-page/TheSecretJuice`).
2. **If unavailable:** Open a minimal issue asking the maintainer for a private contact channel, without posting PoC payloads or sensitive data.

Please include:
- Affected version and module/binary name (e.g., `juice v4.0.0`, `pdfy v2.0.0`)
- OS and architecture (e.g., Windows 11 `amd64`)
- Clear reproduction steps and expected vs. actual impact

---

## 🛡️ Security Design & Guarantees (v4)

- **Zero Web Surface:** v4 removed the legacy local HTTP dashboard (`Juice-Dashboard.ps1`) and `mean serve` REST server — no listening sockets are opened.
- **Release Integrity:** Every GitHub Release includes SHA-256 hashes in `checksums.txt`. `juice add <name>` verifies downloaded standalone binaries against `checksums.txt` when present.
- **Static-Only Analysis (`pdfy`):** `modules/pdfy/` inspects file bytes, headers, streams, and archives statically and **never executes** scanned files. Magic-byte checks catch spoofed extensions (e.g., `MZ` executable renamed to `.pdf`).
- **Offline Safety Analysis (`sniprun`):** Command risk checks run locally via `pkg/juicekit/safety` — no external API keys or telemetry upload required.
- **Explicit Permission vs. Encryption Boundary:**
  - `acllock` (`modules/acllock/`) manages **Windows NTFS ACL permissions** — it is *not* cryptographic encryption. Always keep `.acllock/` backups and know `acllock recover`.
  - `jcipher` (`modules/cipher/`) wraps Windows **EFS (`cipher.exe`)** for OS-level encryption and destructive free-space wipes (`/w`), gated behind `--dry-run` and confirmations.
- **Destructive Action Safeguards:** `syncmaster mirror`, `acllock lock/unlock`, `jcipher encrypt/decrypt/wipe`, `jfzf procs` kill, and `sniprun` execution expose dry-run previews and/or confirmation gates.
- **Docs Website Hardening:** `docs/module.html` sanitizes rendered Markdown HTML by stripping `<script>`, `<iframe>`, `<object>`, `<embed>`, `<form>`, `<style>`, inline `on*` handlers, and dangerous URL protocols (`javascript:`, `vbscript:`, `data:`).

---

## ⚠️ What Is Out of Scope

- Third-party external tools invoked by wrappers (`git`, `yt-dlp`, `zoxide`, `eza`, `robocopy`, `cipher`) — report upstream vulnerabilities to their respective maintainers.
- User-authored `.bat` / `.ps1` scripts or custom snippets intentionally executed by the user.
- Legacy unmaintained v2/v3 PowerShell scripts unless they represent a live issue affecting v4 users.

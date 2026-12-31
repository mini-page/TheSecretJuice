# 🔐 cipher (jcipher) — Windows EFS Encryption & Wipe Wrapper

**Folder:** `modules/cipher/` · **Binary:** `jcipher` · **Commands:** `jcipher`, `cipher` · **Category:** Security · **Version:** `2.0.0` · **Risk:** `warning` · **External Dep:** `cipher` (built into Windows) · **Platforms:** Windows · **Default:** Enabled

Preview-first native Go wrapper around Windows `cipher.exe` for Encrypting File System (EFS) encryption, decryption, status inspection, and free-space sanitization with `--dry-run` and confirmation gates.

---

## ⌨️ Commands

| Command | Usage | Risk | Summary |
| :--- | :--- | :--- | :--- |
| **status** | `jcipher status <path>` | safe | Show EFS encryption state |
| **encrypt** | `jcipher encrypt <path> [-r] [--dry-run]` | warning | Encrypt file or folder with Windows EFS |
| **decrypt** | `jcipher decrypt <path> [-r] [--dry-run]` | warning | Decrypt EFS-protected file or folder |
| **wipe** | `jcipher wipe <drive-dir> [--dry-run]` | dangerous | Overwrite deleted free disk space (`cipher /w`) |

---

## 🛠️ Build Standalone

```powershell
cd modules/cipher
go build -buildvcs=false -o bin/jcipher.exe ./cmd/jcipher
./bin/jcipher.exe -help
```

**Source:** [modules/cipher/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/cipher) · **Legacy PS doc:** [cipher-enhance.md](cipher-enhance.md) · **With Juice:** `juice add cipher` · `juice-help cipher`

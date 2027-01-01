#!/bin/sh
# One-line installer for TheSecretJuice v4 on Linux & macOS (zero clone, zero Go required).
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.sh | sh
# Optional env vars:
#   JUICE_HOME=~/.juice  JUICE_VERSION=4.0.1  JUICE_NO_PROFILE=1  JUICE_NO_PATH=1
set -eu

REPO="mini-page/TheSecretJuice"
JUICE_HOME="${JUICE_HOME:-$HOME/.juice}"
BIN_DIR="$JUICE_HOME/bin"
if [ -n "${JUICE_VERSION:-}" ]; then
  CLEAN_VER="${JUICE_VERSION#v}"
  BASE_URL="https://github.com/$REPO/releases/download/v$CLEAN_VER"
else
  BASE_URL="https://github.com/$REPO/releases/latest/download"
fi

case "$(uname -s)" in
  Linux*)  OS="linux" ;;
  Darwin*) OS="darwin" ;;
  *) echo "Unsupported OS: $(uname -s). On Windows, run install.ps1 instead." >&2; exit 1 ;;
esac

case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

ASSET="juice-$OS-$ARCH"

download() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$1" -o "$2"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$2" "$1"
  else
    echo "Neither curl nor wget found." >&2
    exit 1
  fi
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print tolower($1)}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print tolower($1)}'
  else
    echo ""
  fi
}

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT INT TERM

echo "Installing TheSecretJuice v4 ($ASSET)..."
download "$BASE_URL/checksums.txt" "$TMP_DIR/checksums.txt"
EXPECTED="$(awk -v target="$ASSET" '
  { gsub(/^\xef\xbb\xbf/, ""); gsub(/\r/, "") }
  $2 == target { print tolower($1); exit }
' "$TMP_DIR/checksums.txt")"

if [ -z "$EXPECTED" ]; then
  echo "Asset $ASSET not found in checksums.txt at $BASE_URL" >&2
  exit 1
fi

download "$BASE_URL/$ASSET" "$TMP_DIR/$ASSET"
ACTUAL="$(sha256_file "$TMP_DIR/$ASSET")"
if [ -n "$ACTUAL" ] && [ "$ACTUAL" != "$EXPECTED" ]; then
  echo "SHA-256 verification FAILED for $ASSET (expected $EXPECTED, got $ACTUAL)" >&2
  exit 1
fi
if [ -n "$ACTUAL" ]; then
  echo "SHA-256 verified."
else
  echo "Warning: sha256sum/shasum not found; skipped local hash check." >&2
fi

mkdir -p "$BIN_DIR"
mv "$TMP_DIR/$ASSET" "$BIN_DIR/juice"
chmod +x "$BIN_DIR/juice"

SHELL_NAME="$(basename "${SHELL:-sh}")"
RC_FILE=""
INIT_SHELL=""
case "$SHELL_NAME" in
  zsh)
    RC_FILE="$HOME/.zshrc"
    INIT_SHELL="zsh"
    ;;
  bash)
    if [ "$OS" = "darwin" ] && [ -f "$HOME/.bash_profile" ]; then
      RC_FILE="$HOME/.bash_profile"
    else
      RC_FILE="$HOME/.bashrc"
    fi
    INIT_SHELL="bash"
    ;;
  *)
    RC_FILE="$HOME/.profile"
    INIT_SHELL=""
    ;;
esac

if [ "${JUICE_NO_PROFILE:-0}" != "1" ] && [ -n "$RC_FILE" ]; then
  if [ -f "$RC_FILE" ] && grep -q "TheSecretJuice" "$RC_FILE"; then
    echo "Profile already configured: $RC_FILE"
  else
    {
      echo ""
      echo "# >>> TheSecretJuice >>>"
      if [ "${JUICE_NO_PATH:-0}" != "1" ]; then
        echo "export PATH=\"$BIN_DIR:\$PATH\""
      fi
      if [ -n "$INIT_SHELL" ]; then
        echo "if command -v juice >/dev/null 2>&1; then eval \"\$(juice shell init $INIT_SHELL)\"; fi"
      fi
      echo "# <<< TheSecretJuice <<<"
    } >> "$RC_FILE"
    echo "Added shell hook to $RC_FILE"
  fi
fi

"$BIN_DIR/juice" version
"$BIN_DIR/juice" doctor || true

cat <<EOF

Ready! Restart your shell (or run: source $RC_FILE) and then try:
  juice                                     # Open the 5-tab Control Center
  juice add mean pdfy typer sniprun jgit jnav jfzf   # Download tools
  juice-help                                # Interactive help for every tool
EOF

#!/bin/sh
set -e

# Detect OS
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$ARCH" in
    x86_64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

case "$OS" in
    darwin) OS="darwin" ;;
    linux) OS="linux" ;;
    *) echo "Unsupported OS: $OS"; exit 1 ;;
esac

BINARY_NAME="typer-${OS}-${ARCH}"
if [ "$OS" = "windows" ]; then
    BINARY_NAME="${BINARY_NAME}.exe"
fi

DOWNLOAD_URL="https://github.com/mini-page/TheSecretJuice/releases/latest/download/${BINARY_NAME}"
INSTALL_DIR="/usr/local/bin"

# If not running as root and /usr/local/bin isn't writable, fallback to $HOME/.local/bin
if [ ! -w "$INSTALL_DIR" ]; then
    INSTALL_DIR="$HOME/.local/bin"
    mkdir -p "$INSTALL_DIR"
fi

TARGET_PATH="${INSTALL_DIR}/typer"

echo "Installing typer TUI..."
echo "Downloading from: ${DOWNLOAD_URL}"

if command -v curl >/dev/null 2>&1; then
    curl -sSfL "$DOWNLOAD_URL" -o "$TARGET_PATH"
elif command -v wget >/dev/null 2>&1; then
    wget -qO "$TARGET_PATH" "$DOWNLOAD_URL"
else
    echo "Error: curl or wget is required to download typer."
    exit 1
fi

chmod +x "$TARGET_PATH"

echo ""
echo "✓ typer successfully installed at: ${TARGET_PATH}"
if ! echo "$PATH" | grep -q "$INSTALL_DIR"; then
    echo "Warning: ${INSTALL_DIR} is not in your PATH. Please add it to your profile (e.g. .bashrc or .zshrc):"
    echo "  export PATH=\"\$PATH:${INSTALL_DIR}\""
fi
echo "  Run 'typer' to start playing!"
echo ""

#!/usr/bin/env bash
set -euo pipefail
INSTALL_DIR="${HOME}/.local/bin"
mkdir -p "${INSTALL_DIR}"
go build -o "${INSTALL_DIR}/sniprun" .
ln -sf "${INSTALL_DIR}/sniprun" "${INSTALL_DIR}/snips"
echo "Installed sniprun + snips to ${INSTALL_DIR}"

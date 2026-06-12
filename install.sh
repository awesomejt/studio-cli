#!/usr/bin/env sh
# install.sh — download and install the studio CLI from GitHub Releases
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/jasongtaylor/studio-cli/main/install.sh | sh
#   # or pin a version:
#   curl -fsSL .../install.sh | VERSION=1.2.3 sh
#   # or override install dir (default: /usr/local/bin):
#   curl -fsSL .../install.sh | INSTALL_DIR=$HOME/.local/bin sh

set -e

REPO="jasongtaylor/studio-cli"
BINARY="studio"
VERSION="${VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

# ── Detect OS ────────────────────────────────────────────────────────────────
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$OS" in
  linux|darwin) ;;
  *)
    echo "Unsupported OS: $OS" >&2
    exit 1
    ;;
esac

# ── Detect architecture ───────────────────────────────────────────────────────
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64)   ARCH="amd64" ;;
  aarch64|arm64)  ARCH="arm64" ;;
  *)
    echo "Unsupported architecture: $ARCH" >&2
    exit 1
    ;;
esac

# ── Resolve 'latest' to an actual version tag ────────────────────────────────
if [ "$VERSION" = "latest" ]; then
  VERSION="$(curl -sf "https://api.github.com/repos/${REPO}/releases/latest" \
    | grep '"tag_name"' \
    | sed 's/.*"tag_name": *"v\([^"]*\)".*/\1/')"
  if [ -z "$VERSION" ]; then
    echo "Could not determine latest release version." >&2
    exit 1
  fi
fi

echo "Installing ${BINARY} v${VERSION} (${OS}/${ARCH}) → ${INSTALL_DIR}/${BINARY}"

# ── Download ──────────────────────────────────────────────────────────────────
BASE_URL="https://github.com/${REPO}/releases/download/v${VERSION}"
TARBALL="${BINARY}_${VERSION}_${OS}_${ARCH}.tar.gz"
CHECKSUM_FILE="checksums.txt"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

curl -fL "${BASE_URL}/${TARBALL}"      -o "${TMP}/${TARBALL}"
curl -fL "${BASE_URL}/${CHECKSUM_FILE}" -o "${TMP}/${CHECKSUM_FILE}"

# ── Verify checksum ───────────────────────────────────────────────────────────
if command -v sha256sum >/dev/null 2>&1; then
  (cd "$TMP" && grep "${TARBALL}" "${CHECKSUM_FILE}" | sha256sum --check --quiet)
elif command -v shasum >/dev/null 2>&1; then
  (cd "$TMP" && grep "${TARBALL}" "${CHECKSUM_FILE}" | shasum -a 256 --check --quiet)
else
  echo "Warning: sha256sum/shasum not found — skipping checksum verification" >&2
fi

# ── Extract and install ───────────────────────────────────────────────────────
tar -xzf "${TMP}/${TARBALL}" -C "$TMP"

if [ ! -f "${TMP}/${BINARY}" ]; then
  echo "Binary '${BINARY}' not found in archive." >&2
  exit 1
fi

if [ -w "$INSTALL_DIR" ]; then
  install -m 755 "${TMP}/${BINARY}" "${INSTALL_DIR}/${BINARY}"
else
  echo "Installing to ${INSTALL_DIR} requires sudo..."
  sudo install -m 755 "${TMP}/${BINARY}" "${INSTALL_DIR}/${BINARY}"
fi

echo "Installed: $(command -v ${BINARY})"
"${INSTALL_DIR}/${BINARY}" version

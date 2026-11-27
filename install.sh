#!/usr/bin/env bash
# Amir Panel native installer (Linux).
#
# Detects OS / architecture / package manager / service manager and builds +
# installs the panel. It is intentionally NON-DESTRUCTIVE: it never removes
# existing services or data, and it asks before installing anything.
#
# Usage:
#   ./install.sh              # detect + build + install to /usr/local/bin
#   ./install.sh --with-service   # additionally register a systemd/OpenRC service (asks first)
#   ./install.sh --data-dir /var/lib/amir-panel
set -euo pipefail

DATA_DIR="/var/lib/amir-panel"
INSTALL_SERVICE=0

for arg in "$@"; do
  case "$arg" in
    --with-service) INSTALL_SERVICE=1 ;;
    --data-dir) DATA_DIR="${2:-$DATA_DIR}"; shift ;;
    -h|--help) grep '^#' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
  esac
done

echo "==> Amir Panel native installer"

# --- OS detection -----------------------------------------------------------
if [ ! -f /etc/os-release ]; then
  echo "ERROR: /etc/os-release not found — unsupported system"; exit 1
fi
. /etc/os-release
OS_NAME="${PRETTY_NAME:-$ID}"
ARCH="$(uname -m)"
echo "    OS: $OS_NAME ($ARCH)"

case "$ARCH" in
  x86_64|aarch64|armv7l) ;;
  *) echo "ERROR: unsupported architecture $ARCH (tested on x86_64; arm64 should work)"; exit 1 ;;
esac

# --- package manager --------------------------------------------------------
PKG=""
for c in apt-get dnf yum pacman zypper apk; do
  command -v "$c" >/dev/null 2>&1 && { PKG="$c"; break; }
done
echo "    package manager: ${PKG:-none found}"

install_pkg() {
  [ -n "$PKG" ] || return 1
  case "$PKG" in
    apt-get) sudo apt-get update -y && sudo apt-get install -y "$1" ;;
    dnf)     sudo dnf install -y "$1" ;;
    yum)     sudo yum install -y "$1" ;;
    pacman)  sudo pacman -S --noconfirm "$1" ;;
    zypper)  sudo zypper install -y "$1" ;;
    apk)     apk add "$1" ;;
  esac
}

# --- dependencies -----------------------------------------------------------
need_go=1; need_node=1
command -v go  >/dev/null 2>&1 && need_go=0
command -v node >/dev/null 2>&1 && need_node=0
command -v git >/dev/null 2>&1 || need_pkg_git=1

if [ "$need_go" = 1 ] || [ "$need_node" = 1 ]; then
  echo "==> Missing build tools (go: $need_go, node: $need_node)"
  if [ -n "${PKG:-}" ]; then
    read -r -p "Install build tools with $PKG now? [y/N] " ans
    if [ "${ans:-n}" = "y" ]; then
      [ "$need_go" = 1 ] && install_pkg golang
      [ "$need_node" = 1 ] && install_pkg nodejs npm
    fi
  fi
fi
command -v go   >/dev/null 2>&1 || { echo "ERROR: Go >= 1.24 is required (https://go.dev/dl/)"; exit 1; }
command -v node >/dev/null 2>&1 || { echo "ERROR: Node.js >= 18 is required (https://nodejs.org)"; exit 1; }

# --- build -------------------------------------------------------------------
SRC_DIR="$(cd "$(dirname "$0")" && pwd)"
BUILD_DIR="$(mktemp -d /tmp/amir-panel-build.XXXX)"
trap 'rm -rf "$BUILD_DIR"' EXIT
echo "==> Building in $BUILD_DIR"

mkdir -p "$BUILD_DIR/backend" "$BUILD_DIR/frontend"
cp -r "$SRC_DIR/backend/."   "$BUILD_DIR/backend/"
cp -r "$SRC_DIR/frontend/."  "$BUILD_DIR/frontend/"

( cd "$BUILD_DIR/frontend" && npm install --no-audit --no-fund && npm run build )
mkdir -p "$BUILD_DIR/web"
cp -r "$BUILD_DIR/frontend/dist/." "$BUILD_DIR/web/"

( cd "$BUILD_DIR/backend" && CGO_ENABLED=0 go build -ldflags="-s -w" -o amir-panel ./cmd/amir-panel )

# --- install ------------------------------------------------------------------
echo "==> Installing"
sudo install -m 0755 "$BUILD_DIR/backend/amir-panel" /usr/local/bin/amir-panel
sudo mkdir -p "$DATA_DIR" "$DATA_DIR/web"
sudo cp -r "$BUILD_DIR/web/." "$DATA_DIR/web/"
if [ ! -f "$DATA_DIR/.env" ]; then
  sudo cp "$SRC_DIR/.env.example" "$DATA_DIR/.env" 2>/dev/null || true
  echo "    environment template copied to $DATA_DIR/.env"
fi

# --- xray binary ---------------------------------------------------------------
if ! command -v xray >/dev/null 2>&1 && [ ! -x /usr/local/bin/xray ]; then
  read -r -p "==> Download official Xray-core binary now? [Y/n] " ans
  if [ "${ans:-y}" != "n" ]; then
    case "$ARCH" in
      x86_64)  XRAY_ASSET="Xray-linux-64.zip" ;;
      aarch64) XRAY_ASSET="Xray-linux-arm64-v8a.zip" ;;
      armv7l)  XRAY_ASSET="Xray-linux-arm32-v7a.zip" ;;
    esac
    TAG=$(curl -fsSL https://api.github.com/repos/XTLS/Xray-core/releases/latest | grep -o '"tag_name": "[^"]*"' | cut -d'"' -f4)
    curl -fsSL -o /tmp/xray.zip "https://github.com/XTLS/Xray-core/releases/download/${TAG}/${XRAY_ASSET}"
    sudo unzip -o -q /tmp/xray.zip -d /usr/local/bin xray
    sudo chmod +x /usr/local/bin/xray
    rm -f /tmp/xray.zip
    echo "    xray installed: $TAG"
  fi
fi

# --- service manager -----------------------------------------------------------
SVC_MGR="none"
if command -v systemctl >/dev/null 2>&1 && systemctl is-system-running >/dev/null 2>&1; then
  SVC_MGR="systemd"
elif command -v rc-service >/dev/null 2>&1; then
  SVC_MGR="openrc"
elif command -v sv >/dev/null 2>&1; then
  SVC_MGR="runit"
fi
echo "    service manager: $SVC_MGR"

if [ "$INSTALL_SERVICE" = 1 ]; then
  if [ "$SVC_MGR" = "systemd" ]; then
    read -r -p "==> Register systemd unit amir-panel.service? [y/N] " ans
    if [ "${ans:-n}" = "y" ]; then
      sudo tee /etc/systemd/system/amir-panel.service >/dev/null <<UNIT
[Unit]
Description=Amir Panel - Xray management panel
After=network.target

[Service]
User=$(whoami)
Environment=AP_ADDR=:8080
Environment=AP_DATA_DIR=$DATA_DIR
Environment=AP_WEB_DIR=$DATA_DIR/web
Environment=AP_XRAY_MANAGE=external
Environment=AP_XRAY_RESTART_CMD=/usr/bin/systemctl restart xray
WorkingDirectory=$DATA_DIR
ExecStart=/usr/local/bin/amir-panel
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
UNIT
      sudo systemctl daemon-reload
      echo "    unit registered. Start with: sudo systemctl enable --now amir-panel"
      echo "    (In external mode, install xray yourself: sudo xray run -c $DATA_DIR/xray/config.json)"
    fi
  else
    echo "    No systemd service auto-configuration for $SVC_MGR."
    echo "    Run the panel manually: AP_DATA_DIR=$DATA_DIR AP_WEB_DIR=$DATA_DIR/web amir-panel"
  fi
else
  echo "==> Done. Run manually:"
  echo "    AP_DATA_DIR=$DATA_DIR AP_WEB_DIR=$DATA_DIR/web amir-panel"
  echo "    then open http://localhost:8080"
fi

#!/bin/sh
# Amir Panel docker entrypoint.
# - optionally downloads the official Xray-core binary into the persisted
#   volume (AP_DOWNLOAD_XRAY=1, default 1) so the panel can manage it
# - starts the panel in the foreground
set -e

XRAY_DIR="$(dirname "$AP_XRAY_BINARY")"
XRAY_VER="${AP_XRAY_VERSION:-latest}"

if [ "$AP_DOWNLOAD_XRAY" != "0" ] && [ ! -x "$AP_XRAY_BINARY" ]; then
  echo "[entrypoint] downloading Xray-core ($XRAY_VER) ..."
  mkdir -p "$XRAY_DIR"
  case "$(uname -m)" in
    x86_64)  XRAY_ASSET="Xray-linux-64.zip" ;;
    aarch64) XRAY_ASSET="Xray-linux-arm64-v8a.zip" ;;
    armv7l)  XRAY_ASSET="Xray-linux-arm32-v7a.zip" ;;
    *) echo "[entrypoint] unsupported arch $(uname -m); set AP_XRAY_BINARY manually"; exit 1 ;;
  esac
  if [ "$XRAY_VER" = "latest" ]; then
    XRAY_TAG=$(curl -fsSL https://api.github.com/repos/XTLS/Xray-core/releases/latest | grep -o '"tag_name": "[^"]*"' | cut -d'"' -f4)
  else
    XRAY_TAG="$XRAY_VER"
  fi
  curl -fsSL -o /tmp/xray.zip "https://github.com/XTLS/Xray-core/releases/download/${XRAY_TAG}/${XRAY_ASSET}"
  unzip -o -q /tmp/xray.zip -d "$XRAY_DIR" xray geoip.dat geosite.dat
  chmod +x "$AP_XRAY_BINARY"
  rm -f /tmp/xray.zip
  echo "[entrypoint] Xray $XRAY_TAG installed at $AP_XRAY_BINARY"
fi

exec "$@"

#!/bin/sh
#
# JOTXT one-key installer for Linux and macOS.
#
# Download and run without cloning the repository:
#   curl -fsSL https://github.com/Kaiyuan/jotxt/releases/latest/download/install.sh -o install.sh
#   sh install.sh                   # download release binary and run first-run setup
#   sh install.sh --native          # force native install
#   sh install.sh --docker          # docker compose up -d --build (source checkout only)
#
# POSIX sh; no sudo is used.

set -eu

DEFAULT_PORT=58680

MODE=auto
START=yes
PORT=$DEFAULT_PORT
DATA_DIR=""
DATA_DIR_SET=no
TMP_DIR=""

usage() {
  cat <<'EOF'
JOTXT installer for Linux and macOS.

Usage: install.sh [options]

Options:
  --docker              Use Docker Compose (requires a source checkout).
  --native              Build with Go or download a release binary.
  --data-dir DIR        Data directory. Default: ./data for Docker. Native
                        runs default the setup wizard to Documents/jotxt;
                        non-interactive runs fall back to
                        ${XDG_DATA_HOME:-$HOME/.local/share}/jotxt.
  --port PORT           Host port. Default: 58680.
  --no-start            Install/build only; do not start JOTXT.
  -h, --help            Show this help.

Environment:
  JOTXT_REPO              GitHub repository for release downloads.
                          Default: Kaiyuan/jotxt.
  JOTXT_VERSION           Release tag to download, e.g. v0.0.5. Default: latest.
  JOTXT_RELEASE_BASE_URL  Optional base URL for prebuilt binaries. The installer
                          requests ${JOTXT_RELEASE_BASE_URL}/jotxt-<os>-<arch>.
  JOTXT_BIN_DIR           Native install directory. Default: ~/.local/bin.
                          Use ./dist to keep the binary in the checkout.

Supported platforms: Linux x86_64/aarch64 and macOS Intel/Apple Silicon.
Windows uses install.ps1 (PowerShell) instead.

Native first run asks for the interface language, data folder, and port, then
saves ~/jotxt.conf (set JOTXT_CONFIG to use another path). --data-dir and
--port seed the setup defaults. Later runs use the saved configuration;
JOTXT_ADDR, JOTXT_DATA_DIR, and JOTXT_DB remain available as overrides.
EOF
}

log() {
  printf '%s\n' "$*"
}

warn() {
  printf 'warning: %s\n' "$*" >&2
}

die() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

cleanup() {
  if [ -n "$TMP_DIR" ] && [ -d "$TMP_DIR" ]; then
    rm -rf "$TMP_DIR"
  fi
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

while [ $# -gt 0 ]; do
  case "$1" in
    --docker)
      MODE=docker
      ;;
    --native)
      MODE=native
      ;;
    --data-dir)
      [ $# -ge 2 ] || die "--data-dir requires a directory"
      DATA_DIR=$2
      DATA_DIR_SET=yes
      shift
      ;;
    --data-dir=*)
      DATA_DIR=${1#*=}
      DATA_DIR_SET=yes
      ;;
    --port)
      [ $# -ge 2 ] || die "--port requires a number"
      PORT=$2
      shift
      ;;
    --port=*)
      PORT=${1#*=}
      ;;
    --no-start)
      START=no
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      die "unknown option: $1 (try --help)"
      ;;
  esac
  shift
done

case "$PORT" in
  ""|*[!0-9]*)
    die "--port must be a number between 1 and 65535"
    ;;
esac
[ "$PORT" -ge 1 ] && [ "$PORT" -le 65535 ] || die "--port must be between 1 and 65535"

UNAME_S=$(uname -s)
case "$UNAME_S" in
  Linux)
    OS=linux
    OS_LABEL=Linux
    ;;
  Darwin)
    OS=darwin
    OS_LABEL=macOS
    ;;
  *)
    die "unsupported operating system: $UNAME_S (expected Linux or Darwin)"
    ;;
esac

UNAME_M=$(uname -m)
case "$UNAME_M" in
  x86_64|amd64)
    ARCH=amd64
    ;;
  arm64|aarch64)
    ARCH=arm64
    ;;
  *)
    die "unsupported architecture: $UNAME_M (expected x86_64/amd64 or arm64/aarch64)"
    ;;
esac

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
REPO_ROOT=$(dirname "$SCRIPT_DIR")
HAS_SOURCE=no
if [ -f "$REPO_ROOT/go.mod" ] && [ -f "$REPO_ROOT/main.go" ]; then
  HAS_SOURCE=yes
else
  REPO_ROOT=""
fi

has_compose() {
  command -v docker >/dev/null 2>&1 || return 1
  if docker compose version >/dev/null 2>&1; then
    return 0
  fi
  if command -v docker-compose >/dev/null 2>&1; then
    return 0
  fi
  return 1
}

compose() {
  if docker compose version >/dev/null 2>&1; then
    docker compose "$@"
  elif command -v docker-compose >/dev/null 2>&1; then
    docker-compose "$@"
  else
    die "Docker Compose is not available (install the Compose plugin or docker-compose)"
  fi
}

if [ "$MODE" = auto ]; then
  if [ "$HAS_SOURCE" = yes ] && has_compose && docker info >/dev/null 2>&1; then
    MODE=docker
  else
    MODE=native
  fi
fi

if [ "$MODE" = docker ]; then
  [ "$HAS_SOURCE" = yes ] || die "Docker mode needs a JOTXT source checkout with docker-compose.yml"
  has_compose || die "Docker Compose is not available (install Docker Desktop or docker-compose)"
fi

if [ -z "$DATA_DIR" ]; then
  if [ "$MODE" = docker ]; then
    DATA_DIR="$REPO_ROOT/data"
  else
    [ -n "${HOME:-}" ] || die "HOME is not set; pass --data-dir"
    DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/jotxt"
  fi
fi

if [ "$MODE" = docker ] || [ "$DATA_DIR_SET" = yes ]; then
  mkdir -p "$DATA_DIR" || die "cannot create data directory: $DATA_DIR"
  DATA_DIR=$(cd "$DATA_DIR" && pwd)
fi

log "JOTXT installer"
log "  platform: $OS_LABEL/$ARCH"
log "  mode:     $MODE"
if [ "$MODE" = docker ] || [ "$DATA_DIR_SET" = yes ]; then
  log "  data:     $DATA_DIR"
else
  log "  data:     setup wizard (first-run default Documents/jotxt; fallback: $DATA_DIR)"
fi
log "  port:     $PORT"

if [ "$MODE" = docker ]; then
  log "Building and starting the Docker image..."
  (
    cd "$REPO_ROOT"
    export JOTXT_PORT="$PORT"
    export JOTXT_DATA_DIR="$DATA_DIR"
    export JOTXT_UID="$(id -u)"
    export JOTXT_GID="$(id -g)"
    if [ "$START" = yes ]; then
      compose up -d --build
    else
      compose build
    fi
  ) || die "Docker Compose failed"

  if [ "$START" = yes ]; then
    log ""
    log "JOTXT is starting at http://localhost:$PORT"
    log "Logs:    docker compose logs -f jotxt"
    log "Stop:    docker compose down"
    log "Data:    $DATA_DIR"
  else
    log ""
    log "Docker image built. Start it with:"
    log "  cd \"$REPO_ROOT\""
    printf '  JOTXT_PORT=%s JOTXT_DATA_DIR="%s" JOTXT_UID=%s JOTXT_GID=%s docker compose up -d\n' \
      "$PORT" "$DATA_DIR" "$(id -u)" "$(id -g)"
  fi
  exit 0
fi

# --- Native install ---------------------------------------------------------

if [ -n "${JOTXT_BIN_DIR:-}" ]; then
  BIN_DIR=$JOTXT_BIN_DIR
elif [ -n "${HOME:-}" ]; then
  BIN_DIR="$HOME/.local/bin"
elif [ -n "$REPO_ROOT" ]; then
  BIN_DIR="$REPO_ROOT/dist"
else
  die "HOME is not set; set JOTXT_BIN_DIR to choose an install directory"
fi

mkdir -p "$BIN_DIR" || die "cannot create install directory: $BIN_DIR"
BIN_DIR=$(cd "$BIN_DIR" && pwd)
BIN="$BIN_DIR/jotxt"

TMP_DIR=$(mktemp -d "${TMPDIR:-/tmp}/jotxt-install.XXXXXX") || die "cannot create a temporary directory"
TMP_BIN="$TMP_DIR/jotxt"
ARTIFACT="jotxt-$OS-$ARCH"

download() {
  URL=$1
  OUT=$2
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 3 --connect-timeout 15 -o "$OUT" "$URL"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$OUT" "$URL"
  else
    die "curl or wget is required to download a release binary"
  fi
}

if [ "$HAS_SOURCE" = yes ] && command -v go >/dev/null 2>&1; then
  log "Building from source..."
  (
    cd "$REPO_ROOT"
    CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -ldflags="-s -w" -o "$TMP_BIN" .
  ) || die "go build failed"
elif [ -n "${JOTXT_RELEASE_BASE_URL:-}" ]; then
  RELEASE_URL="${JOTXT_RELEASE_BASE_URL%/}/$ARTIFACT"
  log "Downloading $RELEASE_URL..."
  download "$RELEASE_URL" "$TMP_BIN" || die "could not download $RELEASE_URL"
  chmod 0755 "$TMP_BIN"
else
  RELEASE_REPO="${JOTXT_REPO:-Kaiyuan/jotxt}"
  RELEASE_VERSION="${JOTXT_VERSION:-latest}"
  if [ "$RELEASE_VERSION" = latest ]; then
    RELEASE_URL="https://github.com/${RELEASE_REPO}/releases/latest/download/$ARTIFACT"
  else
    case "$RELEASE_VERSION" in
      v*) RELEASE_TAG="$RELEASE_VERSION" ;;
      *) RELEASE_TAG="v$RELEASE_VERSION" ;;
    esac
    RELEASE_URL="https://github.com/${RELEASE_REPO}/releases/download/${RELEASE_TAG}/$ARTIFACT"
  fi
  log "Downloading $RELEASE_URL..."
  download "$RELEASE_URL" "$TMP_BIN" || die "could not download $RELEASE_URL"
  chmod 0755 "$TMP_BIN"
fi

if command -v install >/dev/null 2>&1; then
  install -m 0755 "$TMP_BIN" "$BIN" || die "cannot install to $BIN"
else
  cp "$TMP_BIN" "$BIN" || die "cannot install to $BIN"
  chmod 0755 "$BIN" || die "cannot chmod $BIN"
fi

log "Installed $BIN"

CONFIG_PATH="${JOTXT_CONFIG:-}"
if [ -z "$CONFIG_PATH" ] && [ -n "${HOME:-}" ]; then
  CONFIG_PATH="$HOME/jotxt.conf"
fi

if [ "$START" = no ]; then
  log "Not starting (--no-start). Next steps:"
  printf '  "%s" init    # first-run setup, writes %s\n' "$BIN" "${CONFIG_PATH:-~/jotxt.conf}"
  printf '  "%s" start   # start JOTXT in the background\n' "$BIN"
  printf '  "%s" status  # show URL, PID, data folder, and log\n' "$BIN"
  exit 0
fi

NEED_SETUP=yes
if [ -n "$CONFIG_PATH" ] && [ -f "$CONFIG_PATH" ]; then
  NEED_SETUP=no
fi

if [ "$NEED_SETUP" = yes ] && [ -t 0 ] && [ "${JOTXT_NONINTERACTIVE:-}" != 1 ]; then
  log "First-run setup: choose language, data folder, and port (saved to ${CONFIG_PATH:-~/jotxt.conf})"
  if [ "$DATA_DIR_SET" = yes ]; then
    JOTXT_ADDR=":$PORT" \
      JOTXT_DATA_DIR="$DATA_DIR" \
      JOTXT_DB="$DATA_DIR/jotxt.db" \
      "$BIN" init || die "first-run setup failed"
  else
    JOTXT_ADDR=":$PORT" "$BIN" init || die "first-run setup failed"
  fi
fi

if [ -n "$CONFIG_PATH" ] && [ -f "$CONFIG_PATH" ]; then
  log "Starting JOTXT from $CONFIG_PATH"
  log "Press Ctrl+C to stop."
  exec "$BIN"
fi

log "Starting JOTXT at http://localhost:$PORT"
log "Press Ctrl+C to stop."
exec env \
  JOTXT_ADDR=":$PORT" \
  JOTXT_DATA_DIR="$DATA_DIR" \
  JOTXT_DB="$DATA_DIR/jotxt.db" \
  "$BIN"

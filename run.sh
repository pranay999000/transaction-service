#!/usr/bin/env bash
set -euo pipefail

# ── Colours ──────────────────────────────────────────────────────────────────
GREEN="\033[0;32m"
YELLOW="\033[1;33m"
RED="\033[0;31m"
NC="\033[0m"

IMAGE_NAME="${IMAGE_NAME:-transactions-api:local}"
CONTAINER_NAME="${CONTAINER_NAME:-transactions-api-api}"
export IMAGE_NAME CONTAINER_NAME

info()  { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; }

usage() {
  cat <<EOF
Usage: ./run [COMMAND]

Commands:
  run       (default) Build and start the API locally with go run
  build     Compile a binary to ./bin/transactions-api
  test      Run all unit tests with race detector
  docker    Build Docker image and start via docker-compose
  stop      Stop Docker containers (keeps image)
  down      Stop containers and delete the built Docker image
  help      Show this help message
EOF
}

# ── Commands ─────────────────────────────────────────────────────────────────

cmd_run() {
  info "Starting Transactions API on :${PORT:-8080} ..."
  PORT="${PORT:-8080}" go run ./cmd/api
}

cmd_build() {
  info "Building binary ..."
  mkdir -p bin
  CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/transactions-api ./cmd/api
  info "Binary available at ./bin/transactions-api"
}

cmd_test() {
  info "Running tests with race detector ..."
  go test -race -v -count=1 ./...
}

cmd_docker() {
  info "Building Docker image ..."
  docker-compose build
  info "Starting containers ..."
  docker-compose up -d --remove-orphans --force-recreate
  info "API is running at http://localhost:8080"
}

cmd_stop() {
  info "Stopping containers ..."
  docker-compose down
}

cmd_down() {
  info "Stopping containers ..."
  docker-compose down -v --remove-orphans

  info "Removing Docker image: ${IMAGE_NAME} ..."
  docker image rm -f "${IMAGE_NAME}" >/dev/null 2>&1 || true
}

# ── Entrypoint ────────────────────────────────────────────────────────────────

COMMAND="${1:-run}"

case "$COMMAND" in
  run)    cmd_run    ;;
  build)  cmd_build  ;;
  test)   cmd_test   ;;
  docker) cmd_docker ;;
  down)   cmd_down   ;;
  stop)   cmd_stop   ;;
  help|-h|--help) usage ;;
  *)
    error "Unknown command: $COMMAND"
    usage
    exit 1
    ;;
esac

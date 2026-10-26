#!/usr/bin/env bash
# Build the image here, stream it to basestation, restart the stack. Runs from macOS, Linux or Git Bash on Windows.
set -euo pipefail
cd "$(dirname "$0")/.."

case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) engine=(wsl -d Ubuntu -- podman) ;;
  *) engine=("$(command -v podman || command -v docker)") || { echo "ship.sh needs podman or docker" >&2; exit 1; } ;;
esac

# basestation is x86_64, so Apple Silicon has to cross-build
"${engine[@]}" build --platform linux/amd64 -t localhost/orbital .
"${engine[@]}" save localhost/orbital | gzip | ssh basestation 'gunzip | podman load'
ssh basestation 'cd ~/homelab/stacks/orbital && git pull --ff-only && podman-compose --env-file api/.env.production up -d --force-recreate && podman image prune -f'

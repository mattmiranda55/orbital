#!/usr/bin/env bash
# Build the image here, stream it to basestation, restart the stack. Runs from macOS, Linux or Git Bash on Windows.
set -euo pipefail
cd "$(dirname "$0")/.."

case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) engine=(wsl -d Ubuntu -- podman) ;;
  # use whichever engine is actually running: podman on macOS is installed but useless without a started machine
  *)
    engine=()
    for candidate in podman docker; do
      if command -v "$candidate" >/dev/null && "$candidate" info >/dev/null 2>&1; then engine=("$candidate"); break; fi
    done
    [ ${#engine[@]} -gt 0 ] || { echo "ship.sh needs a running podman machine or Docker" >&2; exit 1; }
    ;;
esac

# basestation is x86_64, so Apple Silicon has to cross-build
"${engine[@]}" build --platform linux/amd64 -t localhost/orbital .
"${engine[@]}" save localhost/orbital | gzip | ssh basestation 'gunzip | podman load'
ssh basestation 'cd ~/homelab/stacks/orbital && git pull --ff-only && podman-compose --env-file api/.env.production up -d --force-recreate && podman image prune -f'

#!/usr/bin/env bash
# Build the image here (Podman in WSL), stream it to basestation, restart the stack. Run from Git Bash.
set -euo pipefail
cd "$(dirname "$0")/.."

wsl -d Ubuntu -- podman build -t localhost/orbital .
wsl -d Ubuntu -- podman save localhost/orbital | gzip | ssh basestation 'gunzip | podman load'
ssh basestation 'cd ~/homelab/stacks/orbital && git pull --ff-only && podman-compose --env-file api/.env.production up -d && podman image prune -f'

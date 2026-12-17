#!/usr/bin/env bash
# Wait for GitHub Actions to build the pushed HEAD, then pull that image on basestation and restart the stack.
set -euo pipefail
cd "$(dirname "$0")/.."

sha=$(git rev-parse HEAD)
git fetch -q origin master
[ "$(git rev-parse origin/master)" = "$sha" ] || { echo "HEAD $sha is not what origin/master points to; push it first" >&2; exit 1; }

# the run can take a few seconds to appear after the push
run=""
for _ in $(seq 1 30); do
  run=$(gh run list --workflow build.yml --commit "$sha" --limit 1 --json databaseId --jq '.[0].databaseId // empty')
  [ -n "$run" ] && break
  sleep 2
done
[ -n "$run" ] || { echo "no Build image run found for $sha" >&2; exit 1; }
gh run watch "$run" --exit-status

ssh basestation 'cd ~/homelab/stacks/orbital && git pull --ff-only && podman-compose --env-file api/.env.production pull web app scheduler queue && podman-compose --env-file api/.env.production up -d --force-recreate && podman image prune -f'

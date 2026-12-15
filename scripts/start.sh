#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
./scripts/compose.sh config --quiet
./release/build.sh docker
exec ./scripts/compose.sh up -d --build --wait

#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
export CGO_ENABLED=0

build() {
  local directory=$1 entrypoint=$2 os=$3 arch suffix= output
  if [[ $os == windows ]]; then suffix=.exe; fi
  for arch in amd64 arm64; do
    output="dist/$directory/$os-$arch/stelis-$entrypoint$suffix"
    echo "Building $output"
    GOOS="$os" GOARCH="$arch" go build -trimpath -o "$output" "./cmd/$entrypoint"
  done
}

component=${1-all}
if (( $# > 1 )) || [[ $component != all && $component != frontend && $component != docker ]]; then
  echo "Usage: $0 [frontend|docker|all]" >&2
  exit 2
fi

if [[ $component != docker ]]; then
  for os in linux darwin windows; do
    build frontend tui "$os"
  done
fi
if [[ $component != frontend ]]; then
  build backend server linux
  ./web/build.sh
  rm -rf dist/backend/web
  cp -R dist/frontend/web dist/backend/web
  cp scripts/setup-db.sql dist/backend/setup-db.sql
fi

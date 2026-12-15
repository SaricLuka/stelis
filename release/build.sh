#!/usr/bin/env bash
set -euo pipefail

component=${1-all}
if (( $# > 1 )) || [[ $component != all && $component != frontend && $component != backend ]]; then
  echo "Usage: $0 [frontend|backend|all]" >&2
  exit 2
fi

cd "$(dirname "$0")/.."
export CGO_ENABLED=0

build_component() {
  local directory=$1 entrypoint=$2 os arch suffix output
  for os in linux windows darwin; do
    suffix=
    if [[ $os == windows ]]; then suffix=.exe; fi
    for arch in amd64 arm64; do
      output="release/dist/$directory/$os-$arch/stelis-$entrypoint$suffix"
      echo "Building $output"
      GOOS="$os" GOARCH="$arch" go build -trimpath -o "$output" "./cmd/$entrypoint"
    done
  done
}

if [[ $component == all || $component == frontend ]]; then
  build_component frontend tui
fi
if [[ $component == all || $component == backend ]]; then
  build_component backend server
  cp scripts/setup-db.sql release/dist/backend/setup-db.sql
fi

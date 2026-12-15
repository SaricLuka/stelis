#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
export CGO_ENABLED=0

build_component() {
  local directory=$1 entrypoint=$2 os arch suffix output
  for os in "${platforms[@]}"; do
    suffix=
    if [[ $os == windows ]]; then suffix=.exe; fi
    for arch in amd64 arm64; do
      output="dist/$directory/$os-$arch/stelis-$entrypoint$suffix"
      echo "Building $output"
      GOOS="$os" GOARCH="$arch" go build -trimpath -o "$output" "./cmd/$entrypoint"
    done
  done
}

usage() {
  echo "Usage: $0 [frontend|backend|docker|all]" >&2
  exit 2
}

(( $# <= 1 )) || usage
component=${1-all}
case $component in
  frontend|backend|all) platforms=(linux windows darwin) ;;
  docker) platforms=(linux) ;;
  *) usage ;;
esac

if [[ $component == all || $component == frontend ]]; then
  build_component frontend tui
fi
if [[ $component != frontend ]]; then
  build_component backend server
  cp scripts/setup-db.sql dist/backend/setup-db.sql
fi

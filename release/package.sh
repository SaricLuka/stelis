#!/usr/bin/env bash
# Package the output of a full build. Docker selects the server by TARGETARCH.
set -euo pipefail
cd "$(dirname "$0")/.."

version=$(cat server/VERSION)
if [[ ! $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ || $version != "$(cat tui/VERSION)" ]]; then
  echo "Expected matching server and TUI versions in major.minor.patch format" >&2
  exit 1
fi

stage=$(mktemp -d dist/package.XXXXXXXX)
trap 'rm -rf "$stage"' EXIT
bundle="$stage/stelis"
mkdir -p "$bundle/dist/backend/web"
cp LICENSE release/{.env.example,compose.yaml,Dockerfile,README.md} "$bundle/"
cp dist/backend/setup-db.sql "$bundle/dist/backend/"
cp dist/backend/web/* "$bundle/dist/backend/web/"
for arch in amd64 arm64; do
  mkdir "$bundle/dist/backend/linux-$arch"
  cp "dist/backend/linux-$arch/stelis-server" "$bundle/dist/backend/linux-$arch/"
done

for os in linux darwin windows; do
  ui=stelis-tui
  if [[ $os == windows ]]; then ui=stelis-tui.exe; fi
  for arch in amd64 arm64; do
    name="stelis-${os/darwin/macos}-$arch-v$version"
    cp "dist/frontend/$os-$arch/$ui" "$bundle/"
    if [[ $os == windows ]]; then
      (cd "$stage" && zip -qr "$name.zip" stelis)
      mv "$stage/$name.zip" dist/
    else
      tar -czf "dist/$name.tar.gz" -C "$stage" stelis
    fi
    rm "$bundle/$ui"
  done
done

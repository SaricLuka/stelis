#!/usr/bin/env bash
# Package the output of a full build. Only explicitly listed files enter the archives.
set -euo pipefail
cd "$(dirname "$0")/.."

stage=$(mktemp -d dist/package.XXXXXXXX)
trap 'rm -rf "$stage"' EXIT

archive() {
  local name=$1 output=${2:-$1}
  cp LICENSE "$stage/$name/"
  if [[ $name == *-windows-* ]]; then
    (cd "$stage" && zip -qr "$name.zip" "$name")
    mv "$stage/$name.zip" dist/
  else
    tar -czf "dist/$output.tar.gz" -C "$stage" "$name"
  fi
}

# Keep the original all-platform download and its directory structure.
bundle="$stage/release"
mkdir -p "$bundle/dist/backend" "$bundle/dist/frontend"
cp release/{.env.example,compose.yaml,Dockerfile} "$bundle/"
cp dist/backend/setup-db.sql "$bundle/dist/backend/"

for arch in amd64 arm64; do
  for os in linux darwin windows; do
    target="$os-$arch"
    suffix=
    if [[ $os == windows ]]; then suffix=.exe; fi
    frontend="stelis-frontend-$target"
    backend="stelis-backend-$target"
    mkdir "$stage/$frontend" "$stage/$backend"
    cp "dist/frontend/$target/stelis-tui$suffix" "$stage/$frontend/"
    cp "dist/backend/$target/stelis-server$suffix" "$stage/$backend/"
    cp -R "$stage/$frontend" "$bundle/dist/frontend/$target"
    cp -R "$stage/$backend" "$bundle/dist/backend/$target"
    cp release/.env.example release/native/{compose.yaml,README.md} dist/backend/setup-db.sql "$stage/$backend/"
    archive "$frontend"
    archive "$backend"
  done

  docker="stelis-docker-$arch"
  mkdir -p "$stage/$docker/dist/backend"
  cp release/{.env.example,compose.yaml,Dockerfile} "$stage/$docker/"
  cp dist/backend/setup-db.sql "$stage/$docker/dist/backend/"
  cp -R "$bundle/dist/backend/linux-$arch" "$stage/$docker/dist/backend/"
  archive "$docker"
done

archive release stelis-release

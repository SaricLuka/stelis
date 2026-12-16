#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
mkdir -p dist/frontend
npm ci --prefix web --ignore-scripts --no-audit --no-fund

# These dependencies lack js/wasm platform files. Add them to temporary
# copies only, without modifying go.mod, the module cache or native builds.
work=$(mktemp -d "$PWD/dist/web-build.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
out="$work/web"
mkdir "$out"
cp go.mod go.sum "$work/"
add_platform_file() {
  local module=$1 name=$2 src
  go mod download "$module"
  src=$(go list -m -f '{{.Dir}}' "$module")
  mkdir "$work/$name"
  cp "$src"/*.go "$src/go.mod" "$work/$name/"
  cp "web/_compat/$name.go" "$work/$name/platform_js.go"
  go mod edit -modfile="$work/go.mod" -replace="$module=$work/$name"
}
add_platform_file charm.land/bubbletea/v2 bubbletea
add_platform_file github.com/atotto/clipboard clipboard

GOOS=js GOARCH=wasm go build -trimpath -modfile="$work/go.mod" \
  -ldflags="-s -w" -o "$out/stelis.wasm" ./web
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/{index.html,terminal.css,terminal.js,worker.js} "$out/"
xterm=web/node_modules/@xterm
cp "$xterm"/xterm/{lib/xterm.js,css/xterm.css} "$xterm"/addon-fit/lib/addon-fit.js \
  "$xterm"/addon-unicode11/lib/addon-unicode11.js "$out/"
for package in xterm addon-fit addon-unicode11; do
  cp "$xterm/$package/LICENSE" "$out/LICENSE-$package.txt"
done
cp "$(go env GOROOT)/LICENSE" "$out/LICENSE-Go.txt"
# Only publish files from this successful build.
rm -rf dist/frontend/web
mv "$out" dist/frontend/web
echo "Built dist/frontend/web"

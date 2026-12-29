#!/bin/sh
# Builds the six archives and SHA256SUMS.
#   asciiverse/build.sh dist
set -eu
mkdir -p "$1"
dist=$(cd "$1" && pwd)
cd "$(dirname "$0")/.."
id=drift
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
export CGO_ENABLED=0
version=${TAG:-$(git describe --tags --match "*-av.*" --always)}
commit=$(git rev-parse --short HEAD)
date=$(git log -1 --format=%cs)
# the libraries inside the program, with their licenses
licenses() {
  go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' . |
    sort -u | while read -r path version dir; do
      for file in "$dir"/LICENSE* "$dir"/COPYING*; do
        [ -f "$file" ] || continue
        printf '=== %s %s ===\n\n' "$path" "$version"
        cat "$file"
        echo
      done
    done
  # Debian's Go has no license file here; the release is built with one that does
  if [ -f "$(go env GOROOT)/LICENSE" ]; then
    printf '=== Go ===\n\n'
    cat "$(go env GOROOT)/LICENSE"
  fi
}
while read -r GOOS GOARCH target; do
  export GOOS GOARCH
  ext=
  [ "$GOOS" = windows ] && ext=.exe
  rm -rf "$stage/$target" && mkdir "$stage/$target"
  go build -trimpath -ldflags "-s -w -X main.version=$version -X main.commit=$commit -X main.date=$date" -o "$stage/$target/$id$ext" .
  cp LICENSE README.md PATCHES.md CHANGELOG.md "$stage/$target/"
  licenses > "$stage/$target/THIRD-PARTY-LICENSES.txt"
  if [ "$GOOS" = windows ]; then
    rm -f "$dist/$id-$target.zip"
    (cd "$stage/$target" && zip -q -r "$dist/$id-$target.zip" .)
  else
    tar -czf "$dist/$id-$target.tar.gz" -C "$stage/$target" .
  fi
done <<'TARGETS'
linux amd64 x86_64-unknown-linux-musl
linux arm64 aarch64-unknown-linux-musl
darwin amd64 x86_64-apple-darwin
darwin arm64 aarch64-apple-darwin
windows amd64 x86_64-pc-windows-msvc
windows arm64 aarch64-pc-windows-msvc
TARGETS
cd "$dist"
sha256sum "$id"-* > SHA256SUMS
cat SHA256SUMS

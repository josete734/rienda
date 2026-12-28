#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
arch="${1:-amd64}"
case "$arch" in amd64|arm64) ;; *) echo "Use amd64 or arm64" >&2; exit 2;; esac
version=$(awk -F '"' '/version[[:space:]]+=/ {print $2;exit}' config.go)
work=$(mktemp -d "$PWD/build-linux.XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/Rienda" dist
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/Rienda/rienda" .
cp LICENSE "$work/Rienda/"
cp assets/rienda.png "$work/Rienda/"
cp docs/linux.txt "$work/Rienda/README.txt"
COPYFILE_DISABLE=1 tar -czf "dist/Rienda-Linux-$arch.tar.gz" -C "$work" Rienda
if command -v dpkg-deb >/dev/null 2>&1; then
  root="$work/pkg"
  install -Dm755 "$work/Rienda/rienda" "$root/usr/bin/rienda"
  install -Dm644 assets/io.github.josete734.rienda.desktop "$root/usr/share/applications/io.github.josete734.rienda.desktop"
  install -Dm644 assets/rienda.png "$root/usr/share/icons/hicolor/512x512/apps/io.github.josete734.rienda.png"
  install -Dm644 LICENSE "$root/usr/share/doc/rienda/copyright"
  mkdir -p "$root/DEBIAN"
  cat > "$root/DEBIAN/control" <<CONTROL
Package: rienda
Version: $version
Architecture: $arch
Maintainer: Rienda <64042087+josete734@users.noreply.github.com>
Section: utils
Priority: optional
Depends: python3 (>= 3.9), libatspi2.0-0 | libatspi2.0-0t64, xdg-utils
Homepage: https://github.com/josete734/rienda
Description: Share a single application window with an MCP client
 Approve desktop actions for a fixed duration or until stopped, locally or from a paired phone.
CONTROL
  dpkg-deb --root-owner-group --build "$root" "dist/Rienda-Linux-$arch.deb"
fi

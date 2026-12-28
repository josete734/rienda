#!/bin/bash
# Builds a universal disk image. Local builds use an ad-hoc signature.
set -euo pipefail
cd "$(dirname "$0")/.."
work=$(mktemp -d "$PWD/build-macos.XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir -p dist "$work/image/Rienda.app/Contents/MacOS" "$work/image/Rienda.app/Contents/Resources"
app="$work/image/Rienda.app"
helpers="$app/Contents/Helpers"
mkdir -p "$helpers"
cp native/mac/Info.plist "$app/Contents/Info.plist"
cp assets/Rienda.icns "$app/Contents/Resources/Rienda.icns"
for target in arm64 amd64; do
  swift_arch="$target"
  if [[ "$target" == "amd64" ]]; then swift_arch=x86_64; fi
  CGO_ENABLED=0 GOOS=darwin GOARCH="$target" go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/core-$target" .
  CGO_ENABLED=0 GOOS=darwin GOARCH="$target" go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/rienda-tasks-$target" ./cmd/rienda-tasks
  CGO_ENABLED=0 GOOS=darwin GOARCH="$target" go test -c -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/suite-$target" .
  xcrun swiftc -O -module-name RiendaReport -swift-version 5 -parse-as-library \
    -target "$swift_arch-apple-macosx14.0" cmd/rienda-tasks/Report.swift -o "$work/report-$target"
  xcrun swiftc -O -module-name Rienda -swift-version 5 -parse-as-library \
    -target "$swift_arch-apple-macosx14.0" native/mac/*.swift -o "$work/app-$target"
done
lipo -create "$work/core-arm64" "$work/core-amd64" -output "$app/Contents/MacOS/rienda-core"
lipo -create "$work/app-arm64" "$work/app-amd64" -output "$app/Contents/MacOS/Rienda"
identity="${RIENDA_SIGN_IDENTITY:--}"
args=(--force --sign "$identity" --options runtime)
if [[ "$identity" == "-" ]]; then args+=(--timestamp=none); else args+=(--timestamp); fi
codesign "${args[@]}" --identifier io.github.josete734.rienda.core "$app/Contents/MacOS/rienda-core"
for tool in rienda-tasks report suite; do
  lipo -create "$work/$tool-arm64" "$work/$tool-amd64" -output "$helpers/$tool"
  codesign "${args[@]}" --identifier "io.github.josete734.rienda.$tool" "$helpers/$tool"
done
codesign "${args[@]}" "$app"
codesign --verify --strict --deep "$app"
plutil -lint "$app/Contents/Info.plist"
for arch in arm64 x86_64; do
  for tool in rienda-tasks report suite; do lipo "$helpers/$tool" -verify_arch "$arch"; done
  lipo "$app/Contents/MacOS/Rienda" -verify_arch "$arch"
  lipo "$app/Contents/MacOS/rienda-core" -verify_arch "$arch"
done
"$app/Contents/MacOS/rienda-core" --version
test "$("$helpers/rienda-tasks" --version)" = "Rienda Tasks $(/usr/libexec/PlistBuddy -c 'Print CFBundleShortVersionString' "$app/Contents/Info.plist")"
ln -s /Applications "$work/image/Applications"
out="$PWD/dist/Rienda-macOS-universal.dmg"
hdiutil create -quiet -ov -fs HFS+ -volname Rienda -srcfolder "$work/image" -format UDZO "$out"
if [[ "$identity" != "-" ]]; then
  codesign --force --timestamp --sign "$identity" "$out"
  codesign --verify --strict "$out"
fi
hdiutil verify -quiet "$out"
printf 'Built %s\n' "$out"

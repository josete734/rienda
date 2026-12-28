#!/bin/bash
# Optional user-local command, separate from the signed desktop application.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
[[ "$(uname -s)" == Darwin ]] || { echo "Rienda Tasks needs macOS 14+." >&2; exit 1; }
base="$HOME/.local"
dst="$base/libexec/rienda-tasks"
link="$base/bin/rienda-tasks"
data="$HOME/Library/Application Support/Rienda Tasks"
if [[ -L "$dst" || -L "$data" ]]; then echo "Refusing a linked task directory." >&2; exit 1; fi
if [[ -e "$link" || -L "$link" ]]; then
  [[ "$(readlink "$link")" == "$dst/rienda-tasks" ]] || { echo "Another rienda-tasks exists." >&2; exit 1; }
fi
if [[ -e "$dst" ]]; then
  [[ -f "$dst/.rienda-tasks" ]] || { echo "Unexpected installation directory." >&2; exit 1; }
  jobs=$("$dst/rienda-tasks" jobs)
  if grep -Eq '"state":"(running|queued|stopping)"' <<< "$jobs"; then echo "Wait for running jobs to finish." >&2; exit 1; fi
fi
mkdir -p "$base/bin" "$base/libexec" "$data"
[[ -e "$data/shortcuts.json" ]] || (set -C; printf '{}\n' > "$data/shortcuts.json")
stage=$(mktemp -d "$base/libexec/.rienda-tasks.XXXXXXXX")
trap 'rm -rf "$stage"' EXIT
mkdir -p "$stage/native/mac" "$stage/native/windows"
cp native/mac/Info.plist "$stage/native/mac/"
cp native/windows/rienda.manifest "$stage/native/windows/"
go build -trimpath -buildvcs=false -o "$stage/rienda-tasks" ./cmd/rienda-tasks
go test -c -trimpath -buildvcs=false -o "$stage/suite" .
xcrun swiftc -O -swift-version 5 -parse-as-library -target "$(uname -m)-apple-macosx14.0" cmd/rienda-tasks/Report.swift -o "$stage/report"
touch "$stage/.rienda-tasks"
(cd "$stage" && ./suite -test.count=1 -test.timeout=90s)
"$stage/rienda-tasks" list
if [[ -d "$dst" ]]; then
  previous="$stage.previous"
  mv "$dst" "$previous"
  if ! mv "$stage" "$dst"; then mv "$previous" "$dst"; exit 1; fi
  rm -rf "$previous"
else
  mv "$stage" "$dst"
fi
[[ -L "$link" ]] || ln -s "$dst/rienda-tasks" "$link"
printf 'Installed %s\n' "$link"

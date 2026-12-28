#!/bin/bash
# This smoke test is exclusively for the empty, ephemeral hosted runner.
# It never asks for Accessibility or opens another application.
set -euo pipefail
[[ "${GITHUB_ACTIONS:-false}" == true && "${RIENDA_RUNNER_ENVIRONMENT:-}" == github-hosted ]] || exit 2
mountpoint=$(mktemp -d)
pid=""
trap '
  if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi
  hdiutil detach "$mountpoint" -quiet || true
  rmdir "$mountpoint" || true
' EXIT
hdiutil attach -readonly -nobrowse -quiet -mountpoint "$mountpoint" dist/Rienda-macOS-universal.dmg
app="$mountpoint/Rienda.app"
codesign --verify --strict --deep "$app"
if [[ "${1:-}" = --release ]]; then
  # In the release workflow, verify the mounted signed package itself first.
  spctl --assess --type execute -v "$app"
fi
version=$(/usr/libexec/PlistBuddy -c 'Print CFBundleShortVersionString' "$app/Contents/Info.plist")
test "$("$app/Contents/MacOS/rienda-core" --version)" = "Rienda $version"
# Historical DMGs before 0.4.0 predate Tasks. Never skip a missing helper on a new build.
if [[ "${1:-}" != --release || ! "${RIENDA_RELEASE_TAG:-}" =~ ^v0\.[0-3]\.[0-9]+$ ]]; then
  for tool in rienda-tasks report suite; do
    for arch in arm64 x86_64; do lipo "$app/Contents/Helpers/$tool" -verify_arch "$arch"; done
    codesign --verify --strict "$app/Contents/Helpers/$tool"
  done
  python3 tests/tasks_smoke.py "$app/Contents/Helpers/rienda-tasks"
fi
xcrun swiftc -swift-version 5 -parse-as-library tests/WebPanel.swift -o dist/WebPanel
python3 tests/release_smoke.py "$app/Contents/MacOS/rienda-core"
dist/WebPanel "$app/Contents/MacOS/rienda-core"
"$app/Contents/MacOS/Rienda" &
pid=$!
local_curl=(curl --silent --noproxy '*' --max-time 2)
for _ in {1..30}; do
  if ! kill -0 "$pid" 2>/dev/null; then
    echo "Rienda exited before serving the panel" >&2
    exit 1
  fi
  if "${local_curl[@]}" --fail http://127.0.0.1:47821/ >/dev/null; then
    test "$("${local_curl[@]}" -o /dev/null -w '%{http_code}' -XPOST 'http://127.0.0.1:47822/mcp')" = 401
    test "$("${local_curl[@]}" -o /dev/null -w '%{http_code}' -XPOST -H 'Content-Type: application/json' 'http://127.0.0.1:47821/api/status')" = 401
    echo "Launched packaged app. Both unauthenticated requests were rejected."
    exit 0
  fi
  sleep 1
done
echo "Rienda host did not start" >&2
exit 1

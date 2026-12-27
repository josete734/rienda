#!/bin/bash
# This smoke test is exclusively for the empty, ephemeral hosted runner.
# It never asks for Accessibility or opens another application.
set -euo pipefail
[[ "${GITHUB_ACTIONS:-false}" == true && "${RIENDA_RUNNER_ENVIRONMENT:-}" == github-hosted ]] || exit 2
mountpoint=$(mktemp -d)
pid=""
cleanup(){
  if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi
  hdiutil detach "$mountpoint" -quiet || true
  rmdir "$mountpoint" || true
}
trap cleanup EXIT
hdiutil attach -readonly -nobrowse -quiet -mountpoint "$mountpoint" dist/Rienda-macOS-universal.dmg
app="$mountpoint/Rienda.app"
codesign --verify --strict --deep "$app"
if [[ -x dist/WebPanel ]]; then
  # In the release workflow, verify the mounted signed package itself first.
  spctl --assess --type execute -v "$app"
  python3 tests/release_smoke.py "$app/Contents/MacOS/rienda-core"
  dist/WebPanel "$app/Contents/MacOS/rienda-core"
fi
"$app/Contents/MacOS/Rienda" &
pid=$!
for i in {1..30}; do
  if curl --silent --fail http://127.0.0.1:47821/ >/dev/null; then
    test "$(curl -s -o /dev/null -w '%{http_code}' -XPOST 'http://127.0.0.1:47822/mcp')" = 401
    test "$(curl -s -o /dev/null -w '%{http_code}' -XPOST -H 'Content-Type: application/json' 'http://127.0.0.1:47821/api/status')" = 401
    echo "Launched packaged app. Both unauthenticated requests were rejected."
    exit 0
  fi
  sleep 1
done
echo "Rienda host did not start" >&2
exit 1

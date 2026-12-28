#!/bin/sh
# The same baseline runs locally and on each desktop CI runner.
set -eu
cd "$(dirname "$0")/.."
case "${1:-}" in
  ""|--audit) ;;
  *) echo "Usage: $0 [--audit]" >&2; exit 2 ;;
esac

unformatted=$(gofmt -l ./*.go scripts/*.go cmd/rienda-tasks/*.go)
if [ -n "$unformatted" ]; then
  printf 'Run gofmt on:\n%s\n' "$unformatted" >&2
  exit 1
fi
go vet ./...
# The standalone renderer has a build constraint and is outside ./...
go vet scripts/art.go
go test -count=1 -cover ./...
for file in ui/*.js; do node --check "$file"; done
node tests/strings.cjs
node tests/docs.cjs

if [ "${1:-}" = --audit ]; then
  shellcheck scripts/*.sh tests/*.sh
  actionlint
  # Include tests and build scripts, never local builds or downloaded releases.
  git ls-files -z -- '*.go' '*.py' '*.cs' '*.swift' '*.js' '*.cjs' '*.css' \
    '*.html' '*.sh' '*.ps1' '*.yml' | xargs -0 jscpd --min-lines 5 --min-tokens 50 --threshold 0
fi

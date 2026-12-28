#!/bin/bash

set -euo pipefail

d="$(cd "$(dirname "$0")" && pwd)"
readonly d

go_licenses() {
  go tool go-licenses "$@"
}

readonly -a ignore=(--ignore "github.com/berquerant/git-iter-go/")
readonly target='./cmd/git-iter'

report() {
  go_licenses report "$target" "${ignore[@]}" --template="${d}/../notice-template.md"
}

check() {
  go_licenses check "$target" "${ignore[@]}"
}

readonly cmd="${1:-}"
case "$cmd" in
  report) report ;;
  check) check ;;
  *)
    echo 'Available command: report,check'
    exit 1
    ;;
esac

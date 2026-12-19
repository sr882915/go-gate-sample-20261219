#!/usr/bin/env bash
# Run from a trusted working tree. CI uses a separate invocation of the base checker.
set -euo pipefail
umask 077
root=$(git rev-parse --show-toplevel)
cd "$root"
state="$(git rev-parse --absolute-git-dir)/go-qa-v8"
mkdir -p "$state"
mode=${1:-all}
case "$mode" in
  status)
    [[ -s "$state/latest" ]] || { echo 'UNVERIFIED: no local run' >&2; exit 1; }
    id=$(cat "$state/latest")
    [[ $id =~ ^[a-zA-Z0-9.-]+$ ]] || exit 1
    report="$state/$id/report.json"
    [[ -s "$report" ]] || { echo "UNVERIFIED: pending or interrupted. See $state/$id/run.log" >&2; exit 1; }
    ;;
  all|hook)
    base=${2:-$(git rev-parse HEAD)}
    [[ $base =~ ^[0-9a-f]{40}([0-9a-f]{24})?$ ]] || exit 1
    if [[ "$mode" == hook ]]; then
      id=$3
      [[ $id =~ ^[0-9a-f-]{36}$ && -d "$state/$id" ]] || exit 1
    else
      dir=$(mktemp -d "$state/manual.XXXXXXXX")
      id=${dir##*/}
      printf '%s\n' "$id" > "$dir/latest"
      mv "$dir/latest" "$state/latest"
    fi
    report="$state/$id/report.json"
    ;;
  *) echo 'Usage: bash .goqa/run.sh [all [base-commit-sha]|status]' >&2; exit 2 ;;
esac
bin=$(mktemp -d)
trap 'rm -rf -- "$bin"' EXIT
(cd "$bin"; GOENV=off GOFLAGS='' GOTOOLCHAIN=local GOWORK=off go build -o "$bin/check" "$root/.goqa/check.go")
if [[ "$mode" == status ]]; then
  "$bin/check" status "$report"
  [[ $(cat "$state/latest") == "$id" ]] || { echo 'Newer run exists' >&2; exit 1; }
  exit 0
fi
rc=0
"$bin/check" all "$base" > "$report.part" || rc=$?
mv "$report.part" "$report"
cat "$report"
exit "$rc"

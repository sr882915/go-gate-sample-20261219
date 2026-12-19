#!/usr/bin/env bash
# Run only on disposable CI runners with read-only checkout access.
set -euo pipefail
export LC_ALL=C GOFLAGS='' GOTOOLCHAIN=local
fail() { printf 'Verification failed. %s\n' "$*" >&2; exit 1; }
root=$(git rev-parse --show-toplevel)
cd "$root"
[[ ${GITHUB_SHA:-} =~ ^[0-9a-f]{40}$ && $(git rev-parse HEAD) == "$GITHUB_SHA" ]] || fail 'Unexpected checkout.'
git diff --exit-code --quiet HEAD -- || fail 'Dirty checkout.'
scratch=$(mktemp -d)
baseline="$scratch/base"
cleanup() {
  if [[ -e "$baseline/.git" ]]; then git -C "$root" worktree remove --force "$baseline" >/dev/null 2>&1 || true; fi
  rm -rf -- "$scratch"
}
trap cleanup EXIT
go version
# Run all tracked application modules. Keep events in temporary runner storage.
run_modules() {
  local tree=$1 mode=$2 mod dir rc count=0 json="$scratch/$2.jsonl"
  : > "$json"
  git -C "$tree" ls-files -z -- 'go.mod' '*/go.mod' > "$scratch/modules"
  while IFS= read -r -d '' mod; do
    case "/$mod" in */vendor/*|*/testdata/*) continue ;; esac
    [[ -f "$tree/$mod" && ! -L "$tree/$mod" ]] || fail 'Invalid module path.'
    dir=$(dirname -- "$tree/$mod")
    count=$((count+1))
    printf 'Running %s in %q\n' "$mode" "$mod"
    (
      cd "$dir"
      if [[ "$mode" == quality ]]; then
        go build ./...
        go vet ./...
        args=(-race)
      else
        args=(-run '^TestUserFlow[A-Z]')
      fi
      rc=0
      go test -count=1 -json "${args[@]}" ./... >> "$json" || rc=$?
      if (( rc != 0 )) && [[ "$mode" != red || "$rc" != 1 ]]; then
        jq -r 'select(.Action=="fail") | [.Package, .Test] | @tsv' "$json" >&2
        fail "Go test exited $rc in $mod."
      fi
      if (( rc == 1 )); then printf '%s\n' "$mod" >> "$scratch/red-exits"; fi
    )
  done < "$scratch/modules"
  (( count > 0 )) || fail 'No application modules found.'
  [[ -s "$json" ]] || fail 'Missing Go test events.'
  # Discard test output and retain only terminal events and test identifiers.
  jq -c 'select(.Action!="output" and .Action!="build-output") | {Action,Package,Test,FailedBuild}' "$json" > "$scratch/$mode.events"
  jq -es --arg mode "$mode" '
    def flow: (.Test // "" | test("^TestUserFlow[A-Z]")) ;
    all(.[]; .Action!="build-fail" and (.FailedBuild // "")=="" and
        (.Action!="skip" or (flow|not)) and
        (.Action!="fail" or ($mode=="red" and (.Test==null or flow)))) and
    (if $mode=="quality" then any(.[]; .Action=="pass" and .Test!=null) else true end)
  ' "$scratch/$mode.events" >/dev/null || fail "Skipped flow, failed build, missing tests or unexpected failure in $mode."
  for action in run pass fail; do
    jq -r --arg action "$action" 'select(.Action==$action and (.Test // "" | test("^TestUserFlow[A-Z][A-Za-z0-9_]*$"))) | [.Package,.Test] | @tsv' "$scratch/$mode.events" | sort -u > "$scratch/$mode.$action"
  done
  if [[ "$mode" != red ]]; then
    cmp -s "$scratch/$mode.run" "$scratch/$mode.pass" || fail "Incomplete user-flow results in $mode."
    if [[ "$mode" != base ]]; then
      [[ -s "$scratch/$mode.pass" ]] || fail 'No passing TestUserFlow case. Provide a genuine public-path test.'
    fi
  fi
  git -C "$tree" diff --quiet -- || fail "Tracked files modified during $mode."
}

case "${1:-}" in
  quality) run_modules "$root" quality ;;
  behavior)
    [[ ${BASE_SHA:-} =~ ^[0-9a-f]{40}$ ]] || fail 'Missing base commit.'
    git merge-base --is-ancestor "$BASE_SHA" "$GITHUB_SHA" || fail 'Invalid base revision.'
    git worktree add --quiet --detach "$baseline" "$BASE_SHA"
    run_modules "$baseline" base
    run_modules "$root" candidate
    comm -23 "$scratch/base.pass" "$scratch/candidate.pass" > "$scratch/lost"
    [[ ! -s "$scratch/lost" ]] || fail 'An existing user-flow test disappeared.'
    git diff --no-renames --name-only -z "$BASE_SHA" "$GITHUB_SHA" > "$scratch/changed"
    prod=0
    while IFS= read -r -d '' p; do
      case "$p" in *_test.go) ;; *.go) prod=1 ;; esac
    done < "$scratch/changed"
    if (( prod )); then
      comm -13 "$scratch/base.pass" "$scratch/candidate.pass" > "$scratch/new"
      [[ -s "$scratch/new" ]] || fail 'Production Go changes require a new passing TestUserFlow case.'
      git diff --no-renames --binary "$BASE_SHA" "$GITHUB_SHA" -- '*_test.go' > "$scratch/test.patch"
      [[ -s "$scratch/test.patch" ]] || fail 'No Go test change to replay.'
      git -C "$baseline" apply --index "$scratch/test.patch"
      run_modules "$baseline" red
      [[ -s "$scratch/red-exits" ]] || fail 'The new tests did not fail on the old implementation.'
      comm -12 "$scratch/red.fail" "$scratch/red.run" > "$scratch/ran-failed"
      comm -12 "$scratch/new" "$scratch/ran-failed" > "$scratch/proved"
      [[ -s "$scratch/proved" ]] || fail 'No new flow failed on the base and passed on the candidate.'
      comm -23 "$scratch/red.fail" "$scratch/proved" > "$scratch/unrelated"
      [[ ! -s "$scratch/unrelated" ]] || fail 'Unexpected prior flow failed during replay.'
      printf 'Failure on base and success on candidate confirmed for\n'
      cat "$scratch/proved"
    fi
    ;;
  *) fail 'Expected quality or behavior.' ;;
esac
[[ $(git rev-parse HEAD) == "$GITHUB_SHA" ]] || fail 'Checkout changed during verification.'
git diff --exit-code --quiet HEAD -- || fail 'CI changed the checked-out tree.'

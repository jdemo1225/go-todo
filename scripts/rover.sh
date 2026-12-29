#!/usr/bin/env bash
# The repo check tempo-rover runs, from the root of a worktree at the tested commit.
#
#   gate [args]  go build, go vet and go test; the default check
#   vet  [args]  go vet, which type-checks every package and its tests and runs none
#
# args narrow a check: packages, as ./<dir> or ./<dir>/... from the repo's root, and for
# gate also -run REGEXP. A package with no Go file is left out.
#
# No test reads a database today. One that imports controllers or routes will: controllers
# connects to MySQL as it loads (config.Database), and tempo-rover's `db` is a Postgres one.
#
# The checks need go, yet --describe gives no `requires`: tempo-rover looks for those tools on
# its own PATH, and tempo setup's, when Tempo.app starts it, lacks Homebrew's folder. A check
# gets the login shell's PATH, so need_go looks there and names a missing go.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

# Under tempo-rover's default -timeout of 15m, so go's own panic names the running tests.
test_timeout=10m

usage() {
  cat >&2 <<'USAGE'
usage: scripts/rover.sh gate [-run REGEXP] [./<dir> | ./<dir>/...]...
       scripts/rover.sh vet [./<dir> | ./<dir>/...]...
       scripts/rover.sh --list | --covers NAME | --describe
USAGE
  exit 2
}

# has_go PATTERN: whether a Go file is in the directory, or for dir/... at or below it
# outside the directories go skips.
has_go() {
  local dir=${1%/...}
  [ -d "$dir" ] || return 1
  if [ "$dir" = "$1" ]; then
    [ -n "$(find "$dir" -maxdepth 1 -type f -name '*.go')" ]
  else
    [ -n "$(find "$dir" -mindepth 1 -type d \( -name testdata -o -name '.*' -o -name '_*' \) -prune \
      -o -type f -name '*.go' -print)" ]
  fi
}

# parse NAME ARGS...: sets pkgs, the packages to check, and run, go test's -run flag if any.
pkgs=()
run=()
parse() {
  local name=$1 named=false
  shift
  while [ $# -gt 0 ]; do
    case $1 in
      -run)
        [ "$name" = gate ] && [ $# -ge 2 ] || usage
        run=(-run "$2")
        shift
        ;;
      ./.. | ./../* | */../* | */..) usage ;;
      . | ./*)
        named=true
        if has_go "$1"; then pkgs+=("$1"); else echo "rover.sh: no Go file in $1, left out" >&2; fi
        ;;
      *) usage ;;
    esac
    shift
  done
  if ! $named; then
    pkgs=(./...)
  elif [ ${#pkgs[@]} -eq 0 ]; then
    echo "rover.sh: no named package is at this commit, nothing to check" >&2
    exit 0
  fi
}

need_go() {
  command -v go >/dev/null && return
  echo "rover.sh: go is not on PATH: $PATH" >&2
  exit 1
}

[ $# -gt 0 ] || usage
case $1 in
  --list)
    printf '%s\n' gate vet
    ;;
  --covers)
    case ${2-} in
      gate) echo vet ;;
      vet) ;;
      *) usage ;;
    esac
    ;;
  --describe)
    cat <<'JSON'
{"contract": 1,
 "checks": [{"name": "gate", "default": true}, {"name": "vet", "analyze": true}],
 "harness": ["scripts/"],
 "carry": ["README.md"]}
JSON
    ;;
  gate)
    parse "$@"
    need_go
    json=()
    if [ "${CI:-}" = true ]; then json=(-json); fi
    # -o /dev/null: building one main package alone would leave its binary in the worktree.
    # No version stamp: it would run git, which the check does not otherwise need.
    go build -buildvcs=false -o /dev/null "${pkgs[@]}"
    go vet "${pkgs[@]}"
    go test ${json[@]+"${json[@]}"} -timeout "$test_timeout" ${run[@]+"${run[@]}"} "${pkgs[@]}"
    ;;
  vet)
    parse "$@"
    need_go
    go vet "${pkgs[@]}"
    ;;
  *)
    usage
    ;;
esac

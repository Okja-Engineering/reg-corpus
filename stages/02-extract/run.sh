#!/usr/bin/env bash
# Stage 02's extraction driver (R2a; ADR 0023, decision 4): one claude CLI
# call per unit of stages/02-extract/units.yaml, then regcorpus extract
# --stage, and on a refused output or a failed call one repair call; never
# more.
#
# Usage: stages/02-extract/run.sh [unit ...]
# The units are regcorpus extract --pending's: with no unit, every unit of
# units.yaml with no line in stages/02-extract/extracted.yaml, in
# units.yaml's order. Run on the owner's machine, on the extraction branch,
# once stage 02's preconditions hold (CONTRACT.md): ./regcorpus built (make
# build), units.yaml and the prompt approved, the golden records committed
# and copied into staging/.
#
# Each call runs in a fresh, empty temporary directory, with no tools, no
# CLAUDE.md, settings, skills, plugins, hooks or MCP, nothing persisted, and
# an environment of PATH, HOME, USER, LOGNAME, TMPDIR, LANG,
# ANTHROPIC_API_KEY (when set) and DISABLE_AUTOUPDATER=1 only; its stdin is
# `regcorpus extract --input <unit>`, its system prompt
# prompts/extract-v1.md, its output checked against output.schema.json. A
# call's process group gets TERM after CALL_TIMEOUT seconds (default 1800)
# or when run.sh is stopped, and KILL if any of it is left 5 seconds later.
# CLAUDE_BIN names the CLI
# (default: claude); the tests set a fake.
#
# The run's state is checked before every call (extract --pending), and a
# state --stage refuses (exit 3) stops the run with --stage's reason, which
# names no proposal; so does a CLI that exits non-zero with no result.
# Otherwise it prints totals only: units run and units staged, the records
# staged in all only once every unit has a line, and the IDs of units that
# failed twice (from units.yaml, not from a model), each with why its second
# attempt failed: the call's fixed reason (--stage's exit 4), or only that
# its output was refused (exit 1); never a record ID, a per-unit count, a
# problem, an unplaced code or a field: until the blind phase ends, no
# surface shows what a proposal holds (stage 03). The temporary
# directories, with the raw outputs, are removed. Exits 0 when every unit
# run was staged, 1 when one failed twice, 2 when a tool or the run's state
# stopped it.
set -eEuo pipefail
trap 'exit 2' ERR

repo=$(cd "$(dirname "$0")/../.." && pwd)
cd "$repo"
claude_bin=${CLAUDE_BIN:-claude}
model=claude-opus-5-5
prompt=$repo/prompts/extract-v1.md
timeout=${CALL_TIMEOUT:-1800}

stop() { # MESSAGE: print it and exit 2
  echo "run.sh: $*; nothing more is run" >&2
  exit 2
}

[ -x ./regcorpus ] || stop "no ./regcorpus (make build)"
[ -f stages/02-extract/output.schema.json ] || stop "no stages/02-extract/output.schema.json"
schema=$(cat stages/02-extract/output.schema.json)
command -v "$claude_bin" >/dev/null 2>&1 || stop "no claude CLI ($claude_bin)"
nested=(PATH="$PATH" HOME="$HOME" DISABLE_AUTOUPDATER=1)
for v in USER LOGNAME TMPDIR LANG ANTHROPIC_API_KEY; do
  if [ -n "${!v-}" ]; then nested+=("$v=${!v}"); fi
done
cli=$(env -i "${nested[@]}" "$claude_bin" --version) || stop "claude --version failed"

sha256() { # FILE: its sha256
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1
}

grace=5 # seconds a process group has, after TERM, before KILL
end() { # PGID: TERM the process group; KILL whatever of it is left after $grace seconds
  kill -TERM -- "-$1" 2>/dev/null || return 0
  local i=0
  while [ "$i" -lt $((grace * 10)) ] && kill -0 -- "-$1" 2>/dev/null; do
    sleep 0.1
    i=$((i + 1))
  done
  kill -KILL -- "-$1" 2>/dev/null || true
}

tmp="" pid="" watch=""
cleanup() { # end a running call's process group, then remove its directory
  if [ -n "$pid" ]; then end "$pid"; wait "$pid" 2>/dev/null || true; fi
  if [ -n "$watch" ]; then end "$watch"; wait "$watch" 2>/dev/null || true; fi
  if [ -n "$tmp" ]; then rm -rf "$tmp"; fi
}
trap cleanup EXIT
trap 'exit 2' TERM INT HUP

call() { # N: attempt N's call in $tmp, message input-N.txt, result out-N.json; the CLI's exit code
  # Its stderr stays in $tmp too: what the CLI says may quote the model's output.
  # Each job gets its own process group (set -m), so a kill reaches the CLI's children.
  set -m
  ( cd "$tmp" && exec env -i "${nested[@]}" "$claude_bin" -p \
      --model "$model" --effort high \
      --safe-mode --tools "" --strict-mcp-config --no-session-persistence \
      --system-prompt-file "$prompt" \
      --output-format json --json-schema "$schema" \
      < "input-$1.txt" > "out-$1.json" 2> "err-$1.txt" ) &
  pid=$!
  ( sleep "$timeout" && : > "$tmp/timed-out" && end "$pid" ) 2>/dev/null &
  watch=$!
  set +m
  local rc=0
  wait "$pid" 2>/dev/null || rc=$?
  pid=""
  end "$watch"
  wait "$watch" 2>/dev/null || true
  watch=""
  return "$rc"
}

attempt() { # UNIT N HASHES: call N, then --stage attempt N; --stage's exit code, its stderr in $tmp/problems-N.txt
  local rc=0
  call "$2" || rc=$?
  if [ "$rc" != 0 ] && [ ! -s "$tmp/out-$2.json" ]; then
    if [ -e "$tmp/timed-out" ]; then stop "the claude CLI timed out after $timeout s on unit $1 (attempt $2)"; fi
    stop "the claude CLI exited $rc with no result on unit $1 (attempt $2): a refused flag, or a call that failed"
  fi
  ./regcorpus extract --stage "$1" --attempt "$2" --inputs "$3" \
    --model "$model" --cli "$cli" --from "$tmp/out-$2.json" > /dev/null 2> "$tmp/problems-$2.txt"
}

units=$(./regcorpus extract --pending --model "$model" "$@") || stop "regcorpus extract --pending stopped (exit $?)"
ran=0 staged=0 failed="" why=""
for unit in $units; do # unit IDs hold no white space
  ./regcorpus extract --pending --model "$model" "$unit" > /dev/null ||
    stop "regcorpus extract --pending stopped (exit $?) before unit $unit"
  ran=$((ran + 1))
  tmp=$(mktemp -d)
  ./regcorpus extract --input "$unit" > "$tmp/input-1.txt" ||
    stop "regcorpus extract --input stopped (exit $?) on unit $unit"
  h1=$(sha256 "$tmp/input-1.txt")
  rc=0 n=1
  attempt "$unit" 1 "$h1" || rc=$?
  if [ "$rc" = 1 ] || [ "$rc" = 4 ]; then
    n=2
    { cat "$tmp/input-1.txt"
      printf '\n# Your previous output\n'
      cat "$tmp/out-1.json"
      printf '\n# Problems\n'
      cat "$tmp/problems-1.txt"
    } > "$tmp/input-2.txt"
    rc=0
    attempt "$unit" 2 "$h1,$(sha256 "$tmp/input-2.txt")" || rc=$?
  fi
  case "$rc" in
    0) staged=$((staged + 1)) ;;
    1) failed="$failed $unit" # the problems count the unit's records: never shown
       why="$why$unit: its output failed --stage's checks (the problems aren't shown)"$'\n' ;;
    4) failed="$failed $unit" # the call's one fixed line, by --stage's rule
       why="$why$unit: $(cat "$tmp/problems-$n.txt")"$'\n' ;;
    3) cat "$tmp/problems-$n.txt" >&2 # the run's state: value-free, by --stage's rule
       stop "regcorpus extract --stage refused the run's state on unit $unit" ;;
    *) stop "regcorpus extract --stage stopped (exit $rc) on unit $unit" ;;
  esac
  rm -rf "$tmp"
  tmp=""
done

total=$(./regcorpus extract --total) || stop "regcorpus extract --total stopped (exit $?)"
if [ -n "$total" ]; then
  echo "units run: $ran; units staged: $staged; records staged in all: $total"
else
  echo "units run: $ran; units staged: $staged"
fi
if [ -n "$failed" ]; then
  echo "units that failed twice:$failed"
  printf '%s' "$why"
  exit 1
fi

#!/usr/bin/env bash
# Stage 02's extraction driver (R2a; ADR 0023, decision 4): one claude CLI
# call per unit of stages/02-extract/units.yaml, then regcorpus extract
# --stage, and on a refusal one repair call; never more.
#
# Usage: stages/02-extract/run.sh [unit ...]
# With no unit, every unit of units.yaml with no line in
# stages/02-extract/extracted.yaml, in units.yaml's order. Run on the owner's
# machine, on the extraction branch, once stage 02's preconditions hold
# (CONTRACT.md): ./regcorpus built (make build), units.yaml and the prompt
# approved, the golden records committed and copied into staging/.
#
# Each call runs in a fresh, empty temporary directory, with no tools, no
# CLAUDE.md, settings, skills, plugins, hooks or MCP, nothing persisted;
# its stdin is `regcorpus extract --input <unit>`, its system prompt
# prompts/extract-v1.md, its output checked against output.schema.json.
# CLAUDE_BIN names the CLI (default: claude); the tests set a fake.
#
# It prints totals only: units run, units staged, records staged, and the
# IDs of units that failed twice (from units.yaml, not from a model), never
# a record ID, a per-unit count, an unplaced code or a field: until the
# blind phase ends, no surface shows what a proposal holds (stage 03). The
# temporary directories, with the raw outputs, are removed. Exits 0 when
# every unit was staged, 1 when one failed twice, 2 when a tool stopped.
set -euo pipefail

repo=$(cd "$(dirname "$0")/../.." && pwd)
cd "$repo"
claude_bin=${CLAUDE_BIN:-claude}
model=claude-opus-5-5
prompt=$repo/prompts/extract-v1.md
manifest=stages/02-extract/extracted.yaml
[ -x ./regcorpus ] || { echo "run.sh: no ./regcorpus; run make build first" >&2; exit 2; }
schema=$(cat stages/02-extract/output.schema.json)
cli=$("$claude_bin" --version)

sha256() { # FILE: its sha256
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1
}

if [ $# = 0 ]; then
  lined=" "
  [ -f "$manifest" ] && lined=" $(sed -n 's/^- unit: //p' "$manifest" | tr '\n' ' ')"
  units=()
  for u in $(sed -n 's/^- unit: //p' stages/02-extract/units.yaml); do
    case "$lined" in *" $u "*) ;; *) units+=("$u") ;; esac
  done
  set -- ${units[@]+"${units[@]}"}
fi

call() { # DIR N: attempt N's call, its message input-N.txt, its result out-N.json
  # Its stderr stays in DIR too: what the CLI says may quote the model's output.
  ( cd "$1" && env -u CLAUDECODE "$claude_bin" -p \
      --model "$model" --effort high \
      --safe-mode --tools "" --strict-mcp-config --no-session-persistence \
      --system-prompt-file "$prompt" \
      --output-format json --json-schema "$schema" \
      < "input-$2.txt" > "out-$2.json" 2> "err-$2.txt" ) || true # a failed call is a refused attempt
}

stage() { # UNIT DIR N HASHES: --stage attempt N; its count on stdout, problems in DIR
  ./regcorpus extract --stage "$1" --attempt "$3" --inputs "$4" \
    --model "$model" --cli "$cli" --from "$2/out-$3.json" 2> "$2/problems-$3.txt"
}

ran=0 staged=0 records=0 failed=""
tmp=""
trap '[ -z "$tmp" ] || rm -rf "$tmp"' EXIT
for unit in "$@"; do
  ran=$((ran + 1))
  tmp=$(mktemp -d)
  ./regcorpus extract --input "$unit" > "$tmp/input-1.txt" ||
    { echo "run.sh: regcorpus extract --input refused unit $unit; nothing more is run" >&2; exit 2; }
  call "$tmp" 1
  h1=$(sha256 "$tmp/input-1.txt")
  rc=0
  out=$(stage "$unit" "$tmp" 1 "$h1") || rc=$?
  if [ "$rc" = 1 ]; then
    { cat "$tmp/input-1.txt"
      printf '\n# Your previous output\n'
      cat "$tmp/out-1.json"
      printf '\n# Problems\n'
      cat "$tmp/problems-1.txt"
    } > "$tmp/input-2.txt"
    call "$tmp" 2
    rc=0
    out=$(stage "$unit" "$tmp" 2 "$h1,$(sha256 "$tmp/input-2.txt")") || rc=$?
  fi
  case "$rc" in
    0) staged=$((staged + 1)); records=$((records + $(echo "$out" | cut -d' ' -f2))) ;;
    1) failed="$failed $unit" ;;
    *) echo "run.sh: regcorpus extract --stage stopped (exit $rc) on unit $unit; nothing more is run" >&2; exit 2 ;;
  esac
  rm -rf "$tmp"
  tmp=""
done

echo "units run: $ran; units staged: $staged; records staged: $records"
if [ -n "$failed" ]; then
  echo "units that failed twice:$failed"
  exit 1
fi

#!/bin/sh
set -eu
cd "$(dirname "$0")"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for case in Legacy LegacyNTFS NoCommit Witness; do
  expected=Safe
  if [ "$case" = Witness ]; then expected=NoSuccess; fi
  if java -cp "${TLA2TOOLS_JAR:-$HOME/.local/share/codex-verification/tla2tools.jar}" tlc2.TLC -workers 1 -metadir "$tmp/$case" -noGenerateSpecTE -config "$case.cfg" Crash > "$tmp/$case.log" 2>&1; then
    echo "Unexpected pass $case"
    exit 1
  fi
  grep -q "Invariant $expected is violated" "$tmp/$case.log" || { tail -25 "$tmp/$case.log";exit 1; }
  echo "$case expected counterexample"
  tail -16 "$tmp/$case.log" | grep -E 'disk =|mode =|pc =|fs ='
done

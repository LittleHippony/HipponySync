#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
sh verification/controls.sh
python3 "$HOME/.codex/skills/formal-verification/scripts/verify.py" --model verification/Crash.tla --test 'go test -race -count=1 -v ./...' --test 'go vet ./...'

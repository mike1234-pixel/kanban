#!/bin/sh
# PostToolUse hook: after Claude edits a .go file, run go vet on the backend.
# Claude Code sends the details of the tool call as JSON on stdin.
file=$(python3 -c 'import json, sys; print(json.load(sys.stdin).get("tool_input", {}).get("file_path", ""))')

case "$file" in
  *.go) ;;
  *) exit 0 ;;   # not a Go file: nothing to check
esac

cd "$CLAUDE_PROJECT_DIR/backend" || exit 0
if ! out=$(go vet ./... 2>&1); then
  echo "go vet found problems:" >&2
  echo "$out" >&2
  exit 2   # exit code 2: Claude Code shows this output to Claude
fi

#!/usr/bin/env bash
set -e

# Ensure docs are updated when code changes.
staged=$(git diff --cached --name-only)
code_changed=$(echo "$staged" | grep -E '\.(go|md)$' | grep -v 'PLAN.md\|TASKS.md\|AGENTS.md' || true)
docs_changed=$(echo "$staged" | grep -E 'PLAN.md|TASKS.md' || true)

if [ -n "$code_changed" ] && [ -z "$docs_changed" ]; then
  echo "ERROR: Code changed but PLAN.md/TASKS.md not updated. Update checkboxes before committing."
  exit 1
fi

# TDD proxy: if Go code changed, a test file must also be staged.
go_changed=$(echo "$staged" | grep -E '\.go$' | grep -v '_test\.go$' || true)
test_changed=$(echo "$staged" | grep -E '_test\.go$' || true)
if [ -n "$go_changed" ] && [ -z "$test_changed" ]; then
  echo "ERROR: Go code changed without a corresponding _test.go change (TDD)."
  exit 1
fi

# Run tests and vet.
go test ./... >/tmp/opencode/precommit-test.log 2>&1 || { cat /tmp/opencode/precommit-test.log; exit 1; }
go vet ./... >/tmp/opencode/precommit-vet.log 2>&1 || { cat /tmp/opencode/precommit-vet.log; exit 1; }

echo "Pre-commit checks passed."
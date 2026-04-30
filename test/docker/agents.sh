#!/usr/bin/env bash
set -euo pipefail

PASSED=0
FAILED=0

# --- Assertion helpers ---

assert_eq() {
  local expected="$1" actual="$2" label="$3"
  if [ "$expected" = "$actual" ]; then
    echo "PASS: $label"
    PASSED=$((PASSED + 1))
  else
    echo "FAIL: $label (expected '$expected', got '$actual')"
    FAILED=$((FAILED + 1))
  fi
}

assert_contains() {
  local haystack="$1" needle="$2" label="$3"
  if echo "$haystack" | grep -qF "$needle"; then
    echo "PASS: $label"
    PASSED=$((PASSED + 1))
  else
    echo "FAIL: $label (expected to contain '$needle')"
    FAILED=$((FAILED + 1))
  fi
}

assert_not_contains() {
  local haystack="$1" needle="$2" label="$3"
  if ! echo "$haystack" | grep -qF "$needle"; then
    echo "PASS: $label"
    PASSED=$((PASSED + 1))
  else
    echo "FAIL: $label (should not contain '$needle')"
    FAILED=$((FAILED + 1))
  fi
}

assert_file_exists() {
  local path="$1" label="$2"
  if [ -f "$path" ]; then
    echo "PASS: $label"
    PASSED=$((PASSED + 1))
  else
    echo "FAIL: $label (file not found: $path)"
    FAILED=$((FAILED + 1))
  fi
}

assert_file_not_exists() {
  local path="$1" label="$2"
  if [ ! -f "$path" ]; then
    echo "PASS: $label"
    PASSED=$((PASSED + 1))
  else
    echo "FAIL: $label (file should not exist: $path)"
    FAILED=$((FAILED + 1))
  fi
}

# --- Setup ---

echo "=== Agent Install/Uninstall Phase ==="

# Use a temp directory as HOME so agent config dirs don't exist yet
export HOME=/tmp/fakehome
rm -rf "$HOME"

# Point all agent files at paths under our fake HOME
export CLAUDE_FILE="$HOME/.claude/CLAUDE.md"
export CODEX_FILE="$HOME/.codex/AGENTS.md"
export GEMINI_FILE="$HOME/.gemini/GEMINI.md"
export OPENCODE_FILE="$HOME/.config/opencode/AGENTS.md"

cd /src

# -----------------------------------------------
# Test 1: Fresh install into empty directories
# -----------------------------------------------

echo ""
echo "--- Test 1: Fresh install ---"

# Create the agent config directories (install skips missing dirs unless env override)
mkdir -p "$(dirname "$CLAUDE_FILE")"
mkdir -p "$(dirname "$CODEX_FILE")"
mkdir -p "$(dirname "$GEMINI_FILE")"
mkdir -p "$(dirname "$OPENCODE_FILE")"

OUTPUT=$(make install-agents 2>&1)

assert_contains "$OUTPUT" "Claude Code: installed" "fresh install: Claude Code installed"
assert_contains "$OUTPUT" "Codex: installed" "fresh install: Codex installed"
assert_contains "$OUTPUT" "Gemini: installed" "fresh install: Gemini installed"
assert_contains "$OUTPUT" "OpenCode: installed" "fresh install: OpenCode installed"

# Verify files were created with the msgbus block
assert_file_exists "$CLAUDE_FILE" "fresh install: Claude file created"
assert_contains "$(cat "$CLAUDE_FILE")" "<!-- msgbus:begin -->" "fresh install: Claude file has begin marker"
assert_contains "$(cat "$CLAUDE_FILE")" "<!-- msgbus:end -->" "fresh install: Claude file has end marker"
assert_contains "$(cat "$CLAUDE_FILE")" "msgbus open" "fresh install: Claude file has usage instructions"

# -----------------------------------------------
# Test 2: Idempotency — re-run should skip
# -----------------------------------------------

echo ""
echo "--- Test 2: Idempotent re-install ---"

OUTPUT=$(make install-agents 2>&1)

assert_contains "$OUTPUT" "Claude Code: skipped (already installed)" "idempotent: Claude Code skipped"
assert_contains "$OUTPUT" "Codex: skipped (already installed)" "idempotent: Codex skipped"
assert_contains "$OUTPUT" "Gemini: skipped (already installed)" "idempotent: Gemini skipped"
assert_contains "$OUTPUT" "OpenCode: skipped (already installed)" "idempotent: OpenCode skipped"

# Verify the block appears only once (not duplicated)
COUNT=$(grep -c '<!-- msgbus:begin -->' "$CLAUDE_FILE")
assert_eq "1" "$COUNT" "idempotent: block not duplicated in Claude file"

# -----------------------------------------------
# Test 3: Install preserves existing file content
# -----------------------------------------------

echo ""
echo "--- Test 3: Preserves existing content ---"

# Reset and add pre-existing content
rm -rf "$HOME"
mkdir -p "$(dirname "$CLAUDE_FILE")"
echo "# My existing config" > "$CLAUDE_FILE"
echo "Some important settings" >> "$CLAUDE_FILE"

# Also create the other dirs
mkdir -p "$(dirname "$CODEX_FILE")"
mkdir -p "$(dirname "$GEMINI_FILE")"
mkdir -p "$(dirname "$OPENCODE_FILE")"

make install-agents >/dev/null 2>&1

CONTENT=$(cat "$CLAUDE_FILE")
assert_contains "$CONTENT" "# My existing config" "preserve: original content kept"
assert_contains "$CONTENT" "Some important settings" "preserve: original settings kept"
assert_contains "$CONTENT" "<!-- msgbus:begin -->" "preserve: msgbus block appended"

# -----------------------------------------------
# Test 4: Uninstall removes only the msgbus block
# -----------------------------------------------

echo ""
echo "--- Test 4: Uninstall ---"

OUTPUT=$(make uninstall-agents 2>&1)

assert_contains "$OUTPUT" "Claude Code: removed" "uninstall: Claude Code removed"
assert_contains "$OUTPUT" "Codex: removed" "uninstall: Codex removed"
assert_contains "$OUTPUT" "Gemini: removed" "uninstall: Gemini removed"
assert_contains "$OUTPUT" "OpenCode: removed" "uninstall: OpenCode removed"

# Verify the msgbus block is gone
CONTENT=$(cat "$CLAUDE_FILE")
assert_not_contains "$CONTENT" "<!-- msgbus:begin -->" "uninstall: begin marker removed"
assert_not_contains "$CONTENT" "<!-- msgbus:end -->" "uninstall: end marker removed"
assert_not_contains "$CONTENT" "msgbus open" "uninstall: instructions removed"

# Verify pre-existing content survived
assert_contains "$CONTENT" "# My existing config" "uninstall: original content preserved"
assert_contains "$CONTENT" "Some important settings" "uninstall: original settings preserved"

# -----------------------------------------------
# Test 5: Uninstall is idempotent
# -----------------------------------------------

echo ""
echo "--- Test 5: Idempotent uninstall ---"

OUTPUT=$(make uninstall-agents 2>&1)

assert_contains "$OUTPUT" "Claude Code: not found" "uninstall idempotent: Claude Code not found"
assert_contains "$OUTPUT" "Codex: not found" "uninstall idempotent: Codex not found"

# -----------------------------------------------
# Test 6: Missing directories are skipped
# -----------------------------------------------

echo ""
echo "--- Test 6: Missing directories skipped ---"

rm -rf "$HOME"
# Don't create any dirs — but we're using env overrides, so the Makefile
# skips the directory check. Unset the env vars and use make vars instead.
unset CLAUDE_FILE CODEX_FILE GEMINI_FILE OPENCODE_FILE

# With default paths under a nonexistent HOME, all should skip
OUTPUT=$(make install-agents HOME="$HOME" 2>&1)

assert_contains "$OUTPUT" "Claude Code: skipped (directory not found)" "missing dir: Claude Code skipped"
assert_contains "$OUTPUT" "Codex: skipped (directory not found)" "missing dir: Codex skipped"
assert_contains "$OUTPUT" "Gemini: skipped (directory not found)" "missing dir: Gemini skipped"
assert_contains "$OUTPUT" "OpenCode: skipped (directory not found)" "missing dir: OpenCode skipped"

# --- Summary ---
echo ""
echo "$PASSED passed, $FAILED failed"

if [ "$FAILED" -gt 0 ]; then
  exit 1
fi

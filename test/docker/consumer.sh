#!/usr/bin/env bash
set -euo pipefail

PASSED=0
FAILED=0
LAST_EXIT=0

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
    echo "FAIL: $label (expected to contain '$needle', got '$haystack')"
    FAILED=$((FAILED + 1))
  fi
}

assert_match() {
  local pattern="$1" string="$2" label="$3"
  if echo "$string" | grep -qE "$pattern"; then
    echo "PASS: $label"
    PASSED=$((PASSED + 1))
  else
    echo "FAIL: $label (expected to match '$pattern', got '$string')"
    FAILED=$((FAILED + 1))
  fi
}

assert_empty() {
  local string="$1" label="$2"
  if [ -z "$string" ]; then
    echo "PASS: $label"
    PASSED=$((PASSED + 1))
  else
    echo "FAIL: $label (expected empty, got '$string')"
    FAILED=$((FAILED + 1))
  fi
}

assert_exit() {
  local expected="$1" label="$2"
  local actual="$LAST_EXIT"
  if [ "$expected" = "$actual" ]; then
    echo "PASS: $label"
    PASSED=$((PASSED + 1))
  else
    echo "FAIL: $label (expected exit $expected, got $actual)"
    FAILED=$((FAILED + 1))
  fi
}

# --- Tests ---

echo "=== Consumer Phase ==="

# Read channel ID from coordination volume
CHANNEL_ID=$(cat /coord/channel-id)
echo "Using channel: $CHANNEL_ID"

# Read latest message
STDOUT=$(msgbus read "$CHANNEL_ID")
assert_eq "msg-three" "$STDOUT" "read: returns latest message"

# Log all messages
LOG_OUTPUT=$(msgbus log "$CHANNEL_ID")
LINE_COUNT=$(echo "$LOG_OUTPUT" | wc -l | tr -d ' ')
assert_eq "3" "$LINE_COUNT" "log: exactly 3 lines"

# Verify each line matches timestamp format [YYYY-MM-DD HH:MM:SS] <message>
LINE1=$(echo "$LOG_OUTPUT" | sed -n '1p')
LINE2=$(echo "$LOG_OUTPUT" | sed -n '2p')
LINE3=$(echo "$LOG_OUTPUT" | sed -n '3p')

assert_match '^\[[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}\] ' "$LINE1" "log line 1: timestamp format"
assert_match '^\[[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}\] ' "$LINE2" "log line 2: timestamp format"
assert_match '^\[[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}\] ' "$LINE3" "log line 3: timestamp format"

# Verify message order
assert_contains "$LINE1" "msg-one" "log line 1: contains msg-one"
assert_contains "$LINE2" "msg-two" "log line 2: contains msg-two"
assert_contains "$LINE3" "msg-three" "log line 3: contains msg-three"

# Close channel
STDOUT=$(msgbus close "$CHANNEL_ID")
assert_empty "$STDOUT" "close: silent stdout"

# Verify post-close send fails
set +e
STDERR=$(msgbus send "$CHANNEL_ID" "after-close" 2>&1 1>/dev/null)
LAST_EXIT=$?
set -e

assert_exit "1" "post-close send: non-zero exit"
assert_contains "$STDERR" "does not exist" "post-close send: stderr contains 'does not exist'"

# --- Summary ---
echo ""
echo "$PASSED passed, $FAILED failed"

if [ "$FAILED" -gt 0 ]; then
  exit 1
fi

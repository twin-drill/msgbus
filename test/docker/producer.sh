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

echo "=== Producer Phase ==="

# Open a channel
CHANNEL_ID=$(msgbus open)
assert_match '^[a-f0-9]{8}$' "$CHANNEL_ID" "open: channel ID is 8-char lowercase hex"

# Write channel ID to coordination volume
echo "$CHANNEL_ID" > /coord/channel-id

# Send three messages, verifying each is silent on stdout
STDOUT=$(msgbus send "$CHANNEL_ID" "msg-one")
assert_empty "$STDOUT" "send msg-one: silent stdout"

STDOUT=$(msgbus send "$CHANNEL_ID" "msg-two")
assert_empty "$STDOUT" "send msg-two: silent stdout"

STDOUT=$(msgbus send "$CHANNEL_ID" "msg-three")
assert_empty "$STDOUT" "send msg-three: silent stdout"

# --- Summary ---
echo ""
echo "$PASSED passed, $FAILED failed"

if [ "$FAILED" -gt 0 ]; then
  exit 1
fi

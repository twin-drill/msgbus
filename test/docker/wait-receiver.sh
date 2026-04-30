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

echo "=== Wait Receiver ==="

# Wait for the sender to set up the channel
echo "Waiting for channel to be ready..."
while [ ! -f /coord/channel-ready ]; do
  sleep 0.1
done

CHANNEL_ID=$(cat /coord/channel-id)
echo "Using channel: $CHANNEL_ID"

# -----------------------------------------------
# Test 1: wait receives a live message (not pre-existing)
# -----------------------------------------------

echo ""
echo "--- Test 1: Wait receives live message ---"

# Signal that we are about to start waiting
touch /coord/receiver-waiting

# Run wait — the sender will send "live-message" after seeing our signal
STDOUT=$(msgbus wait "$CHANNEL_ID" --timeout 10s)

assert_eq "live-message" "$STDOUT" "wait: received live message (not pre-existing)"

# -----------------------------------------------
# Test 2: wait with timeout expires
# -----------------------------------------------

echo ""
echo "--- Test 2: Wait timeout ---"

# Open a fresh channel with no new messages coming
TIMEOUT_CH=$(msgbus open)

set +e
STDERR=$(msgbus wait "$TIMEOUT_CH" --timeout 1s 2>&1 1>/dev/null)
EXIT_CODE=$?
set -e

assert_eq "1" "$EXIT_CODE" "wait timeout: exits non-zero"
assert_contains "$STDERR" "timed out" "wait timeout: stderr contains 'timed out'"

msgbus close "$TIMEOUT_CH"

# -----------------------------------------------
# Test 3: wait on nonexistent channel
# -----------------------------------------------

echo ""
echo "--- Test 3: Wait on nonexistent channel ---"

set +e
STDERR=$(msgbus wait "deadbeef" --timeout 1s 2>&1 1>/dev/null)
EXIT_CODE=$?
set -e

assert_eq "1" "$EXIT_CODE" "wait nonexistent: exits non-zero"
assert_contains "$STDERR" "does not exist" "wait nonexistent: stderr contains 'does not exist'"

# -----------------------------------------------
# Test 4: wait with invalid timeout
# -----------------------------------------------

echo ""
echo "--- Test 4: Invalid timeout ---"

set +e
STDERR=$(msgbus wait "$CHANNEL_ID" --timeout "not-a-duration" 2>&1 1>/dev/null)
EXIT_CODE=$?
set -e

assert_eq "1" "$EXIT_CODE" "wait invalid timeout: exits non-zero"
assert_contains "$STDERR" "invalid timeout" "wait invalid timeout: stderr contains 'invalid timeout'"

# -----------------------------------------------
# Test 5: Wait with tolerance catches recent message
# -----------------------------------------------

echo ""
echo "--- Test 5: Wait with tolerance catches recent message ---"

TOL_CH=$(msgbus open)
msgbus send "$TOL_CH" "tolerance-hit-msg"

# Sleep briefly so the message has a past timestamp
sleep 0.2

STDOUT=$(msgbus wait "$TOL_CH" --tolerance 5s --timeout 2s)
EXIT_CODE=$?

assert_eq "0" "$EXIT_CODE" "wait tolerance hit: exits zero"
assert_eq "tolerance-hit-msg" "$STDOUT" "wait tolerance hit: returns the recent message"

msgbus close "$TOL_CH"

# -----------------------------------------------
# Test 6: Wait with expired tolerance enters poll loop
# -----------------------------------------------

echo ""
echo "--- Test 6: Wait with expired tolerance enters poll loop ---"

TOL_CH2=$(msgbus open)
msgbus send "$TOL_CH2" "old-tolerance-msg"

# Sleep beyond the tolerance window
sleep 2

set +e
STDERR=$(msgbus wait "$TOL_CH2" --tolerance 500ms --timeout 1s 2>&1 1>/dev/null)
EXIT_CODE=$?
set -e

assert_eq "1" "$EXIT_CODE" "wait tolerance miss: exits non-zero"
assert_contains "$STDERR" "timed out" "wait tolerance miss: stderr contains 'timed out'"

msgbus close "$TOL_CH2"

# --- Signal done and print summary ---

touch /coord/receiver-done

echo ""
echo "$PASSED passed, $FAILED failed"

if [ "$FAILED" -gt 0 ]; then
  exit 1
fi

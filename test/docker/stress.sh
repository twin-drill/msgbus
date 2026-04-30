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

# --- Config ---

MSG_COUNT=1000
BODY_SIZE=4096  # 4 KB per message

echo "=== Stress Phase ==="
echo "Messages: $MSG_COUNT, body size: ${BODY_SIZE} bytes each"

# --- Generate a deterministic payload template ---
# Repeating hex chars, truncated to BODY_SIZE
PAYLOAD_BASE=$(printf '%0*d' "$BODY_SIZE" 0 | tr '0' 'x')

# --- Open channel ---

CHANNEL_ID=$(msgbus open)
echo "Channel: $CHANNEL_ID"

# --- Send N messages ---

echo "Sending $MSG_COUNT messages..."
for i in $(seq 1 "$MSG_COUNT"); do
  # Each message has a unique prefix so we can verify ordering
  msgbus send "$CHANNEL_ID" "msg-${i}-${PAYLOAD_BASE}"
done
echo "Send complete."

# --- Verify via log ---

echo "Reading log..."
LOG_OUTPUT=$(msgbus log "$CHANNEL_ID")
LINE_COUNT=$(echo "$LOG_OUTPUT" | wc -l | tr -d ' ')
assert_eq "$MSG_COUNT" "$LINE_COUNT" "log line count matches $MSG_COUNT"

# --- Verify ordering and content integrity ---

echo "Verifying message ordering and content..."
MISMATCH=0
i=1
while IFS= read -r line; do
  # Each log line: [YYYY-MM-DD HH:MM:SS] msg-N-xxxx...
  # Strip the timestamp prefix to get the body
  body="${line#\[????-??-?? ??:??:??\] }"
  expected_prefix="msg-${i}-"
  case "$body" in
    "${expected_prefix}"*) ;;
    *)
      if [ "$MISMATCH" -lt 5 ]; then
        echo "  MISMATCH at line $i: expected prefix '$expected_prefix', got '${body:0:40}...'"
      fi
      MISMATCH=$((MISMATCH + 1))
      ;;
  esac

  # Verify body length (prefix + payload)
  expected_len=$(( ${#expected_prefix} + BODY_SIZE ))
  actual_len=${#body}
  if [ "$actual_len" -ne "$expected_len" ]; then
    if [ "$MISMATCH" -lt 5 ]; then
      echo "  LENGTH MISMATCH at line $i: expected $expected_len, got $actual_len"
    fi
    MISMATCH=$((MISMATCH + 1))
  fi

  i=$((i + 1))
done <<< "$LOG_OUTPUT"

assert_eq "0" "$MISMATCH" "all messages have correct prefix and length"

# --- Verify read returns the last message ---

LAST=$(msgbus read "$CHANNEL_ID")
EXPECTED_LAST="msg-${MSG_COUNT}-${PAYLOAD_BASE}"
assert_eq "$EXPECTED_LAST" "$LAST" "read returns last message (msg-$MSG_COUNT)"

# --- Cleanup volume test channel ---

msgbus close "$CHANNEL_ID"

# ===================================================
# Test 2: Single large message (1 MB)
# ===================================================

LARGE_SIZE=100000  # 100 KB — well under Linux ARG_MAX but large for a CLI message

echo ""
echo "=== Large Message Test ==="
echo "Sending single message: ${LARGE_SIZE} bytes"

# Build a 100 KB payload: repeating "ABCDEFGHIJ" pattern
CHUNK="ABCDEFGHIJ"
REPEATS=$((LARGE_SIZE / ${#CHUNK}))
LARGE_PAYLOAD=$(printf "%0.s${CHUNK}" $(seq 1 "$REPEATS"))

CHANNEL_ID2=$(msgbus open)
echo "Channel: $CHANNEL_ID2"

msgbus send "$CHANNEL_ID2" "$LARGE_PAYLOAD"

# Verify read returns the full payload
READ_BACK=$(msgbus read "$CHANNEL_ID2")
READ_LEN=${#READ_BACK}
assert_eq "$LARGE_SIZE" "$READ_LEN" "large message: read back length is ${LARGE_SIZE}"
assert_eq "$LARGE_PAYLOAD" "$READ_BACK" "large message: content matches exactly"

# Verify log has exactly 1 line with correct body
LOG_LINE=$(msgbus log "$CHANNEL_ID2")
LOG_BODY="${LOG_LINE#\[????-??-?? ??:??:??\] }"
LOG_BODY_LEN=${#LOG_BODY}
assert_eq "$LARGE_SIZE" "$LOG_BODY_LEN" "large message: log body length is ${LARGE_SIZE}"

msgbus close "$CHANNEL_ID2"

# --- Summary ---
echo ""
echo "$PASSED passed, $FAILED failed"

if [ "$FAILED" -gt 0 ]; then
  exit 1
fi

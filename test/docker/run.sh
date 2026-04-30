#!/usr/bin/env bash
set -euo pipefail

# Host-side orchestrator for Docker integration tests.
# Usage: bash test/docker/run.sh

# --- Preflight ---

if ! command -v docker &>/dev/null; then
  echo "ERROR: docker is not installed or not in PATH" >&2
  exit 1
fi

if ! docker compose version &>/dev/null; then
  echo "ERROR: docker compose is not available" >&2
  exit 1
fi

# --- Setup ---

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export COMPOSE_FILE="$SCRIPT_DIR/compose.yaml"

cleanup() {
  echo ""
  echo "--- Cleanup ---"
  docker compose down -v 2>/dev/null || true
}
trap cleanup EXIT

# --- Build ---

echo "=== Building Docker image ==="
docker compose build

RESULT=0

# --- Phase 1: Producer ---

echo ""
echo "=== Phase 1: Producer ==="
if ! docker compose run --rm producer; then
  echo "FAIL: Producer phase failed"
  RESULT=1
fi

# --- Phase 2: Consumer ---

if [ "$RESULT" -eq 0 ]; then
  echo ""
  echo "=== Phase 2: Consumer ==="
  if ! docker compose run --rm consumer; then
    echo "FAIL: Consumer phase failed"
    RESULT=1
  fi
fi

# --- Phase 3: Stress test ---

echo ""
echo "=== Phase 3: Stress Test (1000 msgs x 4KB + 1 msg x 100KB) ==="
if ! docker compose run --rm stress; then
  echo "FAIL: Stress phase failed"
  RESULT=1
fi

# --- Phase 4: Wait command ---

echo ""
echo "=== Phase 4: Wait Command ==="
if ! docker compose up --exit-code-from wait-receiver wait-sender wait-receiver; then
  echo "FAIL: Wait phase failed"
  RESULT=1
fi

# --- Phase 5: Agent install/uninstall ---

echo ""
echo "=== Phase 5: Agent Install/Uninstall ==="
if ! docker compose run --rm agents; then
  echo "FAIL: Agents phase failed"
  RESULT=1
fi

# --- Result ---

echo ""
if [ "$RESULT" -eq 0 ]; then
  echo "=== ALL PHASES PASSED ==="
else
  echo "=== SOME PHASES FAILED ==="
fi

exit "$RESULT"

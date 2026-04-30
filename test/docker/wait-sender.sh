#!/usr/bin/env bash
set -euo pipefail

# Wait-sender: opens a channel, sends a pre-existing message, writes the
# channel ID to /coord, then waits for the receiver to be ready before
# sending the "live" message that the receiver's `msgbus wait` should pick up.

echo "=== Wait Sender ==="

CHANNEL_ID=$(msgbus open)
echo "Channel: $CHANNEL_ID"

# Send a pre-existing message (should be ignored by wait)
msgbus send "$CHANNEL_ID" "pre-existing"
echo "Sent pre-existing message"

# Write channel ID so the receiver knows which channel to wait on
echo "$CHANNEL_ID" > /coord/channel-id

# Signal that the channel is ready
touch /coord/channel-ready

# Wait for the receiver to signal it has started waiting
echo "Waiting for receiver to start..."
while [ ! -f /coord/receiver-waiting ]; do
  sleep 0.1
done
echo "Receiver is waiting"

# Small delay to ensure the receiver's poll loop is running
sleep 0.5

# Send the live message
msgbus send "$CHANNEL_ID" "live-message"
echo "Sent live message"

# Wait for receiver to finish before exiting
echo "Waiting for receiver to finish..."
while [ ! -f /coord/receiver-done ]; do
  sleep 0.1
done

echo "Sender done."

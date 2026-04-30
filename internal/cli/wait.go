package cli

import (
	"errors"
	"fmt"
	"time"

	"msgbus/internal/store"
)

func runWait(s *store.Store, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: msgbus wait <channel-id> [--timeout <duration>] [--tolerance <duration>]")
	}

	channelID := args[0]
	rest := args[1:]

	var timeout time.Duration
	var tolerance time.Duration

	// Scan for --timeout and --tolerance flags.
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "--timeout":
			if i+1 >= len(rest) {
				return fmt.Errorf("usage: msgbus wait <channel-id> [--timeout <duration>] [--tolerance <duration>]\n--timeout requires a duration value (e.g. 5s, 1m30s)")
			}
			timeoutStr := rest[i+1]
			d, err := time.ParseDuration(timeoutStr)
			if err != nil {
				return fmt.Errorf("invalid timeout %q: %w", timeoutStr, err)
			}
			if d <= 0 {
				return fmt.Errorf("invalid timeout %q: must be a positive duration", timeoutStr)
			}
			timeout = d
			i++ // skip the value
		case "--tolerance":
			if i+1 >= len(rest) {
				return fmt.Errorf("usage: msgbus wait <channel-id> [--timeout <duration>] [--tolerance <duration>]\n--tolerance requires a duration value (e.g. 5s, 1m30s)")
			}
			toleranceStr := rest[i+1]
			d, err := time.ParseDuration(toleranceStr)
			if err != nil {
				return fmt.Errorf("invalid tolerance %q: %w", toleranceStr, err)
			}
			if d <= 0 {
				return fmt.Errorf("invalid tolerance %q: must be a positive duration", toleranceStr)
			}
			tolerance = d
			i++ // skip the value
		default:
			return fmt.Errorf("usage: msgbus wait <channel-id> [--timeout <duration>] [--tolerance <duration>]\nunknown argument %q", rest[i])
		}
	}

	msg, err := s.WaitForMessage(channelID, timeout, tolerance)
	if err != nil {
		if errors.Is(err, store.ErrWaitTimeout) {
			return fmt.Errorf("timed out waiting for message on channel %q", channelID)
		}
		return err
	}

	fmt.Println(msg.Body)
	return nil
}

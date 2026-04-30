package cli

import (
	"fmt"

	"msgbus/internal/store"
)

func runClose(s *store.Store, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: msgbus close <channel-id>")
	}
	channelID := args[0]

	if err := s.CloseChannel(channelID); err != nil {
		return err
	}
	// Silent on success (Unix convention)
	return nil
}

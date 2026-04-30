package cli

import (
	"fmt"

	"msgbus/internal/store"
)

func runSend(s *store.Store, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: msgbus send <channel-id> <message>")
	}
	channelID := args[0]
	body := args[1]

	if err := s.SendMessage(channelID, body); err != nil {
		return err
	}
	// Silent on success (Unix convention)
	return nil
}

package cli

import (
	"fmt"

	"msgbus/internal/store"
)

func runLog(s *store.Store, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: msgbus log <channel-id>")
	}
	channelID := args[0]

	messages, err := s.ReadAll(channelID)
	if err != nil {
		return err
	}
	for _, msg := range messages {
		ts := msg.Timestamp.Local().Format("2006-01-02 15:04:05")
		fmt.Printf("[%s] %s\n", ts, msg.Body)
	}
	return nil
}

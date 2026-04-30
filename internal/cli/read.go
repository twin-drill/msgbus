package cli

import (
	"fmt"

	"msgbus/internal/store"
)

func runRead(s *store.Store, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: msgbus read <channel-id>")
	}
	channelID := args[0]

	msg, err := s.ReadLatest(channelID)
	if err != nil {
		return err
	}
	fmt.Println(msg.Body)
	return nil
}

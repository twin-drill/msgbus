package cli

import (
	"fmt"

	"msgbus/internal/store"
)

func runOpen(s *store.Store, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("open takes no arguments")
	}
	id, err := s.CreateChannel()
	if err != nil {
		return err
	}
	fmt.Println(id)
	return nil
}

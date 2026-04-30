package cli

import (
	"fmt"

	"msgbus/internal/store"
)

const usage = `Usage: msgbus <command> [arguments]

Commands:
  open                              Open a new channel, prints channel ID
  send <id> <message>               Send a message to a channel
  read <id>                         Read the latest message from a channel
  log <id>                          Show all messages in a channel
  wait <id> [--timeout <duration>] [--tolerance <duration>]  Wait for the next message on a channel
  close <id>                        Close a channel and discard its history
  help                              Show this help message`

// Run dispatches the CLI command based on args.
func Run(args []string) error {
	if len(args) == 0 {
		fmt.Println(usage)
		return nil
	}

	s, err := newStore()
	if err != nil {
		return err
	}

	switch args[0] {
	case "open":
		return runOpen(s, args[1:])
	case "send":
		return runSend(s, args[1:])
	case "read":
		return runRead(s, args[1:])
	case "log":
		return runLog(s, args[1:])
	case "wait":
		return runWait(s, args[1:])
	case "close":
		return runClose(s, args[1:])
	case "help", "--help", "-h":
		fmt.Println(usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n\n%s", args[0], usage)
	}
}

func newStore() (*store.Store, error) {
	dir, err := store.DefaultDataDir()
	if err != nil {
		return nil, err
	}
	return store.New(dir)
}

package store

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ErrWaitTimeout is returned when WaitForMessage exceeds the specified timeout.
var ErrWaitTimeout = errors.New("wait timeout")

// pollInterval is the time between file-size checks in WaitForMessage.
const pollInterval = 100 * time.Millisecond

var channelIDPattern = regexp.MustCompile(`^[a-f0-9]{8}$`)

// Message represents a single message stored in a channel.
type Message struct {
	Timestamp time.Time `json:"timestamp"`
	Body      string    `json:"body"`
}

// Store manages channel storage on the local filesystem.
type Store struct {
	root string // root directory for all channels
}

// New creates a Store rooted at the given directory.
// The directory is created if it does not exist.
func New(root string) (*Store, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, fmt.Errorf("cannot create data directory: %w", err)
	}
	return &Store{root: root}, nil
}

// DefaultDataDir returns the default data directory.
// It respects MSGBUS_DATA_DIR if set, otherwise uses ~/.msgbus/channels.
func DefaultDataDir() (string, error) {
	if dir := os.Getenv("MSGBUS_DATA_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".msgbus", "channels"), nil
}

// ValidateChannelID checks that an ID matches the expected format.
func ValidateChannelID(id string) error {
	if !channelIDPattern.MatchString(id) {
		return fmt.Errorf("invalid channel ID %q: must be 8 lowercase hex characters", id)
	}
	return nil
}

// CreateChannel generates a new random channel ID and creates its directory.
func (s *Store) CreateChannel() (string, error) {
	for attempts := 0; attempts < 10; attempts++ {
		b := make([]byte, 4)
		if _, err := rand.Read(b); err != nil {
			return "", fmt.Errorf("cannot generate channel ID: %w", err)
		}
		id := hex.EncodeToString(b)
		dir := filepath.Join(s.root, id)
		err := os.Mkdir(dir, 0700)
		if err == nil {
			return id, nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return "", fmt.Errorf("cannot create channel directory: %w", err)
	}
	return "", fmt.Errorf("failed to generate unique channel ID after 10 attempts")
}

// channelDir returns the validated path for a channel directory.
func (s *Store) channelDir(id string) (string, error) {
	if err := ValidateChannelID(id); err != nil {
		return "", err
	}
	dir := filepath.Join(s.root, id)
	// Resolve to absolute path and verify it's inside the root
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("cannot resolve channel path: %w", err)
	}
	absRoot, err := filepath.Abs(s.root)
	if err != nil {
		return "", fmt.Errorf("cannot resolve root path: %w", err)
	}
	if !strings.HasPrefix(absDir, absRoot+string(filepath.Separator)) {
		return "", fmt.Errorf("channel path escapes data directory")
	}
	return dir, nil
}

// ChannelExists checks whether a channel directory exists.
func (s *Store) ChannelExists(id string) bool {
	dir, err := s.channelDir(id)
	if err != nil {
		return false
	}
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}

// SendMessage appends a message to the channel's JSONL file.
func (s *Store) SendMessage(channelID, body string) error {
	dir, err := s.channelDir(channelID)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("channel %q does not exist", channelID)
	}

	msg := Message{
		Timestamp: time.Now().UTC(),
		Body:      body,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("cannot marshal message: %w", err)
	}

	fp := filepath.Join(dir, "messages.jsonl")
	f, err := os.OpenFile(fp, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("cannot open messages file: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("cannot write message: %w", err)
	}
	return nil
}

// ReadLatest returns the most recent message in the channel.
// Returns an error if the channel is empty or does not exist.
func (s *Store) ReadLatest(channelID string) (Message, error) {
	dir, err := s.channelDir(channelID)
	if err != nil {
		return Message{}, err
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return Message{}, fmt.Errorf("channel %q does not exist", channelID)
	}

	fp := filepath.Join(dir, "messages.jsonl")
	f, err := os.Open(fp)
	if err != nil {
		if os.IsNotExist(err) {
			return Message{}, fmt.Errorf("channel %q has no messages", channelID)
		}
		return Message{}, fmt.Errorf("cannot open messages file: %w", err)
	}
	defer f.Close()

	var lastLine string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024) // 1MB buffer
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			lastLine = line
		}
	}
	if err := scanner.Err(); err != nil {
		return Message{}, fmt.Errorf("cannot read messages file: %w", err)
	}
	if lastLine == "" {
		return Message{}, fmt.Errorf("channel %q has no messages", channelID)
	}

	var msg Message
	if err := json.Unmarshal([]byte(lastLine), &msg); err != nil {
		return Message{}, fmt.Errorf("cannot parse message: %w", err)
	}
	return msg, nil
}

// ReadAll returns all messages in the channel in chronological order.
// Returns an empty slice (no error) if the channel exists but has no messages.
func (s *Store) ReadAll(channelID string) ([]Message, error) {
	dir, err := s.channelDir(channelID)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, fmt.Errorf("channel %q does not exist", channelID)
	}

	fp := filepath.Join(dir, "messages.jsonl")
	f, err := os.Open(fp)
	if err != nil {
		if os.IsNotExist(err) {
			return []Message{}, nil
		}
		return nil, fmt.Errorf("cannot open messages file: %w", err)
	}
	defer f.Close()

	var messages []Message
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024) // 1MB buffer
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			return nil, fmt.Errorf("cannot parse message: %w", err)
		}
		messages = append(messages, msg)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("cannot read messages file: %w", err)
	}
	return messages, nil
}

// WaitForMessage blocks until a new message is written to the channel after
// the call begins, then returns that message. If timeout is positive, the wait
// is bounded; a zero timeout means wait indefinitely. Returns ErrWaitTimeout
// if the deadline is exceeded.
//
// If tolerance is positive, WaitForMessage first checks whether any message
// was sent within the last `tolerance` duration. If so, the most recent such
// message is returned immediately without entering the poll loop. The baseline
// file size is captured BEFORE the tolerance scan to avoid a setup race.
func (s *Store) WaitForMessage(channelID string, timeout time.Duration, tolerance time.Duration) (Message, error) {
	dir, err := s.channelDir(channelID)
	if err != nil {
		return Message{}, err
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return Message{}, fmt.Errorf("channel %q does not exist", channelID)
	}

	fp := filepath.Join(dir, "messages.jsonl")

	// Record baseline file size (0 if file doesn't exist yet).
	// Critical: baseline must be captured BEFORE the tolerance scan.
	var baselineSize int64
	if info, err := os.Stat(fp); err == nil {
		baselineSize = info.Size()
	}

	// Tolerance check: scan existing messages for a recent one.
	if tolerance > 0 {
		cutoff := time.Now().Add(-tolerance)
		msg, found, err := findRecentMessage(fp, baselineSize, cutoff)
		if err != nil {
			return Message{}, err
		}
		if found {
			return msg, nil
		}
	}

	var deadline time.Time
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}

	for {
		// Check channel directory still exists.
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			return Message{}, fmt.Errorf("channel %q does not exist", channelID)
		}

		// Check file size.
		info, err := os.Stat(fp)
		if err == nil && info.Size() > baselineSize {
			// New bytes appeared — try to read the first complete JSONL line.
			msg, ok, readErr := readFirstLineAt(fp, baselineSize)
			if readErr != nil {
				return Message{}, readErr
			}
			if ok {
				return msg, nil
			}
			// Incomplete line (partial write); keep polling.
		}

		// Check timeout.
		if timeout > 0 && time.Now().After(deadline) {
			return Message{}, ErrWaitTimeout
		}

		time.Sleep(pollInterval)
	}
}

// findRecentMessage scans messages.jsonl up to baselineSize bytes and returns
// the most recent message with Timestamp >= cutoff. Returns (Message{}, false, nil)
// if no matching message is found or if the file does not exist.
func findRecentMessage(path string, baselineSize int64, cutoff time.Time) (Message, bool, error) {
	if baselineSize == 0 {
		return Message{}, false, nil
	}

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Message{}, false, nil
		}
		return Message{}, false, fmt.Errorf("cannot open messages file: %w", err)
	}
	defer f.Close()

	// Read only up to baselineSize bytes.
	reader := io.LimitReader(f, baselineSize)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	var bestMsg Message
	found := false

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			// Skip unparseable lines (handles partial writes gracefully).
			continue
		}
		// Use !Before for >= comparison.
		if !msg.Timestamp.Before(cutoff) {
			if !found || msg.Timestamp.After(bestMsg.Timestamp) || msg.Timestamp.Equal(bestMsg.Timestamp) {
				bestMsg = msg
				found = true
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return Message{}, false, fmt.Errorf("cannot read messages file: %w", err)
	}

	return bestMsg, found, nil
}

// readFirstLineAt opens the file, seeks to offset, and attempts to read the
// first complete newline-terminated JSONL record. Returns (msg, true, nil) on
// success, (Message{}, false, nil) if no complete line is available yet, or
// (Message{}, false, err) on a read/parse error.
func readFirstLineAt(path string, offset int64) (Message, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return Message{}, false, fmt.Errorf("cannot open messages file: %w", err)
	}
	defer f.Close()

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return Message{}, false, fmt.Errorf("cannot seek in messages file: %w", err)
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	if scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			return Message{}, false, nil
		}
		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			return Message{}, false, fmt.Errorf("cannot parse message: %w", err)
		}
		return msg, true, nil
	}
	if err := scanner.Err(); err != nil {
		return Message{}, false, fmt.Errorf("cannot read messages file: %w", err)
	}
	// No complete line yet.
	return Message{}, false, nil
}

// CloseChannel removes a channel and all its data.
func (s *Store) CloseChannel(channelID string) error {
	dir, err := s.channelDir(channelID)
	if err != nil {
		return err
	}
	// Resolve to absolute and verify containment (defense in depth — channelDir already checks)
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("cannot resolve channel path: %w", err)
	}
	absRoot, err := filepath.Abs(s.root)
	if err != nil {
		return fmt.Errorf("cannot resolve root path: %w", err)
	}
	if !strings.HasPrefix(absDir, absRoot+string(filepath.Separator)) {
		return fmt.Errorf("channel path escapes data directory")
	}

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("channel %q does not exist", channelID)
	}
	return os.RemoveAll(dir)
}

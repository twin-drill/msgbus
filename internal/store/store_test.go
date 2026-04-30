package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func tempStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New(%q): %v", dir, err)
	}
	return s
}

func TestCreateChannel(t *testing.T) {
	s := tempStore(t)
	id, err := s.CreateChannel()
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	if err := ValidateChannelID(id); err != nil {
		t.Errorf("generated ID %q is invalid: %v", id, err)
	}
	// Directory should exist
	dir := filepath.Join(s.root, id)
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("channel directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("channel path is not a directory")
	}
}

func TestCreateChannelUniqueness(t *testing.T) {
	s := tempStore(t)
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id, err := s.CreateChannel()
		if err != nil {
			t.Fatalf("CreateChannel attempt %d: %v", i, err)
		}
		if seen[id] {
			t.Fatalf("duplicate channel ID %q on attempt %d", id, i)
		}
		seen[id] = true
	}
}

func TestValidateChannelID(t *testing.T) {
	valid := []string{"a1b2c3d4", "00000000", "ffffffff", "deadbeef"}
	for _, id := range valid {
		if err := ValidateChannelID(id); err != nil {
			t.Errorf("ValidateChannelID(%q) = %v, want nil", id, err)
		}
	}

	invalid := []string{
		"",
		"short",
		"toolongid",
		"ABCDEFGH",  // uppercase
		"a1b2c3g4",  // 'g' not hex
		"a1b2c3d",   // 7 chars
		"a1b2c3d4e", // 9 chars
		"../../../",
		"a1b2/c3d",
	}
	for _, id := range invalid {
		if err := ValidateChannelID(id); err == nil {
			t.Errorf("ValidateChannelID(%q) = nil, want error", id)
		}
	}
}

func TestChannelExists(t *testing.T) {
	s := tempStore(t)
	id, err := s.CreateChannel()
	if err != nil {
		t.Fatal(err)
	}
	if !s.ChannelExists(id) {
		t.Errorf("ChannelExists(%q) = false after create", id)
	}
	if s.ChannelExists("00000000") {
		t.Error("ChannelExists(nonexistent) = true")
	}
}

func TestSendAndReadLatest(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	if err := s.SendMessage(id, "first"); err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if err := s.SendMessage(id, "second"); err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if err := s.SendMessage(id, "third"); err != nil {
		t.Fatalf("SendMessage: %v", err)
	}

	msg, err := s.ReadLatest(id)
	if err != nil {
		t.Fatalf("ReadLatest: %v", err)
	}
	if msg.Body != "third" {
		t.Errorf("ReadLatest body = %q, want %q", msg.Body, "third")
	}
	if msg.Timestamp.IsZero() {
		t.Error("ReadLatest timestamp is zero")
	}
}

func TestReadLatestEmptyChannel(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	_, err := s.ReadLatest(id)
	if err == nil {
		t.Error("ReadLatest on empty channel: want error, got nil")
	}
}

func TestReadLatestNonexistentChannel(t *testing.T) {
	s := tempStore(t)
	_, err := s.ReadLatest("deadbeef")
	if err == nil {
		t.Error("ReadLatest on nonexistent channel: want error, got nil")
	}
}

func TestReadAll(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	msgs := []string{"alpha", "beta", "gamma"}
	for _, m := range msgs {
		if err := s.SendMessage(id, m); err != nil {
			t.Fatal(err)
		}
	}

	got, err := s.ReadAll(id)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if len(got) != len(msgs) {
		t.Fatalf("ReadAll returned %d messages, want %d", len(got), len(msgs))
	}
	for i, msg := range got {
		if msg.Body != msgs[i] {
			t.Errorf("message %d body = %q, want %q", i, msg.Body, msgs[i])
		}
	}
}

func TestReadAllEmptyChannel(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	got, err := s.ReadAll(id)
	if err != nil {
		t.Fatalf("ReadAll on empty channel: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("ReadAll on empty channel returned %d messages, want 0", len(got))
	}
}

func TestReadAllNonexistentChannel(t *testing.T) {
	s := tempStore(t)
	_, err := s.ReadAll("deadbeef")
	if err == nil {
		t.Error("ReadAll on nonexistent channel: want error, got nil")
	}
}

func TestSendToNonexistentChannel(t *testing.T) {
	s := tempStore(t)
	err := s.SendMessage("deadbeef", "hello")
	if err == nil {
		t.Error("SendMessage to nonexistent channel: want error, got nil")
	}
}

func TestCloseChannel(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()
	_ = s.SendMessage(id, "data")

	if err := s.CloseChannel(id); err != nil {
		t.Fatalf("CloseChannel: %v", err)
	}
	if s.ChannelExists(id) {
		t.Error("channel still exists after close")
	}
	// Directory should be gone
	dir := filepath.Join(s.root, id)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("channel directory still exists after close")
	}
}

func TestCloseNonexistentChannel(t *testing.T) {
	s := tempStore(t)
	err := s.CloseChannel("deadbeef")
	if err == nil {
		t.Error("CloseChannel on nonexistent channel: want error, got nil")
	}
}

func TestCloseChannelTwice(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()
	if err := s.CloseChannel(id); err != nil {
		t.Fatal(err)
	}
	err := s.CloseChannel(id)
	if err == nil {
		t.Error("double close: want error, got nil")
	}
}

func TestSendToClosedChannel(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()
	_ = s.CloseChannel(id)

	err := s.SendMessage(id, "after close")
	if err == nil {
		t.Error("SendMessage to closed channel: want error, got nil")
	}
}

func TestInvalidChannelIDOperations(t *testing.T) {
	s := tempStore(t)

	badIDs := []string{"../../../etc", "ABCDEFGH", "", "x"}
	for _, id := range badIDs {
		if err := s.SendMessage(id, "test"); err == nil {
			t.Errorf("SendMessage(%q): want error, got nil", id)
		}
		if _, err := s.ReadLatest(id); err == nil {
			t.Errorf("ReadLatest(%q): want error, got nil", id)
		}
		if _, err := s.ReadAll(id); err == nil {
			t.Errorf("ReadAll(%q): want error, got nil", id)
		}
		if err := s.CloseChannel(id); err == nil {
			t.Errorf("CloseChannel(%q): want error, got nil", id)
		}
	}
}

// --- WaitForMessage tests ---

func TestWaitForMessageOnEmptyChannel(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Send a message from a goroutine after a short delay.
	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = s.SendMessage(id, "hello from goroutine")
	}()

	msg, err := s.WaitForMessage(id, 5*time.Second, 0)
	if err != nil {
		t.Fatalf("WaitForMessage: %v", err)
	}
	if msg.Body != "hello from goroutine" {
		t.Errorf("WaitForMessage body = %q, want %q", msg.Body, "hello from goroutine")
	}
}

func TestWaitForMessageIgnoresExistingMessages(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Pre-existing messages.
	_ = s.SendMessage(id, "old message 1")
	_ = s.SendMessage(id, "old message 2")

	// Send a new message after a delay.
	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = s.SendMessage(id, "new message")
	}()

	msg, err := s.WaitForMessage(id, 5*time.Second, 0)
	if err != nil {
		t.Fatalf("WaitForMessage: %v", err)
	}
	if msg.Body != "new message" {
		t.Errorf("WaitForMessage body = %q, want %q", msg.Body, "new message")
	}
}

func TestWaitForMessageTimeout(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	_, err := s.WaitForMessage(id, 200*time.Millisecond, 0)
	if !errors.Is(err, ErrWaitTimeout) {
		t.Errorf("WaitForMessage: got error %v, want ErrWaitTimeout", err)
	}
}

func TestWaitForMessageMultipleMessages(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Send multiple messages in quick succession after a delay.
	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = s.SendMessage(id, "first new")
		_ = s.SendMessage(id, "second new")
		_ = s.SendMessage(id, "third new")
	}()

	msg, err := s.WaitForMessage(id, 5*time.Second, 0)
	if err != nil {
		t.Fatalf("WaitForMessage: %v", err)
	}
	if msg.Body != "first new" {
		t.Errorf("WaitForMessage body = %q, want %q", msg.Body, "first new")
	}
}

func TestWaitForMessageNonexistentChannel(t *testing.T) {
	s := tempStore(t)
	_, err := s.WaitForMessage("deadbeef", 1*time.Second, 0)
	if err == nil {
		t.Error("WaitForMessage on nonexistent channel: want error, got nil")
	}
	if !contains(err.Error(), "does not exist") {
		t.Errorf("WaitForMessage nonexistent: error = %q, want 'does not exist'", err)
	}
}

func TestWaitForMessageChannelDeletedDuringWait(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Delete the channel after a short delay.
	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = s.CloseChannel(id)
	}()

	_, err := s.WaitForMessage(id, 5*time.Second, 0)
	if err == nil {
		t.Error("WaitForMessage on deleted channel: want error, got nil")
	}
	if !contains(err.Error(), "does not exist") {
		t.Errorf("WaitForMessage deleted: error = %q, want 'does not exist'", err)
	}
}

// --- WaitForMessage tolerance tests ---

func TestWaitForMessageToleranceHit(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Send a message, then immediately call WaitForMessage with a large tolerance.
	_ = s.SendMessage(id, "recent message")

	msg, err := s.WaitForMessage(id, 2*time.Second, 10*time.Second)
	if err != nil {
		t.Fatalf("WaitForMessage with tolerance: %v", err)
	}
	if msg.Body != "recent message" {
		t.Errorf("WaitForMessage body = %q, want %q", msg.Body, "recent message")
	}
}

func TestWaitForMessageToleranceMiss(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Send a message, sleep beyond the tolerance window, then call WaitForMessage.
	_ = s.SendMessage(id, "old message")
	time.Sleep(50 * time.Millisecond)

	// Use a very small tolerance (1ms) — the message should be outside the window.
	_, err := s.WaitForMessage(id, 200*time.Millisecond, 1*time.Millisecond)
	if !errors.Is(err, ErrWaitTimeout) {
		t.Errorf("WaitForMessage with expired tolerance: got %v, want ErrWaitTimeout", err)
	}
}

func TestWaitForMessageToleranceMultipleMessages(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Send multiple messages; only the most recent within the window should be returned.
	_ = s.SendMessage(id, "msg-1")
	_ = s.SendMessage(id, "msg-2")
	_ = s.SendMessage(id, "msg-3")

	msg, err := s.WaitForMessage(id, 2*time.Second, 10*time.Second)
	if err != nil {
		t.Fatalf("WaitForMessage with tolerance (multiple msgs): %v", err)
	}
	if msg.Body != "msg-3" {
		t.Errorf("WaitForMessage body = %q, want %q (most recent)", msg.Body, "msg-3")
	}
}

func TestWaitForMessageToleranceEmptyChannel(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Tolerance on an empty channel: no crash, enters poll loop, times out.
	_, err := s.WaitForMessage(id, 200*time.Millisecond, 10*time.Second)
	if !errors.Is(err, ErrWaitTimeout) {
		t.Errorf("WaitForMessage tolerance on empty channel: got %v, want ErrWaitTimeout", err)
	}
}

func TestWaitForMessageToleranceZeroPreservesDefault(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Send a message before calling WaitForMessage with tolerance=0.
	// It should ignore the pre-existing message (Sprint 003 behavior).
	_ = s.SendMessage(id, "pre-existing")

	_, err := s.WaitForMessage(id, 200*time.Millisecond, 0)
	if !errors.Is(err, ErrWaitTimeout) {
		t.Errorf("WaitForMessage tolerance=0 should ignore pre-existing: got %v, want ErrWaitTimeout", err)
	}
}

func TestWaitForMessageToleranceBoundary(t *testing.T) {
	s := tempStore(t)
	id, _ := s.CreateChannel()

	// Send a message, then use a tolerance that equals or just exceeds the elapsed time.
	_ = s.SendMessage(id, "boundary message")

	// With a 10-second tolerance window, the message (just sent) should be within the window.
	msg, err := s.WaitForMessage(id, 2*time.Second, 10*time.Second)
	if err != nil {
		t.Fatalf("WaitForMessage boundary: %v", err)
	}
	if msg.Body != "boundary message" {
		t.Errorf("WaitForMessage body = %q, want %q", msg.Body, "boundary message")
	}
}

// contains is a helper to check substring presence (avoids importing strings in test).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstring(s, substr)
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// buildBinary builds the msgbus binary and returns its path.
func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "msgbus")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func runMsgbus(t *testing.T, bin, dataDir string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), "MSGBUS_DATA_DIR="+dataDir)

	var outBuf, errBuf strings.Builder
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err := cmd.Run()
	exitCode = 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("unexpected error running msgbus: %v", err)
		}
	}
	return outBuf.String(), errBuf.String(), exitCode
}

func TestE2EFullLifecycle(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	// open
	stdout, _, exit := runMsgbus(t, bin, dataDir, "open")
	if exit != 0 {
		t.Fatalf("open: exit %d", exit)
	}
	channelID := strings.TrimSpace(stdout)
	if len(channelID) != 8 {
		t.Fatalf("open: channel ID %q not 8 chars", channelID)
	}

	// send 3 messages — should be silent
	for _, msg := range []string{"hello world", "second message", "third message"} {
		stdout, _, exit = runMsgbus(t, bin, dataDir, "send", channelID, msg)
		if exit != 0 {
			t.Fatalf("send %q: exit %d", msg, exit)
		}
		if stdout != "" {
			t.Errorf("send %q: stdout = %q, want empty", msg, stdout)
		}
	}

	// read — should return latest only
	stdout, _, exit = runMsgbus(t, bin, dataDir, "read", channelID)
	if exit != 0 {
		t.Fatalf("read: exit %d", exit)
	}
	if strings.TrimSpace(stdout) != "third message" {
		t.Errorf("read: got %q, want %q", strings.TrimSpace(stdout), "third message")
	}

	// log — should return all 3 with timestamps
	stdout, _, exit = runMsgbus(t, bin, dataDir, "log", channelID)
	if exit != 0 {
		t.Fatalf("log: exit %d", exit)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 3 {
		t.Fatalf("log: got %d lines, want 3:\n%s", len(lines), stdout)
	}
	// Verify timestamp format [YYYY-MM-DD HH:MM:SS]
	for i, line := range lines {
		if !strings.HasPrefix(line, "[") || len(line) < 22 || line[20] != ']' {
			t.Errorf("log line %d: unexpected format: %q", i, line)
		}
	}
	if !strings.Contains(lines[0], "hello world") {
		t.Errorf("log line 0: want 'hello world', got %q", lines[0])
	}
	if !strings.Contains(lines[2], "third message") {
		t.Errorf("log line 2: want 'third message', got %q", lines[2])
	}

	// close — should be silent
	stdout, _, exit = runMsgbus(t, bin, dataDir, "close", channelID)
	if exit != 0 {
		t.Fatalf("close: exit %d", exit)
	}
	if stdout != "" {
		t.Errorf("close: stdout = %q, want empty", stdout)
	}

	// verify channel is gone
	_, stderr, exit := runMsgbus(t, bin, dataDir, "read", channelID)
	if exit == 0 {
		t.Error("read after close: want non-zero exit")
	}
	if !strings.Contains(stderr, "does not exist") {
		t.Errorf("read after close: stderr = %q, want 'does not exist'", stderr)
	}
}

func TestE2EReadEmptyChannel(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	stdout, _, _ := runMsgbus(t, bin, dataDir, "open")
	channelID := strings.TrimSpace(stdout)

	// read on empty channel → error
	_, stderr, exit := runMsgbus(t, bin, dataDir, "read", channelID)
	if exit == 0 {
		t.Error("read on empty channel: want non-zero exit")
	}
	if !strings.Contains(stderr, "no messages") {
		t.Errorf("read on empty: stderr = %q, want 'no messages'", stderr)
	}
}

func TestE2ELogEmptyChannel(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	stdout, _, _ := runMsgbus(t, bin, dataDir, "open")
	channelID := strings.TrimSpace(stdout)

	// log on empty channel → success, no output
	stdout, _, exit := runMsgbus(t, bin, dataDir, "log", channelID)
	if exit != 0 {
		t.Errorf("log on empty channel: exit %d, want 0", exit)
	}
	if stdout != "" {
		t.Errorf("log on empty channel: stdout = %q, want empty", stdout)
	}
}

func TestE2ENonexistentChannel(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	commands := [][]string{
		{"send", "deadbeef", "hello"},
		{"read", "deadbeef"},
		{"log", "deadbeef"},
		{"close", "deadbeef"},
	}
	for _, args := range commands {
		_, stderr, exit := runMsgbus(t, bin, dataDir, args...)
		if exit == 0 {
			t.Errorf("%v: want non-zero exit", args)
		}
		if stderr == "" {
			t.Errorf("%v: want stderr output", args)
		}
	}
}

func TestE2EInvalidChannelID(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	_, stderr, exit := runMsgbus(t, bin, dataDir, "send", "INVALID!", "hello")
	if exit == 0 {
		t.Error("send with invalid ID: want non-zero exit")
	}
	if !strings.Contains(stderr, "invalid channel ID") {
		t.Errorf("send with invalid ID: stderr = %q, want 'invalid channel ID'", stderr)
	}
}

func TestE2EHelp(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	stdout, _, exit := runMsgbus(t, bin, dataDir, "help")
	if exit != 0 {
		t.Errorf("help: exit %d", exit)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Error("help: output doesn't contain 'Usage:'")
	}
}

func TestE2EUnknownCommand(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	_, stderr, exit := runMsgbus(t, bin, dataDir, "bogus")
	if exit == 0 {
		t.Error("unknown command: want non-zero exit")
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Errorf("unknown command: stderr = %q", stderr)
	}
}

// --- E2E wait tests ---

func TestE2EWaitReceivesMessage(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	// Open a channel.
	stdout, _, exit := runMsgbus(t, bin, dataDir, "open")
	if exit != 0 {
		t.Fatalf("open: exit %d", exit)
	}
	channelID := strings.TrimSpace(stdout)

	// Start wait in a goroutine.
	type result struct {
		stdout, stderr string
		exitCode       int
	}
	ch := make(chan result, 1)
	go func() {
		out, errOut, code := runMsgbus(t, bin, dataDir, "wait", channelID, "--timeout", "10s")
		ch <- result{out, errOut, code}
	}()

	// Give the wait process a moment to start, then send a message.
	// Use a small sleep to ensure the wait process is polling.
	cmd := exec.Command(bin, "send", channelID, "e2e-wait-msg")
	cmd.Env = append(os.Environ(), "MSGBUS_DATA_DIR="+dataDir)
	// Small delay to ensure the waiter is running.
	time.Sleep(300 * time.Millisecond)
	if err := cmd.Run(); err != nil {
		t.Fatalf("send: %v", err)
	}

	// Collect wait result.
	r := <-ch
	if r.exitCode != 0 {
		t.Fatalf("wait: exit %d, stderr: %s", r.exitCode, r.stderr)
	}
	if strings.TrimSpace(r.stdout) != "e2e-wait-msg" {
		t.Errorf("wait: got %q, want %q", strings.TrimSpace(r.stdout), "e2e-wait-msg")
	}
}

func TestE2EWaitTimeout(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	stdout, _, exit := runMsgbus(t, bin, dataDir, "open")
	if exit != 0 {
		t.Fatalf("open: exit %d", exit)
	}
	channelID := strings.TrimSpace(stdout)

	_, stderr, exit := runMsgbus(t, bin, dataDir, "wait", channelID, "--timeout", "200ms")
	if exit == 0 {
		t.Error("wait with timeout: want non-zero exit")
	}
	if !strings.Contains(stderr, "timed out") {
		t.Errorf("wait timeout: stderr = %q, want 'timed out'", stderr)
	}
}

func TestE2EWaitIgnoresExistingMessages(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	// Open channel and send some existing messages.
	stdout, _, exit := runMsgbus(t, bin, dataDir, "open")
	if exit != 0 {
		t.Fatalf("open: exit %d", exit)
	}
	channelID := strings.TrimSpace(stdout)

	runMsgbus(t, bin, dataDir, "send", channelID, "old msg 1")
	runMsgbus(t, bin, dataDir, "send", channelID, "old msg 2")

	// Start wait in a goroutine.
	type result struct {
		stdout, stderr string
		exitCode       int
	}
	ch := make(chan result, 1)
	go func() {
		out, errOut, code := runMsgbus(t, bin, dataDir, "wait", channelID, "--timeout", "10s")
		ch <- result{out, errOut, code}
	}()

	// Send a new message after a delay.
	time.Sleep(300 * time.Millisecond)
	runMsgbus(t, bin, dataDir, "send", channelID, "new msg")

	r := <-ch
	if r.exitCode != 0 {
		t.Fatalf("wait: exit %d, stderr: %s", r.exitCode, r.stderr)
	}
	if strings.TrimSpace(r.stdout) != "new msg" {
		t.Errorf("wait: got %q, want %q", strings.TrimSpace(r.stdout), "new msg")
	}
}

func TestE2EWaitInHelp(t *testing.T) {
	bin := buildBinary(t)
	dataDir := t.TempDir()

	stdout, _, exit := runMsgbus(t, bin, dataDir, "help")
	if exit != 0 {
		t.Errorf("help: exit %d", exit)
	}
	if !strings.Contains(stdout, "wait") {
		t.Error("help: output doesn't mention 'wait'")
	}
	if !strings.Contains(stdout, "--timeout") {
		t.Error("help: output doesn't mention '--timeout'")
	}
}

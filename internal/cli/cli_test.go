package cli

import (
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"msgbus/internal/store"
)

// testStore creates a Store backed by a temporary directory.
func testStore(t *testing.T) *store.Store {
	t.Helper()
	dir := t.TempDir()
	s, err := store.New(dir)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	return s
}

// captureStdout runs fn while capturing os.Stdout and returns the output.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = origStdout

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("reading captured stdout: %v", err)
	}
	return string(out)
}

// setDataDir sets MSGBUS_DATA_DIR for the duration of the test and restores it afterward.
func setDataDir(t *testing.T, dir string) {
	t.Helper()
	old, hadOld := os.LookupEnv("MSGBUS_DATA_DIR")
	t.Setenv("MSGBUS_DATA_DIR", dir)
	t.Cleanup(func() {
		if hadOld {
			os.Setenv("MSGBUS_DATA_DIR", old)
		} else {
			os.Unsetenv("MSGBUS_DATA_DIR")
		}
	})
}

// --- Test: open command ---

func TestRunOpen(t *testing.T) {
	s := testStore(t)
	var id string
	stdout := captureStdout(t, func() {
		err := runOpen(s, nil)
		if err != nil {
			t.Fatalf("runOpen: %v", err)
		}
	})
	id = strings.TrimSpace(stdout)
	if len(id) != 8 {
		t.Errorf("open: channel ID %q is not 8 chars", id)
	}
	if err := store.ValidateChannelID(id); err != nil {
		t.Errorf("open: invalid channel ID: %v", err)
	}
}

func TestRunOpenExtraArgs(t *testing.T) {
	s := testStore(t)
	err := runOpen(s, []string{"extra"})
	if err == nil {
		t.Error("open with extra args: want error, got nil")
	}
}

// --- Test: send command ---

func TestRunSendSilentOnSuccess(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	stdout := captureStdout(t, func() {
		err := runSend(s, []string{id, "hello"})
		if err != nil {
			t.Fatalf("runSend: %v", err)
		}
	})
	if stdout != "" {
		t.Errorf("send: stdout = %q, want empty", stdout)
	}
}

func TestRunSendWrongArgCount(t *testing.T) {
	s := testStore(t)
	err := runSend(s, []string{"onlyone"})
	if err == nil {
		t.Error("send with 1 arg: want error, got nil")
	}
}

func TestRunSendNonexistentChannel(t *testing.T) {
	s := testStore(t)
	err := runSend(s, []string{"deadbeef", "hello"})
	if err == nil {
		t.Error("send to nonexistent channel: want error, got nil")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("send to nonexistent: error = %q, want 'does not exist'", err)
	}
}

// --- Test: read command ---

func TestRunRead(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()
	_ = s.SendMessage(id, "first")
	_ = s.SendMessage(id, "latest msg")

	stdout := captureStdout(t, func() {
		err := runRead(s, []string{id})
		if err != nil {
			t.Fatalf("runRead: %v", err)
		}
	})
	if strings.TrimSpace(stdout) != "latest msg" {
		t.Errorf("read: got %q, want %q", strings.TrimSpace(stdout), "latest msg")
	}
}

func TestRunReadEmptyChannel(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runRead(s, []string{id})
	if err == nil {
		t.Error("read on empty channel: want error, got nil")
	}
	if !strings.Contains(err.Error(), "no messages") {
		t.Errorf("read on empty: error = %q, want 'no messages'", err)
	}
}

func TestRunReadNonexistentChannel(t *testing.T) {
	s := testStore(t)
	err := runRead(s, []string{"deadbeef"})
	if err == nil {
		t.Error("read on nonexistent channel: want error, got nil")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("read on nonexistent: error = %q, want 'does not exist'", err)
	}
}

// --- Test: log command ---

func TestRunLog(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()
	_ = s.SendMessage(id, "alpha")
	_ = s.SendMessage(id, "beta")

	stdout := captureStdout(t, func() {
		err := runLog(s, []string{id})
		if err != nil {
			t.Fatalf("runLog: %v", err)
		}
	})

	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 2 {
		t.Fatalf("log: got %d lines, want 2:\n%s", len(lines), stdout)
	}
	if !strings.Contains(lines[0], "alpha") {
		t.Errorf("log line 0: want 'alpha', got %q", lines[0])
	}
	if !strings.Contains(lines[1], "beta") {
		t.Errorf("log line 1: want 'beta', got %q", lines[1])
	}
}

func TestRunLogTimestampFormat(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()
	_ = s.SendMessage(id, "test message")

	stdout := captureStdout(t, func() {
		err := runLog(s, []string{id})
		if err != nil {
			t.Fatalf("runLog: %v", err)
		}
	})

	line := strings.TrimSpace(stdout)
	// Exact format: [YYYY-MM-DD HH:MM:SS] <message>
	re := regexp.MustCompile(`^\[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\] .+$`)
	if !re.MatchString(line) {
		t.Errorf("log timestamp format: got %q, want [YYYY-MM-DD HH:MM:SS] <message>", line)
	}
}

func TestRunLogEmptyChannel(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	stdout := captureStdout(t, func() {
		err := runLog(s, []string{id})
		if err != nil {
			t.Fatalf("runLog on empty channel: %v", err)
		}
	})
	if stdout != "" {
		t.Errorf("log on empty channel: stdout = %q, want empty", stdout)
	}
}

func TestRunLogNonexistentChannel(t *testing.T) {
	s := testStore(t)
	err := runLog(s, []string{"deadbeef"})
	if err == nil {
		t.Error("log on nonexistent channel: want error, got nil")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("log on nonexistent: error = %q, want 'does not exist'", err)
	}
}

// --- Test: close command ---

func TestRunCloseSilentOnSuccess(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	stdout := captureStdout(t, func() {
		err := runClose(s, []string{id})
		if err != nil {
			t.Fatalf("runClose: %v", err)
		}
	})
	if stdout != "" {
		t.Errorf("close: stdout = %q, want empty", stdout)
	}
}

func TestRunCloseNonexistentChannel(t *testing.T) {
	s := testStore(t)
	err := runClose(s, []string{"deadbeef"})
	if err == nil {
		t.Error("close on nonexistent channel: want error, got nil")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("close on nonexistent: error = %q, want 'does not exist'", err)
	}
}

// --- Test: Run dispatcher ---

func TestRunDispatcherHelp(t *testing.T) {
	dir := t.TempDir()
	setDataDir(t, dir)

	stdout := captureStdout(t, func() {
		err := Run([]string{"help"})
		if err != nil {
			t.Fatalf("Run help: %v", err)
		}
	})
	if !strings.Contains(stdout, "Usage:") {
		t.Error("help: output missing 'Usage:'")
	}
}

func TestRunDispatcherNoArgs(t *testing.T) {
	dir := t.TempDir()
	setDataDir(t, dir)

	stdout := captureStdout(t, func() {
		err := Run(nil)
		if err != nil {
			t.Fatalf("Run nil: %v", err)
		}
	})
	if !strings.Contains(stdout, "Usage:") {
		t.Error("no args: output missing 'Usage:'")
	}
}

func TestRunDispatcherUnknownCommand(t *testing.T) {
	dir := t.TempDir()
	setDataDir(t, dir)

	err := Run([]string{"bogus"})
	if err == nil {
		t.Error("unknown command: want error, got nil")
	}
	if !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("unknown command: error = %q", err)
	}
}

func TestRunDispatcherOpenSendReadLogClose(t *testing.T) {
	dir := t.TempDir()
	setDataDir(t, dir)

	// open
	var channelID string
	stdout := captureStdout(t, func() {
		err := Run([]string{"open"})
		if err != nil {
			t.Fatalf("Run open: %v", err)
		}
	})
	channelID = strings.TrimSpace(stdout)
	if len(channelID) != 8 {
		t.Fatalf("open: channel ID %q not 8 chars", channelID)
	}

	// send — silent
	stdout = captureStdout(t, func() {
		err := Run([]string{"send", channelID, "hello world"})
		if err != nil {
			t.Fatalf("Run send: %v", err)
		}
	})
	if stdout != "" {
		t.Errorf("send: stdout = %q, want empty", stdout)
	}

	// read — returns latest
	stdout = captureStdout(t, func() {
		err := Run([]string{"read", channelID})
		if err != nil {
			t.Fatalf("Run read: %v", err)
		}
	})
	if strings.TrimSpace(stdout) != "hello world" {
		t.Errorf("read: got %q, want %q", strings.TrimSpace(stdout), "hello world")
	}

	// log — includes timestamp
	stdout = captureStdout(t, func() {
		err := Run([]string{"log", channelID})
		if err != nil {
			t.Fatalf("Run log: %v", err)
		}
	})
	line := strings.TrimSpace(stdout)
	re := regexp.MustCompile(`^\[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\] hello world$`)
	if !re.MatchString(line) {
		t.Errorf("log: got %q, want [YYYY-MM-DD HH:MM:SS] hello world", line)
	}

	// close — silent
	stdout = captureStdout(t, func() {
		err := Run([]string{"close", channelID})
		if err != nil {
			t.Fatalf("Run close: %v", err)
		}
	})
	if stdout != "" {
		t.Errorf("close: stdout = %q, want empty", stdout)
	}

	// operations on closed channel should error
	err := Run([]string{"read", channelID})
	if err == nil {
		t.Error("read after close: want error, got nil")
	}
}

// --- Test: wait command ---

func TestRunWaitNoArgs(t *testing.T) {
	s := testStore(t)
	err := runWait(s, nil)
	if err == nil {
		t.Error("wait with no args: want error, got nil")
	}
	if !strings.Contains(err.Error(), "usage") {
		t.Errorf("wait no args: error = %q, want usage message", err)
	}
}

func TestRunWaitInvalidTimeoutValue(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runWait(s, []string{id, "--timeout", "notaduration"})
	if err == nil {
		t.Error("wait with invalid timeout: want error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid timeout") {
		t.Errorf("wait invalid timeout: error = %q, want 'invalid timeout'", err)
	}
}

func TestRunWaitNonPositiveTimeout(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runWait(s, []string{id, "--timeout", "-5s"})
	if err == nil {
		t.Error("wait with negative timeout: want error, got nil")
	}
	if !strings.Contains(err.Error(), "positive") {
		t.Errorf("wait negative timeout: error = %q, want 'positive'", err)
	}

	err = runWait(s, []string{id, "--timeout", "0s"})
	if err == nil {
		t.Error("wait with zero timeout: want error, got nil")
	}
	if !strings.Contains(err.Error(), "positive") {
		t.Errorf("wait zero timeout: error = %q, want 'positive'", err)
	}
}

func TestRunWaitSuccess(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = s.SendMessage(id, "wait-test-msg")
	}()

	var waitErr error
	stdout := captureStdout(t, func() {
		waitErr = runWait(s, []string{id, "--timeout", "5s"})
	})
	if waitErr != nil {
		t.Fatalf("runWait: %v", waitErr)
	}
	if strings.TrimSpace(stdout) != "wait-test-msg" {
		t.Errorf("wait: got %q, want %q", strings.TrimSpace(stdout), "wait-test-msg")
	}
}

func TestRunWaitTimeoutExpires(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runWait(s, []string{id, "--timeout", "200ms"})
	if err == nil {
		t.Error("wait with timeout: want error, got nil")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("wait timeout: error = %q, want 'timed out'", err)
	}
}

func TestRunWaitNonexistentChannel(t *testing.T) {
	s := testStore(t)
	err := runWait(s, []string{"deadbeef", "--timeout", "200ms"})
	if err == nil {
		t.Error("wait on nonexistent channel: want error, got nil")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("wait nonexistent: error = %q, want 'does not exist'", err)
	}
}

func TestRunWaitUnknownFlag(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runWait(s, []string{id, "--bogus"})
	if err == nil {
		t.Error("wait with unknown flag: want error, got nil")
	}
}

func TestRunWaitTimeoutMissingValue(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runWait(s, []string{id, "--timeout"})
	if err == nil {
		t.Error("wait --timeout without value: want error, got nil")
	}
}

func TestRunDispatcherWait(t *testing.T) {
	dir := t.TempDir()
	setDataDir(t, dir)

	// Open a channel via dispatcher.
	var channelID string
	stdout := captureStdout(t, func() {
		err := Run([]string{"open"})
		if err != nil {
			t.Fatalf("Run open: %v", err)
		}
	})
	channelID = strings.TrimSpace(stdout)

	// Wait with a timeout, expect timeout error.
	err := Run([]string{"wait", channelID, "--timeout", "200ms"})
	if err == nil {
		t.Error("wait via dispatcher with timeout: want error, got nil")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("wait via dispatcher timeout: error = %q, want 'timed out'", err)
	}
}

// --- Test: wait --tolerance CLI tests ---

func TestRunWaitToleranceValid(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()
	_ = s.SendMessage(id, "tolerated-msg")

	var waitErr error
	stdout := captureStdout(t, func() {
		waitErr = runWait(s, []string{id, "--tolerance", "10s", "--timeout", "2s"})
	})
	if waitErr != nil {
		t.Fatalf("runWait with tolerance: %v", waitErr)
	}
	if strings.TrimSpace(stdout) != "tolerated-msg" {
		t.Errorf("wait tolerance: got %q, want %q", strings.TrimSpace(stdout), "tolerated-msg")
	}
}

func TestRunWaitToleranceInvalidValue(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runWait(s, []string{id, "--tolerance", "notaduration"})
	if err == nil {
		t.Error("wait with invalid tolerance: want error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid tolerance") {
		t.Errorf("wait invalid tolerance: error = %q, want 'invalid tolerance'", err)
	}
}

func TestRunWaitToleranceNonPositive(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runWait(s, []string{id, "--tolerance", "-5s"})
	if err == nil {
		t.Error("wait with negative tolerance: want error, got nil")
	}
	if !strings.Contains(err.Error(), "positive") {
		t.Errorf("wait negative tolerance: error = %q, want 'positive'", err)
	}

	err = runWait(s, []string{id, "--tolerance", "0s"})
	if err == nil {
		t.Error("wait with zero tolerance: want error, got nil")
	}
	if !strings.Contains(err.Error(), "positive") {
		t.Errorf("wait zero tolerance: error = %q, want 'positive'", err)
	}
}

func TestRunWaitToleranceMissingValue(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()

	err := runWait(s, []string{id, "--tolerance"})
	if err == nil {
		t.Error("wait --tolerance without value: want error, got nil")
	}
	if !strings.Contains(err.Error(), "usage") || !strings.Contains(err.Error(), "--tolerance") {
		t.Errorf("wait tolerance missing value: error = %q", err)
	}
}

func TestRunWaitToleranceAndTimeoutCombined(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()
	_ = s.SendMessage(id, "combined-msg")

	var waitErr error
	stdout := captureStdout(t, func() {
		waitErr = runWait(s, []string{id, "--tolerance", "10s", "--timeout", "5s"})
	})
	if waitErr != nil {
		t.Fatalf("runWait combined flags: %v", waitErr)
	}
	if strings.TrimSpace(stdout) != "combined-msg" {
		t.Errorf("wait combined: got %q, want %q", strings.TrimSpace(stdout), "combined-msg")
	}
}

func TestRunWaitToleranceBeforeTimeout(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()
	_ = s.SendMessage(id, "order-test-msg")

	// --tolerance before --timeout
	var waitErr error
	stdout := captureStdout(t, func() {
		waitErr = runWait(s, []string{id, "--tolerance", "10s", "--timeout", "5s"})
	})
	if waitErr != nil {
		t.Fatalf("runWait tolerance-before-timeout: %v", waitErr)
	}
	if strings.TrimSpace(stdout) != "order-test-msg" {
		t.Errorf("wait tolerance-before-timeout: got %q, want %q", strings.TrimSpace(stdout), "order-test-msg")
	}
}

func TestRunWaitTimeoutBeforeTolerance(t *testing.T) {
	s := testStore(t)
	id, _ := s.CreateChannel()
	_ = s.SendMessage(id, "reverse-order-msg")

	// --timeout before --tolerance
	var waitErr error
	stdout := captureStdout(t, func() {
		waitErr = runWait(s, []string{id, "--timeout", "5s", "--tolerance", "10s"})
	})
	if waitErr != nil {
		t.Fatalf("runWait timeout-before-tolerance: %v", waitErr)
	}
	if strings.TrimSpace(stdout) != "reverse-order-msg" {
		t.Errorf("wait timeout-before-tolerance: got %q, want %q", strings.TrimSpace(stdout), "reverse-order-msg")
	}
}

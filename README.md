# msgbus

A simple local message bus CLI. Open channels, send messages, read the latest, view history, and close channels — all stored locally on disk.

## Install

Build from source:

```bash
git clone <repo-url> && cd msgbus
make
```

## Make Targets

| Target | Description |
|--------|-------------|
| `make` (or `make build`) | Build the `msgbus` binary |
| `make test` | Run all tests |
| `make vet` | Run `go vet` |
| `make clean` | Remove the `msgbus` binary |
| `make install` | Run `go install .` |
| `make test-docker` | Run Docker integration tests (requires Docker) |
| `make install-agents` | Inject msgbus instructions into AI agent config files |
| `make uninstall-agents` | Remove msgbus instructions from agent config files |

### Docker Integration Tests

`make test-docker` runs end-to-end integration tests inside Docker containers. A producer container opens a channel and sends messages; a consumer container reads, logs, and closes the channel. Both share a Docker volume as `MSGBUS_DATA_DIR`, verifying that independent processes can coordinate through the filesystem.

**Prerequisites:** Docker and Docker Compose must be installed and available in `PATH`.

### Agent Installation

`make install-agents` appends a short instruction block to each AI agent's global config file, teaching agents how to use msgbus for inter-agent communication. The block is delimited by HTML comment markers (`<!-- msgbus:begin -->` / `<!-- msgbus:end -->`), making it idempotent and cleanly removable.

Supported agents:

| Agent | Default Config Path | Override Env Var |
|-------|-------------------|-----------------|
| Claude Code | `~/.claude/CLAUDE.md` | `CLAUDE_FILE` |
| Codex | `~/.codex/AGENTS.md` | `CODEX_FILE` |
| Gemini | `~/.gemini/GEMINI.md` | `GEMINI_FILE` |
| OpenCode | `~/.config/opencode/AGENTS.md` | `OPENCODE_FILE` |

Agents whose config directory does not exist are skipped. Re-running is safe (already-installed agents are skipped). Use `make uninstall-agents` to remove the managed block without affecting other config content.

## Usage

### Open a channel

```bash
$ msgbus open
a1b2c3d4
```

### Send a message

```bash
$ msgbus send a1b2c3d4 "hello world"
```

Silent on success.

### Read the latest message

```bash
$ msgbus read a1b2c3d4
hello world
```

### View message history

```bash
$ msgbus log a1b2c3d4
[2026-04-10 14:30:00] hello world
[2026-04-10 14:31:15] second message
[2026-04-10 14:32:00] third message
```

### Wait for the next message

```bash
$ msgbus wait a1b2c3d4
```

Blocks until a new message is sent to the channel, then prints the message body. Only messages sent **after** the wait begins are returned; pre-existing messages are ignored.

With a timeout (uses Go `time.ParseDuration` format, e.g. `5s`, `1m30s`):

```bash
$ msgbus wait a1b2c3d4 --timeout 5s
```

If no message arrives before the timeout expires, `wait` prints an error to stderr and exits non-zero. Omitting `--timeout` waits indefinitely.

**Error conditions:**
- Nonexistent channel: immediate error
- Timeout expiry: stderr error + exit 1
- Invalid or non-positive `--timeout`: usage error
- Channel closed/deleted during wait: stderr error + exit 1

### Close a channel

```bash
$ msgbus close a1b2c3d4
```

Silent on success. All channel data is permanently deleted.

## Storage

Messages are stored as JSONL files under `~/.msgbus/channels/<channel-id>/messages.jsonl`.

Override the storage location with the `MSGBUS_DATA_DIR` environment variable:

```bash
export MSGBUS_DATA_DIR=/tmp/my-msgbus
```

## Error Handling

- Errors are printed to stderr with a non-zero exit code
- Reading an empty channel returns an error
- Logging an empty channel succeeds with no output
- Operations on nonexistent or closed channels return an error

## Limitations

- Local only — no network, no daemon
- Messages are stored as plaintext (no encryption)
- Sequential use only — concurrent writes to the same channel are not guaranteed safe

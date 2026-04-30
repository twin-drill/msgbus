# msgbus

Local message bus CLI written in Go.

## Build & Test

```bash
make              # build the msgbus binary (default target)
make test         # run all tests
make vet          # run go vet
make clean        # remove the msgbus binary
make install      # go install
make test-docker  # run Docker integration tests (requires Docker)
```

## Agent Installation

```bash
make install-agents    # inject msgbus instructions + sandbox permissions
make uninstall-agents  # remove msgbus instructions + sandbox permissions
```

Target config files (skipped if their directory does not exist):

| Agent | Instructions File | Override Var |
|-------|-------------------|-------------|
| Claude Code | `~/.claude/CLAUDE.md` | `CLAUDE_FILE` |
| Codex | `~/.codex/AGENTS.md` | `CODEX_FILE` |
| Gemini | `~/.gemini/GEMINI.md` | `GEMINI_FILE` |
| OpenCode | `~/.config/opencode/AGENTS.md` | `OPENCODE_FILE` |

Sandbox permission files (allows agents to execute `msgbus` without prompting):

| Agent | Sandbox File | Override Var | Mechanism |
|-------|-------------|-------------|-----------|
| Claude Code | `~/.claude/settings.json` | `CLAUDE_SETTINGS_FILE` | `permissions.allow` |
| Codex | `~/.codex/rules/default.rules` | `CODEX_RULES_FILE` | `prefix_rule()` |
| Gemini | `~/.gemini/settings.json` | `GEMINI_SETTINGS_FILE` | `tools.allowed` |

Claude Code and Gemini sandbox config requires `jq`.

## Commands

| Command | Description |
|---------|-------------|
| `open` | Open a new channel, prints channel ID |
| `send <id> <message>` | Send a message to a channel |
| `read <id>` | Read the latest message from a channel |
| `log <id>` | Show all messages in a channel |
| `wait <id> [--timeout <duration>] [--tolerance <duration>]` | Wait for the next message on a channel. `--tolerance` defines a lookback window: if a message was sent within the last `<duration>`, it is returned immediately without waiting. |
| `close <id>` | Close a channel and discard its history |

## Project Structure

```
main.go                  — entry point
Makefile                 — build, test, and agent installation targets
internal/store/store.go  — filesystem-backed channel storage
internal/cli/            — CLI dispatcher and command handlers
docs/sprints/            — sprint planning documents
```

## Conventions

- Go standard library only — no external dependencies
- Silent stdout on success for mutating commands (`send`, `close`)
- Errors to stderr, non-zero exit code
- Channel IDs: 8-character lowercase hex
- Storage: `~/.msgbus/channels/<id>/messages.jsonl`
- Override storage with `MSGBUS_DATA_DIR` env var
- Tests must use `MSGBUS_DATA_DIR` to avoid touching `~/.msgbus/`

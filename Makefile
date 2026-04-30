.PHONY: build test vet clean install install-agents uninstall-agents test-docker

# Agent config file defaults (overridable via env vars)
CLAUDE_FILE  ?= $(HOME)/.claude/CLAUDE.md
CODEX_FILE   ?= $(HOME)/.codex/AGENTS.md
GEMINI_FILE  ?= $(HOME)/.gemini/GEMINI.md
OPENCODE_FILE ?= $(HOME)/.config/opencode/AGENTS.md

# Marker used for idempotent install/uninstall
BEGIN_MARKER := <!-- msgbus:begin -->
END_MARKER   := <!-- msgbus:end -->

# The instruction block to inject
define MSGBUS_BLOCK
<!-- msgbus:begin -->
## msgbus

If you need to communicate with another agent, open a msgbus channel (`msgbus open` prints an 8-char ID). If you are given a msgbus channel ID, read it to check for messages.

- `msgbus send <id> <message>` — send a message (silent on success)
- `msgbus read <id>` — print the latest message
- `msgbus log <id>` — print timestamped history
<!-- msgbus:end -->
endef
export MSGBUS_BLOCK

build:
	go build -o msgbus .

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -f msgbus

install:
	go install .

test-docker:
	bash test/docker/run.sh

install-agents:
	@# Claude Code
	@$(call install_agent,$(CLAUDE_FILE),CLAUDE_FILE,Claude Code)
	@# Codex
	@$(call install_agent,$(CODEX_FILE),CODEX_FILE,Codex)
	@# Gemini
	@$(call install_agent,$(GEMINI_FILE),GEMINI_FILE,Gemini)
	@# OpenCode
	@$(call install_agent,$(OPENCODE_FILE),OPENCODE_FILE,OpenCode)

uninstall-agents:
	@# Claude Code
	@$(call uninstall_agent,$(CLAUDE_FILE),Claude Code)
	@# Codex
	@$(call uninstall_agent,$(CODEX_FILE),Codex)
	@# Gemini
	@$(call uninstall_agent,$(GEMINI_FILE),Gemini)
	@# OpenCode
	@$(call uninstall_agent,$(OPENCODE_FILE),OpenCode)

# install_agent(file, env_var_name, display_name)
# If env var override is set, skip the directory check.
define install_agent
	@if [ "$(origin $(2))" = "command line" ] || [ "$(origin $(2))" = "environment" ]; then \
		dir_ok=true; \
	elif [ -d "$(dir $(1))" ]; then \
		dir_ok=true; \
	else \
		dir_ok=false; \
	fi; \
	if [ "$$dir_ok" = "false" ]; then \
		echo "$(3): skipped (directory not found)"; \
	elif [ -f "$(1)" ] && grep -qF '$(BEGIN_MARKER)' "$(1)"; then \
		echo "$(3): skipped (already installed)"; \
	else \
		mkdir -p "$$(dirname '$(1)')"; \
		printf '%s\n' "$$MSGBUS_BLOCK" >> "$(1)"; \
		echo "$(3): installed"; \
	fi
endef

# uninstall_agent(file, display_name)
define uninstall_agent
	@if [ -f "$(1)" ] && grep -qF '$(BEGIN_MARKER)' "$(1)"; then \
		sed '/<!-- msgbus:begin -->/,/<!-- msgbus:end -->/d' "$(1)" > "$(1).tmp" && \
		mv "$(1).tmp" "$(1)"; \
		echo "$(2): removed"; \
	else \
		echo "$(2): not found"; \
	fi
endef

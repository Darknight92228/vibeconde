# VibeConde

**VibeProxy for Linux** — Use your Claude Code, ChatGPT, Gemini, and other AI subscriptions with any coding tool.

> Looking for VibeProxy on Linux? This is it. **VibeConde** is a native Linux implementation of [VibeProxy](https://github.com/automazeio/vibeproxy) (macOS), providing the same functionality for Linux users.

> ⚠️ **Beta Software**: VibeConde is currently in beta (**v0.1.13**). Some issues are expected. If you encounter problems, please [open an issue](https://github.com/Darknight92228/vibeconde/issues) — your feedback helps improve the project!

## What is this?

If you use [VibeProxy](https://github.com/automazeio/vibeproxy) on macOS to route AI requests through your existing subscriptions, **VibeConde is the equivalent for Linux**. It lets you use tools like [Factory CLI (Droid)](https://app.factory.ai), Cursor, Continue, and other AI coding assistants with your personal Claude Code Pro/Max, ChatGPT Plus/Pro, Gemini, Kimi, Qwen, Antigravity, xAI/Grok, Meta, and Z.AI accounts — no separate API keys required for OAuth providers.

```
Your AI Tool  →  VibeConde (localhost:8317)  →  Your Subscriptions
```

**Setup guides:**
- [Factory CLI Setup →](FACTORY_SETUP.md) — Use Factory Droids with your AI subscriptions
- [Try in Podman (Ubuntu)](#try-in-podman-ubuntu) — Clean Ubuntu/Debian container install

> **Formerly VibeConduit.** Binaries, systemd units, and XDG paths now use `vibeconde` (for example `~/.config/vibeconde/`). If you have an older install, move config/data from `vibeconduit` directories and reinstall with the new binary names.

## Features

- Proxy server for multiple AI services (Claude, ChatGPT/Codex, Gemini, Kimi, Qwen, Antigravity, GitHub Copilot, xAI/Grok, Meta/Muse, Z.AI GLM)
- Bundled backend: CLIProxyAPI **8.0.54**.
- Anthropic: Opus 5.5 / Sonnet 5.5 / Haiku 5.5 (current) and Opus 5 / Sonnet 5 / Fable 5.1 (one gen back). Older than Opus 5 is not recommended.
- Codex: GPT-6.1 Sol / Terra and GPT-6 Astra / Sol / Luna (current), GPT-5.6 Sol / Terra / Luna (one gen back). Older than GPT-5.6 is not recommended. Free plans get `gpt-6.1-terra` and `gpt-6-luna`, not Astra or Sol.
- xAI: Grok 4.7 (main) and Grok 4.6 (one gen back); `grok-4.7-build-fast` as a cheap sub-agent.
- Meta: Muse Spark 1.3 (`muse-spark-1.3`, 1M context) and Muse Wonder 1.0 (`muse-wonder-1.0`, `muse-wonder-full-1.0`) via `vibeconde login meta`. `-contributor` ids are cheaper, but Meta uses that traffic to improve its products.
- Extended thinking suffixes: Opus 5 / 5.5 and Fable 5 → adaptive `thinking.type`
- Copilot model aliases and multi-provider routing
- Multi-account support with round-robin distribution
- Background daemon with systemd user-service integration
- Command-line interface for management
- Optional system tray GUI
- Optional Vercel AI Gateway routing for Claude
- Optional Amp CLI integration (disabled by default)

## Requirements

- Linux (amd64 or arm64)
- Go 1.27+ (for building from source)
- systemd (optional, for service management)

## Installation

### Quick Install (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | bash
```

This will:
- Download the latest release for your architecture (`vibeconde-linux-amd64.tar.gz` or `vibeconde-linux-arm64.tar.gz`)
- Install `vibeconde` and `vibeconded` to `~/.local/bin`
- Install `cli-proxy-api-plus` under `~/.local/share/vibeconde/bin/`
- Ask whether to run VibeConde as a background service. On yes it creates and starts a systemd user service (`vibeconde.service`) that starts on boot, keeps running after you log out, and restarts if it stops

**Options:**
```bash
# Custom install location
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | INSTALL_DIR=/usr/local/bin bash

# Set up the background service without asking (or INSTALL_SYSTEMD=false to skip it)
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | INSTALL_SYSTEMD=true bash

# Install a specific version
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | VERSION=v0.1.13 bash
```

Run the installer as the user who will own VibeConde, logged in directly (for example over SSH, not with `su`), so it can reach that user's systemd. Keeping the service running after logout needs lingering; the installer enables it and asks for `sudo` only if needed.

If `~/.local/bin` is not on your `PATH`, the installer adds it to `~/.bashrc` (and `~/.zshrc` for zsh users) once, so `vibeconde` works in new terminals and in commands run over SSH. Set `MODIFY_PATH=false` to skip this; the uninstaller removes it.

**Update:**
```bash
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/update.sh | bash
```

Installs the latest release only if it is newer, keeps your config and logins, and restarts the daemon or service. Use `| VERSION=v0.1.13 bash` for a specific version or `| FORCE=true bash` to reinstall.

**Uninstall:**
```bash
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/uninstall.sh | bash
```

### Try in Podman (Ubuntu)

Useful for a clean Ubuntu install without touching the host. Example with Ubuntu 24.04:

```bash
# Start a long-running Ubuntu container
podman pull docker.io/library/ubuntu:24.04
podman rm -f vibeconde-ubuntu 2>/dev/null || true
podman run -d --name vibeconde-ubuntu --hostname vibeconde-ubuntu \
  docker.io/library/ubuntu:24.04 sleep infinity

# Enter the container
podman exec -it vibeconde-ubuntu bash
```

Inside the container:

```bash
apt-get update && apt-get install -y curl ca-certificates

# Skip systemd inside containers (no user session bus)
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | INSTALL_SYSTEMD=false bash

export PATH="$HOME/.local/bin:$PATH"
vibeconde version
vibeconde start
vibeconde status

# Optional smoke check
curl -s http://127.0.0.1:8317/
```

When finished on the host:

```bash
podman stop vibeconde-ubuntu
# or remove entirely:
podman rm -f vibeconde-ubuntu
```

> Debian works the same way (`docker.io/library/debian:trixie`). OAuth logins that need a browser are awkward in a headless container — use the host (or forward a display) for `vibeconde login …`.

### From Source

```bash
# Clone the repository
git clone https://github.com/Darknight92228/vibeconde.git
cd vibeconde

# Download the CLIProxyAPI binary (required; same upstream as VibeProxy)
make download-binary

# Build
make build

# Install to /usr/local (includes binary)
sudo make install

# Or install to a custom location
make install PREFIX=$HOME/.local
```

### What Gets Installed

| Binary / asset | Role |
|----------------|------|
| `vibeconded` | Background daemon |
| `vibeconde` | CLI |
| `vibeconde-tray` | Optional system tray (build with `make build-tray`; not installed by `install.sh`) |
| `cli-proxy-api-plus` | Proxy backend (CLIProxyAPI), under `$PREFIX/share/vibeconde/bin/` or `~/.local/share/vibeconde/bin/` |

### Systemd Service (Optional)

`install.sh` sets this up for you. For a source build:

```bash
# Install the systemd user service
make install-systemd

# Enable and start the service
systemctl --user daemon-reload
systemctl --user enable vibeconde
systemctl --user start vibeconde
```

## Usage

### CLI Commands

```bash
# Start the daemon
vibeconde start

# Check status
vibeconde status

# View logs
vibeconde logs
vibeconde logs -f  # Follow mode

# Stop the proxy (the daemon keeps running)
vibeconde stop

# Login to services (OAuth / device code / API key)
vibeconde login claude
vibeconde login codex
vibeconde login kimi
vibeconde login antigravity
vibeconde login xai   # device flow; alias: grok
vibeconde login meta  # device flow; aliases: muse, muse-code, muse-spark
vibeconde login zai --api-key YOUR_ZAI_KEY
# Copilot / Gemini / Qwen: the bundled backend has no login flags for these, so
# new logins are refused with a clear message. Existing auth files in
# ~/.cli-proxy-api still work.

# Logout
vibeconde logout claude
vibeconde logout codex <account>
vibeconde logout xai

# Z.AI GLM key management
vibeconde zai add YOUR_ZAI_KEY
vibeconde zai list
vibeconde zai remove <id>

# Enable / disable providers (affects merged backend config)
vibeconde provider list
vibeconde provider enable claude
vibeconde provider disable codex
vibeconde provider key-add my-provider YOUR_API_KEY

# List accounts
vibeconde accounts

# Show version
vibeconde version
```

### Running in Foreground

```bash
# For debugging
vibeconde start -f
```

## Configuration

Configuration is stored in `~/.config/vibeconde/config.yaml`:

```yaml
server:
  proxy_port: 8317      # ThinkingProxy listens here
  backend_port: 8318    # CLIProxyAPI listens here
  bind_address: "127.0.0.1"

thinking:
  hard_token_cap: 32000
  minimum_headroom: 1024
  headroom_ratio: 0.1

# Optional: per-provider enable toggles (mirrors VibeProxy)
providers:
  enabled:
    claude: true
    codex: true
    gemini: true
    kimi: true
    qwen: true
    github-copilot: true
    antigravity: true
    xai: true
    meta: true
    zai: true

# Optional: route Claude requests via Vercel AI Gateway
vercel:
  enabled: false
  api_key: ""

process:
  graceful_timeout: 2s
  kill_orphans_on_start: true

# Security limits for the proxy
limits:
  max_body_size: 104857600    # 100MB max request body
  read_timeout: 30s           # Initial request read timeout
  write_timeout: 5m           # Response streaming timeout
  backend_timeout: 10s        # Backend connection timeout

# Amp CLI integration (disabled by default for security)
amp:
  enabled: false                          # Must be explicitly enabled
  upstream_url: "https://ampcode.com"     # Amp API endpoint
  restrict_management_to_localhost: true  # Only allow Amp API from localhost

logging:
  max_lines: 1000     # In-memory log buffer size
```

At startup, VibeConde composes the CLIProxyAPI backend config into `~/.cli-proxy-api/merged-config.yaml` from:
bundled `config.yaml`, optional `~/.config/vibeconde/proxy-config.yaml`, Z.AI / custom provider keys, and `providers.enabled`.

### Client Versions

The backend identifies itself upstream as the official CLIs:

| CLI | Version | Set by |
|-----|---------|--------|
| Grok | latest `@xai-official/grok` | Backend, refreshed from npm every 3 hours |
| Claude Code | `2.1.318` | Bundled `config.yaml` |
| Codex | `0.166.0` | Bundled `config.yaml` |

To override Claude or Codex, set the same keys in `~/.config/vibeconde/proxy-config.yaml`. They merge over the bundled config:

```yaml
upstream:
  claude:
    header-defaults:
      user-agent: "claude-cli/2.1.318 (external, cli)"
oauth:
  providers:
    codex:
      header-defaults:
        user-agent: "codex-tui/0.166.0 (Mac OS 26.5.2; arm64) iTerm.app/3.6.11 (codex-tui; 0.166.0)"
```

### Security Notes

- **bind_address**: Default `127.0.0.1` only accepts local connections. Setting to `0.0.0.0` exposes the proxy to the network.
- **amp.enabled**: Disabled by default. Enabling allows forwarding requests to ampcode.com.
- **amp.restrict_management_to_localhost**: When enabled, Amp management API requests are only accepted from localhost even if bound to `0.0.0.0`.
- **vercel.api_key**: Stored in plaintext in `config.yaml`. Keep that file private.

## Extended Thinking

Use model name suffixes to enable extended thinking for Claude models:

```
claude-opus-5-5-thinking-10000
claude-opus-5-thinking-10000
```

This will:
1. Strip the `-thinking-NUMBER` suffix
2. Add `{"thinking": {"type": "adaptive"}}` for Opus 4.6+, Opus 5 / 5.5, and Fable 5 (no `budget_tokens`). Other Claude models get `{"type": "enabled"}` with `budget_tokens`.
3. Add the `anthropic-beta: interleaved-thinking-2025-05-14` header

Recommended Factory ids: current + one generation back only (see FACTORY_SETUP.md). Cheap/fast ids (`gpt-6-luna`, `grok-4.7-build-fast`) are for sub-agents, not main agents.

GPT-6 Luna effort is a suffix on the same id, not extra models: `gpt-6-luna(low|medium|high|xhigh|max)` (no `none` in CLIProxyAPI 8.0.54). VibeConde forwards the suffix; Codex may still reject a tier for your plan.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                      vibeconded                         │
│  ┌─────────────┐  ┌──────────────┐  ┌───────────────┐   │
│  │ IPC Server  │  │ThinkingProxy │  │ ProcessManager│   │
│  │ (socket)    │  │ (port 8317)  │  │               │   │
│  └──────┬──────┘  └───────┬──────┘  └───────┬───────┘   │
└─────────┼─────────────────┼─────────────────┼───────────┘
          │                 │                 │
          │                 ▼                 ▼
┌─────────┴──────┐  ┌──────────────┐  ┌──────────────────┐
│ vibeconde      │  │ CLIProxyAPI  │  │ ~/.cli-proxy-api │
│ (CLI)          │  │ (port 8318)  │  │ (auth files)     │
└────────────────┘  └──────────────┘  └──────────────────┘
```

## File Locations

| Purpose | Path |
|---------|------|
| Configuration | `~/.config/vibeconde/config.yaml` |
| Optional proxy overrides | `~/.config/vibeconde/proxy-config.yaml` |
| Auth credentials | `~/.cli-proxy-api/` |
| Merged backend config | `~/.cli-proxy-api/merged-config.yaml` |
| Logs | `~/.local/state/vibeconde/` |
| Runtime (socket, PID) | `$XDG_RUNTIME_DIR/vibeconde/` |
| Binary data | `~/.local/share/vibeconde/` |

## Development

```bash
# Build daemon + CLI
make build

# Build tray (needs GTK / appindicator libs)
make build-tray

# Run tests
make test

# Linux-server contract tests (run after a VibeProxy / CLIProxyAPI bump)
make test-regression

# Format code
make fmt

# Run daemon in foreground for debugging
make run-daemon
```

Go module: `github.com/Darknight92228/vibeconde`

## Changelog

### v0.1.13

- `install.sh` adds `~/.local/bin` to `PATH` in `~/.bashrc` (and `~/.zshrc` for zsh users) when it is missing, instead of only printing a warning. The `~/.bashrc` entry goes first, so commands run over plain `ssh host vibeconde ...` also find it. It is added once, skipped with `MODIFY_PATH=false`, and removed by `uninstall.sh`.

### v0.1.12

- One failed request no longer blocks a whole provider. The bundled backend config sets `routing.cooldown.transient-error-cooldown-seconds: -1`, so a transient upstream error (408/5xx, or a request too large to buffer for a retry) no longer pauses the login for 60 seconds. With a single login, that pause made every model on the provider return `auth_unavailable` until it ended.

### v0.1.11

- `install.sh` asks whether to run VibeConde as a background service. On yes it creates, enables and starts the systemd user service, enables lingering so it survives logout and reboot, and replaces a daemon started by hand. An existing service is refreshed on every install or update without asking.
- New `update.sh` updates to the latest release (or `VERSION`), skips the download when already current, and restarts the daemon or service.
- The service restarts on any exit (`Restart=always`), and the daemon now exits when it cannot listen on its bind address instead of running without the proxy. A bind address that appears late, such as a Docker bridge IP after boot, is picked up on the next restart.
- `install.sh` finds the latest version from the `releases/latest` redirect instead of the GitHub API, so installs from shared servers no longer fail with `403`.

### v0.1.10

- Logins that redirect to `localhost` (Claude, Codex, Antigravity) print the `ssh -L` tunnel command needed when the browser is on another machine.
- `install.sh` retries while a new release's files are still publishing, and restarts a running daemon so updates take effect.
- `vibeconde stop` now says what it does: it stops the proxy and leaves the daemon running.
- The daemon cancels an active login on shutdown, so it cannot keep holding the callback port.

### v0.1.9

- `vibeconde login <service>` prints the login URL in the terminal for every provider, plus the user code on device flows, so there is no need to search the logs.
- A login that fails early now shows the backend error instead of reporting success.
- Starting a login again waits for the previous attempt to exit, so its callback port is free.

### v0.1.8

- Add Meta as a provider: `vibeconde login meta` (aliases `muse`, `muse-code`, `muse-spark`), tray entry, provider toggle. Latest model is `muse-spark-1.3`.
- Show the Meta device-flow URL and code at login, sharing the xAI device-flow handling.

### v0.1.7

- Bundled backend (CLIProxyAPI 8.0.54) refreshes the Grok CLI client version from npm itself (now 1.0.70), fixing the "old Grok CLI" warning.
- Pin Claude Code (`claude-cli/2.1.318`) and Codex (`codex-tui/0.166.0`) client identities in the bundled config; regression test keeps them through config composition.

### v0.1.6

- Bundle CLIProxyAPI **8.0.54** (was 7.3.17); build with Go 1.27, CI lint on golangci-lint v2.
- Refuse Copilot / Gemini / Qwen login with a clear message when the bundled backend does not define the flag.
- Fix a panic when the IPC client closes while notifications are streaming, and a data race / double `Wait` in the backend process manager.

### v0.1.5

- Bundle CLIProxyAPI **7.3.17** (aligned with VibeProxy 1.8.311).
- Keep the Linux control plane: XDG paths, Unix IPC, systemd user unit, config composer, ThinkingProxy on `:8317`.
- Add `make test-regression` / `test/regression` contracts for version bumps.
- Login flags in this CLIProxyAPI: `-claude-login`, `-codex-login`, `-kimi-login`, `-antigravity-login`, `-xai-login`. Z.AI stays API-key. Copilot / Gemini / Qwen *new* OAuth logins are not in 7.3; existing `~/.cli-proxy-api` files still route.
- Document 7.3.17 catalog names: `claude-opus-5-5`, `gpt-6-astra` / `gpt-6-sol` / `gpt-6-luna`, `grok-4.7`. DeepSeek V4.1 (`deepseek-flash`) is custom-provider only.

## License

MIT License - see [LICENSE](LICENSE).

## Acknowledgments

VibeConde is the Linux port/equivalent of [VibeProxy](https://github.com/automazeio/vibeproxy) for macOS by Automaze, Ltd. Built on top of [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI).

## See Also

- [Factory CLI Setup](FACTORY_SETUP.md) — Step-by-step Factory (Droid) configuration
- [VibeProxy](https://github.com/automazeio/vibeproxy) — The original macOS app (if you're on Mac, use this instead)
- [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) — The underlying proxy engine
- [Factory CLI](https://docs.factory.ai/cli) — AI coding assistant that works great with VibeConde

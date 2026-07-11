# VibeConduit

**VibeProxy for Linux** — Use your Claude Code, ChatGPT, Gemini, and other AI subscriptions with any coding tool.

> Looking for VibeProxy on Linux? This is it. VibeConduit is a native Linux implementation of [VibeProxy](https://github.com/automazeio/vibeproxy) (macOS), providing the same functionality for Linux users.

> ⚠️ **Beta Software**: VibeConduit is currently in beta. Some issues are expected. If you encounter problems, please [open an issue](https://github.com/Darknight92228/vibeconde/issues) — your feedback helps improve the project!

## What is this?

If you use [VibeProxy](https://github.com/automazeio/vibeproxy) on macOS to route AI requests through your existing subscriptions, **VibeConduit is the equivalent for Linux**. It lets you use tools like [Factory CLI (Droid)](https://app.factory.ai), Cursor, Continue, and other AI coding assistants with your personal Claude Code Pro/Max, ChatGPT Plus/Pro, Gemini, Qwen, and Antigravity accounts — no separate API keys required.

```
Your AI Tool  →  VibeConduit (localhost:8317)  →  Your Subscriptions
```

## Features

- Proxy server for multiple AI services (Claude, ChatGPT/Codex, Gemini, Qwen, Antigravity, GitHub Copilot)
- Latest Anthropic models (Opus 4.7, Sonnet 4.6) via up-to-date CLIProxyAPI
- Extended thinking support for Claude models via model name suffixes (adaptive for Opus 4.6/4.7)
- Copilot model aliases (`ghcp-op-46`, `ghcp-son-46`, `ghcp-haik-45`)
- Multi-account support with round-robin distribution
- Background daemon with systemd integration
- Command-line interface for management
- System tray GUI (optional)

## Requirements

- Linux (amd64 or arm64)
- Go 1.22+ (for building from source)
- systemd (optional, for service management)

## Installation

### Quick Install (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | bash
```

This will:
- Download the latest release for your architecture
- Install binaries to `~/.local/bin`
- Set up a systemd user service

**Options:**
```bash
# Custom install location
INSTALL_DIR=/usr/local/bin curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | bash

# Skip systemd service setup
INSTALL_SYSTEMD=false curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | bash

# Install specific version
VERSION=v0.1.0 curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | bash
```

**Uninstall:**
```bash
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/uninstall.sh | bash
```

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

- `vibeconduitd` - Background daemon
- `vibeconduit` - CLI tool
- `cli-proxy-api-plus` - Proxy backend binary (CLIProxyAPI, in `$PREFIX/share/vibeconduit/bin/`)

### Systemd Service (Optional)

```bash
# Install the systemd user service
make install-systemd

# Enable and start the service
systemctl --user daemon-reload
systemctl --user enable vibeconduit
systemctl --user start vibeconduit
```

## Usage

### CLI Commands

```bash
# Start the daemon
vibeconduit start

# Check status
vibeconduit status

# View logs
vibeconduit logs
vibeconduit logs -f  # Follow mode

# Stop the daemon
vibeconduit stop

# Login to services (OAuth)
vibeconduit login claude
vibeconduit login codex
vibeconduit login copilot
vibeconduit login gemini
vibeconduit login kimi
vibeconduit login qwen --email you@example.com
vibeconduit login antigravity

# Z.AI GLM (API key, not OAuth)
vibeconduit login zai --api-key YOUR_ZAI_KEY
# or:
vibeconduit zai add YOUR_ZAI_KEY
vibeconduit zai list
vibeconduit zai remove <id>

# Enable / disable providers (writes oauth-excluded-models into merged backend config)
vibeconduit provider list
vibeconduit provider enable claude
vibeconduit provider disable codex
vibeconduit provider key-add my-provider YOUR_API_KEY

# List accounts
vibeconduit accounts

# Show version
vibeconduit version
```

### Running in Foreground

```bash
# For debugging
vibeconduit start -f
```

## Configuration

Configuration is stored in `~/.config/vibeconduit/config.yaml`:

```yaml
server:
  proxy_port: 8317      # ThinkingProxy listens here
  backend_port: 8318    # CLIProxyAPI listens here
  bind_address: "127.0.0.1"

thinking:
  hard_token_cap: 32000
  minimum_headroom: 1024
  headroom_ratio: 0.1

# Optional: per-provider enable toggles (mirrors vibeproxy)
providers:
  enabled:
    claude: true
    codex: true
    gemini: true
    kimi: true
    qwen: true
    github-copilot: true
    antigravity: true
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

At startup, VibeConduit composes the CLIProxyAPI backend config into `~/.cli-proxy-api/merged-config.yaml` from:
bundled `config.yaml`, optional `~/.config/vibeconduit/proxy-config.yaml`, Z.AI / custom provider keys, and `providers.enabled`.

### Security Notes

- **bind_address**: Default `127.0.0.1` only accepts local connections. Setting to `0.0.0.0` exposes the proxy to the network.
- **amp.enabled**: Disabled by default. Enabling allows forwarding requests to ampcode.com.
- **amp.restrict_management_to_localhost**: When enabled, Amp management API requests are only accepted from localhost even if bound to `0.0.0.0`.

## Extended Thinking

Use model name suffixes to enable extended thinking for Claude models:

```
claude-sonnet-4-6-thinking-5000
claude-opus-4-7-thinking-10000
```

This will:
1. Strip the `-thinking-NUMBER` suffix
2. Add thinking parameters:
   - Opus 4.6 / 4.7 → `{"thinking": {"type": "adaptive"}}`
   - Older Claude models → `{"thinking": {"type": "enabled", "budget_tokens": N}}`
3. Add the `anthropic-beta: interleaved-thinking-2025-05-14` header

Antigravity Claude models (`gemini-claude-*-thinking`) pass through with the beta header; numeric suffixes keep the `-thinking` suffix for the backend.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                     vibeconduitd                         │
│  ┌─────────────┐  ┌──────────────┐  ┌───────────────┐  │
│  │ IPC Server  │  │ThinkingProxy │  │ ProcessManager│  │
│  │ (socket)    │  │ (port 8317)  │  │               │  │
│  └──────┬──────┘  └───────┬──────┘  └───────┬───────┘  │
└─────────┼─────────────────┼─────────────────┼──────────┘
          │                 │                 │
          │                 ▼                 ▼
┌─────────┴────┐    ┌──────────────┐  ┌──────────────────┐
│ vibeconduit  │    │CLIProxyAPI   │  │ ~/.cli-proxy-api │
│ (CLI)        │    │(port 8318)   │  │ (auth files)     │
└──────────────┘    └──────────────┘  └──────────────────┘
```

## File Locations

| Purpose | Path |
|---------|------|
| Configuration | `~/.config/vibeconduit/config.yaml` |
| Auth credentials | `~/.cli-proxy-api/` |
| Logs | `~/.local/state/vibeconduit/` |
| Runtime (socket, PID) | `$XDG_RUNTIME_DIR/vibeconduit/` |
| Binary data | `~/.local/share/vibeconduit/` |

## Development

```bash
# Build
make build

# Run tests
make test

# Format code
make fmt

# Run daemon in foreground for debugging
make run-daemon
```

## License

MIT License - see [LICENSE](LICENSE).

## Acknowledgments

VibeConduit is the Linux port/equivalent of [VibeProxy](https://github.com/automazeio/vibeproxy) for macOS by Automaze, Ltd. Built on top of [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI).

## See Also

- [VibeProxy](https://github.com/automazeio/vibeproxy) - The original macOS app (if you're on Mac, use this instead)
- [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) - The underlying proxy engine
- [Factory CLI](https://docs.factory.ai/cli) - AI coding assistant that works great with VibeConduit

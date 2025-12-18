# Using Factory AI with VibeConduit (Linux)

A simplified guide for using Factory CLI (Droid) with your personal Claude and ChatGPT subscriptions through VibeConduit on Linux.

## What is This?

This guide shows you how to use [Factory CLI](https://app.factory.ai/r/FM8BJHFQ) with your personal Claude Code Pro/Max and ChatGPT Plus/Pro subscriptions instead of paying for separate API access. VibeConduit acts as a bridge that handles authentication and routing automatically.

**How it works:**

```
Factory CLI  →  VibeConduit  →  [OAuth Authentication]  →  Claude / ChatGPT APIs
```

VibeConduit manages OAuth tokens, auto-refreshes them, routes requests, and handles API format conversion — all automatically in the background.

## Prerequisites

- Linux (tested on Ubuntu 22.04+, Debian 12+, Fedora 38+)
- Go 1.21+ (for building from source)
- Active **Claude Code Pro/Max** subscription for Anthropic access
- Active **ChatGPT Plus/Pro** subscription for OpenAI Codex access
- **Google account** for Antigravity access (provides Gemini 3 Pro models - optional)
- **Google Cloud account** with Gemini API access for Gemini 2.x models (optional)
- Factory CLI installed: `curl -fsSL https://app.factory.ai/cli | sh`

## Step 1: Install VibeConduit

### Option A: Build from Source

```bash
# Clone the repository
git clone https://github.com/rvbiljouw/vibeconduit.git
cd vibeconduit

# Download the CLIProxyAPIPlus binary
make download-binary

# Build VibeConduit
make build

# Install to ~/.local/bin (or /usr/local/bin with sudo)
make install PREFIX=$HOME/.local

# Install systemd user service (optional, for auto-start)
make install-systemd
```

### Option B: Install from Release

```bash
# Download the latest release
curl -LO https://github.com/rvbiljouw/vibeconduit/releases/latest/download/vibeconduit-amd64.tar.gz
tar xzf vibeconduit-amd64.tar.gz
cd vibeconduit

# Install
sudo make install
```

## Step 2: Start the Daemon

```bash
# Start the daemon (runs in background)
vibeconduitd &

# Or use systemd (if installed)
systemctl --user start vibeconduit
systemctl --user enable vibeconduit  # Auto-start on login
```

Verify it's running:

```bash
vibeconduit status
```

You should see:
```
Status: Running
  PID: 12345
  Proxy Port: 8317
  Backend Port: 8318
  Version: 1.0.0
```

## Step 3: Connect Your Accounts

Use the CLI to authenticate with each service:

### Claude Code (Required for Claude models)

```bash
vibeconduit login claude
```

Your browser will open for authentication. Complete the login process.

### Codex (Required for GPT models)

```bash
vibeconduit login codex
```

Follow the browser authentication process.

### GitHub Copilot (Optional)

```bash
vibeconduit login copilot
```

A device code will be copied to your clipboard. Paste it in the browser to authenticate.

### Gemini (Optional - for Gemini 2.x models)

```bash
vibeconduit login gemini
```

Sign in with your Google account and select a Google Cloud project.

### Antigravity (Optional - for Gemini 3 Pro)

```bash
vibeconduit login antigravity
```

Sign in with your Google account to access Gemini 3 Pro models.

### Qwen (Optional)

```bash
vibeconduit login qwen --email your@email.com
```

### Verify Your Accounts

```bash
vibeconduit accounts
```

You should see your connected accounts:
```
Authenticated Accounts (3 total)
--------------------------------------------------

Claude Code:
  - your@email.com (active)

Codex:
  - your@email.com (active)

Gemini:
  - your@gmail.com (active)
```

## Step 4: Configure Factory CLI

Edit your Factory configuration file at `~/.factory/config.json`:

```json
{
  "custom_models": [
    {
      "model_display_name": "CC: Opus 4.5 (High)",
      "model": "claude-opus-4-5-20251101-thinking-32000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Opus 4.5 (Medium)",
      "model": "claude-opus-4-5-20251101-thinking-10000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Opus 4.5 (Low)",
      "model": "claude-opus-4-5-20251101-thinking-4000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Opus 4.5",
      "model": "claude-opus-4-5-20251101",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Sonnet 4.5",
      "model": "claude-sonnet-4-5-20250929",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Sonnet 4.5 (Low)",
      "model": "claude-sonnet-4-5-20250929-thinking-4000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Sonnet 4.5 (Medium)",
      "model": "claude-sonnet-4-5-20250929-thinking-10000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Sonnet 4.5 (High)",
      "model": "claude-sonnet-4-5-20250929-thinking-32000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },

    {
      "model_display_name": "GPT-5.1 Codex",
      "model": "gpt-5.1-codex",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.1 Codex (High)",
      "model": "gpt-5.1-codex(high)",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.1 Codex Max",
      "model": "gpt-5.1-codex-max",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.1",
      "model": "gpt-5.1",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.2",
      "model": "gpt-5.2",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.2 Codex",
      "model": "gpt-5.2-codex",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Gemini 3 Pro",
      "model": "gemini-3-pro-preview",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Gemini 2.5 Pro",
      "model": "gemini-2.5-pro",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Gemini 2.5 Flash",
      "model": "gemini-2.5-flash",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },

    {
      "model_display_name": "Qwen3 Coder Plus",
      "model": "qwen3-coder-plus",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Qwen3 Coder Flash",
      "model": "qwen3-coder-flash",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    }
  ]
}
```

## Step 5: Use Factory CLI

1. **Launch Factory CLI**:
   ```bash
   droid
   ```

2. **Select your model**:
   ```
   /model
   ```
   Then choose from your configured models.

3. **Start coding!** Factory will route all requests through VibeConduit.

## CLI Reference

```bash
# Daemon control
vibeconduit start              # Start the proxy
vibeconduit stop               # Stop the proxy
vibeconduit status             # Check status

# Account management
vibeconduit accounts           # List all accounts
vibeconduit login <service>    # Login to a service
vibeconduit logout <service>   # Logout from a service

# Logs
vibeconduit logs               # View recent logs
vibeconduit logs -f            # Follow logs in real-time
```

## Available Models

### Claude Models
- `claude-opus-4-5-20251101` - Claude Opus 4.5 (Most powerful)
- `claude-sonnet-4-5-20250929` - Claude 4.5 Sonnet
- **Extended Thinking**: Append `-thinking-NUMBER` for thinking tokens
  - `-thinking-4000` - "Think" mode
  - `-thinking-10000` - "Think harder" mode
  - `-thinking-32000` - "Ultra think" mode

### OpenAI Models
- `gpt-5.2`, `gpt-5.2-codex` - Latest GPT models
- `gpt-5.1`, `gpt-5.1-codex`, `gpt-5.1-codex-max`
- **Reasoning Control**: Use `(low)`, `(medium)`, `(high)`, `(xhigh)` suffix

### Gemini Models
- `gemini-3-pro-preview` - Gemini 3 Pro (via Antigravity)
- `gemini-2.5-pro`, `gemini-2.5-flash` - Gemini 2.x (via Gemini CLI)

### Qwen Models
- `qwen3-coder-plus`, `qwen3-coder-flash`

## Troubleshooting

### Check Service Status

```bash
# Is the daemon running?
vibeconduit status

# Check logs for errors
vibeconduit logs

# Test the proxy endpoint
curl http://localhost:8317/
```

### Common Issues

| Problem | Solution |
|---------|----------|
| "Daemon not running" | Run `vibeconduitd &` or `systemctl --user start vibeconduit` |
| "No accounts found" | Run `vibeconduit login <service>` |
| Factory 404 errors | Ensure VibeConduit is running on port 8317 |
| Authentication expired | Run `vibeconduit logout <service>` then `vibeconduit login <service>` |

### Systemd Service

```bash
# Check service status
systemctl --user status vibeconduit

# View service logs
journalctl --user -u vibeconduit -f

# Restart service
systemctl --user restart vibeconduit
```

## System Tray (Optional)

If you prefer a GUI, install the system tray app:

```bash
# Install GTK development libraries first
sudo apt install libayatana-appindicator3-dev  # Debian/Ubuntu
sudo dnf install libayatana-appindicator-gtk3-devel  # Fedora

# Build the tray app
make build-tray

# Run it
./bin/vibeconduit-tray

# Install autostart
make install-autostart
```

## File Locations

| File | Location |
|------|----------|
| Config | `~/.config/vibeconduit/config.yaml` |
| Auth tokens | `~/.cli-proxy-api/*.json` |
| PID file | `$XDG_RUNTIME_DIR/vibeconduit/vibeconduit.pid` |
| Socket | `$XDG_RUNTIME_DIR/vibeconduit/vibeconduit.sock` |
| Binary data | `~/.local/share/vibeconduit/` |

## Security

- All authentication tokens are stored locally in `~/.cli-proxy-api/`
- Token files are secured with proper permissions (0600)
- VibeConduit only binds to localhost (127.0.0.1)
- All upstream traffic uses HTTPS
- Tokens are auto-refreshed before expiration

---

> **Warning**: By using VibeConduit, you acknowledge that this approach may violate the Terms of Service of AI model providers. You assume all risks. See the [macOS version disclaimer](https://github.com/automazeio/vibeproxy) for full details.

---

## Acknowledgments

VibeConduit is inspired by [VibeProxy](https://github.com/automazeio/vibeproxy) for macOS, built on top of [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI).

## References

- **CLIProxyAPI**: https://github.com/router-for-me/CLIProxyAPI
- **VibeProxy (macOS)**: https://github.com/automazeio/vibeproxy
- **Factory CLI**: https://docs.factory.ai/cli

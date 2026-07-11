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
- **Google account** for Antigravity access (provides Gemini 3.1/3 Pro models - optional)
- **GitHub Copilot** subscription for Copilot model access (optional) — Claude, GPT, and Gemini via GitHub's API
- **Google Cloud account** with Gemini API access for Gemini 2.x models (optional)
- Factory CLI installed: `curl -fsSL https://app.factory.ai/cli | sh`

## Step 1: Install VibeConduit

### Option A: Build from Source

```bash
# Clone the repository
git clone https://github.com/Darknight92228/vibeconde.git
cd vibeconde

# Download the CLIProxyAPI binary (same upstream as VibeProxy)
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
curl -LO https://github.com/Darknight92228/vibeconde/releases/latest/download/vibeconduit-amd64.tar.gz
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

Provides access to Claude Opus 4.6, Sonnet 4.6, Haiku 4.5, GPT-5.5, GPT-5.3-Codex, and Gemini 3.1/3 Pro via GitHub's API.

### Gemini (Optional - for Gemini 2.x models)

```bash
vibeconduit login gemini
```

Sign in with your Google account and select a Google Cloud project.

### Antigravity (Optional - for Gemini 3.1/3 Pro and gemini-claude-*)

```bash
vibeconduit login antigravity
```

Sign in with your Google account to access Gemini 3.1/3 Pro and Claude-via-Antigravity models.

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
      "model_display_name": "CC: Opus 4.7 (High)",
      "model": "claude-opus-4-7-thinking-32000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Opus 4.7 (Medium)",
      "model": "claude-opus-4-7-thinking-10000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Opus 4.7 (Low)",
      "model": "claude-opus-4-7-thinking-4000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Opus 4.7",
      "model": "claude-opus-4-7",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },    
    {
      "model_display_name": "CC: Sonnet 4.6",
      "model": "claude-sonnet-4-6",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Sonnet 4.6 (Low)",
      "model": "claude-sonnet-4-6-thinking-4000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Sonnet 4.6 (Medium)",
      "model": "claude-sonnet-4-6-thinking-10000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Sonnet 4.6 (High)",
      "model": "claude-sonnet-4-6-thinking-32000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },

    {
      "model_display_name": "AG: Opus 4.6 Thinking",
      "model": "gemini-claude-opus-4-6-thinking",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "AG: Sonnet 4.6 Thinking",
      "model": "gemini-claude-sonnet-4-6-thinking",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "AG: Sonnet 4.6",
      "model": "gemini-claude-sonnet-4-6",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },

    {
      "model_display_name": "GH: Opus 4.6 (via Copilot)",
      "model": "claude-opus-4.6",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GH: Sonnet 4.6 (via Copilot)",
      "model": "claude-sonnet-4.6",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GH: Haiku 4.5 (via Copilot)",
      "model": "claude-haiku-4.5",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GH: GPT-5.3-Codex (via Copilot)",
      "model": "gpt-5.3-codex",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GH: Gemini 3.1 Pro (via Copilot)",
      "model": "gemini-3.1-pro-preview",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },

    {
      "model_display_name": "GPT-5.3 Codex",
      "model": "gpt-5.3-codex",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.3 Codex (High)",
      "model": "gpt-5.3-codex(high)",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.3 Codex Spark",
      "model": "gpt-5.3-codex-spark",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.5",
      "model": "gpt-5.5",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.5 (Low)",
      "model": "gpt-5.5(low)",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.5 (High)",
      "model": "gpt-5.5(high)",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.4",
      "model": "gpt-5.4",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.4 (High)",
      "model": "gpt-5.4(high)",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.4 Mini",
      "model": "gpt-5.4-mini",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GPT-5.4 Mini (High)",
      "model": "gpt-5.4-mini(high)",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Gemini 3.1 Pro",
      "model": "gemini-3.1-pro-preview",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Gemini 3.1 Flash Image",
      "model": "gemini-3.1-flash-image-preview",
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
      "model_display_name": "Gemini 2.5 Flash Lite",
      "model": "gemini-2.5-flash-lite",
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
    },

    {
      "model_display_name": "GLM-5",
      "model": "glm-5",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GLM-4.7",
      "model": "glm-4.7",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GLM-4-Plus",
      "model": "glm-4-plus",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GLM-4-Air",
      "model": "glm-4-air",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "GLM-4-Flash",
      "model": "glm-4-flash",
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
- `claude-opus-4-7` - Claude Opus 4.7 (Most powerful, latest)
- `claude-sonnet-4-6` - Claude 4.6 Sonnet
- **Extended Thinking Variants** (Claude 3.7+, Opus 4/4.7, Sonnet 4/4.6):
  - `*-thinking-NUMBER` - Custom thinking token budget (e.g., `-thinking-5000`)
  - Recommended presets:
    - `*-thinking-4000` - "Think" mode (~4K tokens)
    - `*-thinking-10000` - "Think harder" mode (~10K tokens)
    - `*-thinking-32000` - "Ultra think" mode (~32K tokens)

### GitHub Copilot Models

If you have a GitHub Copilot subscription, VibeConduit can route requests through GitHub's API, giving you access to many of the same models via a separate quota.

**Key models:**
- `claude-opus-4.6` - Claude Opus 4.6 (3x rate)
- `claude-sonnet-4.6` - Claude Sonnet 4.6 (1x rate, default in Copilot)
- `claude-haiku-4.5` - Claude Haiku 4.5 (0.33x rate, fast)
- `gpt-5.3-codex` - GPT-5.3 Codex (1x rate)
- `gemini-3.1-pro-preview` - Gemini 3.1 Pro (1x rate)

> [!NOTE]
> Copilot model names use **dot-notation** (`claude-opus-4.6`) while Claude Code subscription models use dash-notation (`claude-opus-4-7`). Both work through VibeConduit but route through different auth backends. Use `provider: "openai"` and `base_url` with `/v1` for Copilot models.

**Discovering new model names:** Run `copilot --help` and check the `--model` option for the current list of available models.

### Gemini Models

### Claude Models via Antigravity

Antigravity provides access to Claude models with a generous usage quota (shared with Sonnet and GPT-OSS). These models are accessed via the OpenAI-compatible API format and require **Antigravity** authentication.

**Available Models:**
- `gemini-claude-opus-4-6-thinking` - Claude Opus 4.6 with extended thinking (backend-controlled budget)
- `gemini-claude-sonnet-4-6-thinking` - Claude Sonnet 4.6 with extended thinking (backend-controlled budget)
- `gemini-claude-sonnet-4-6` - Claude Sonnet 4.6 (no thinking)

> [!TIP]
> See the [Step 3 configuration example](#step-3-configure-factory-cli) above for the full Factory CLI config including these models.

**Gemini 3.1 / 3 Pro** (via Antigravity - requires Antigravity authentication):
- `gemini-3.1-pro-preview` - Gemini 3.1 Pro (latest preview model)
- `gemini-3.1-flash-image-preview` - Gemini 3.1 Flash Image
- `gemini-3-pro-preview` - Gemini 3 Pro
- `gemini-3-pro-image-preview` - Gemini 3 Pro with enhanced vision capabilities

**Gemini 2.x** (via Gemini CLI - requires Gemini authentication):
- `gemini-2.5-pro` - Gemini 2.5 Pro (Most capable production model)
- `gemini-2.5-flash` - Gemini 2.5 Flash (Fast and efficient)
- `gemini-2.5-flash-lite` - Gemini 2.5 Flash Lite (Lightweight and fastest)

> [!IMPORTANT]
> **Gemini 3.1 / 3 Pro Configuration Requirements**:
> - **Authentication**: Gemini 3.1 / 3 Pro models require **Antigravity** authentication (not Gemini CLI auth)
> - **Provider Setting**: Must use `"provider": "openai"` in Factory config (Antigravity uses OpenAI API format)
> - **Available in**: VibeConduit v1.0.9+ with CLIProxyAPI 6.5.1+
> 
> Connect to Antigravity in VibeConduit CLI: `vibeconduit login antigravity` → Sign in with your Google account. After connecting, restart VibeConduit to activate Gemini 3.1 / 3 Pro access.

### Qwen Models
- `qwen3-coder-plus` - Qwen3 Coder Plus (Most capable coding model)
- `qwen3-coder-flash` - Qwen3 Coder Flash (Fast coding assistant)

### Z.AI GLM Models
- `glm-5` - GLM-5 (latest GLM model; Pro availability may depend on your Z.AI plan)
- `glm-4.7` - GLM-4.7 (stable GLM coding model)
- `glm-4-plus` - GLM-4-Plus (Enhanced GLM model)
- `glm-4-air` - GLM-4-Air (Balanced performance)
- `glm-4-flash` - GLM-4-Flash (Fast and efficient)

> [!NOTE]
> Z.AI GLM models require an API key instead of OAuth authentication. Get your API key at [z.ai/manage-apikey/apikey-list](https://z.ai/manage-apikey/apikey-list) and add it in VibeConduit auth dir (`~/.cli-proxy-api/`) with a Z.AI key file (same format as VibeProxy).

### OpenAI Models

**GPT-5.5** (Latest):
- `gpt-5.5` - Latest GPT with improved reasoning

**GPT-5.4 / GPT-5.3 Codex**:
- `gpt-5.4` - GPT-5.4 reasoning model
- `gpt-5.4-mini` - Faster GPT-5.4 variant
- `gpt-5.3-codex` - Codex model for coding tasks
- `gpt-5.3-codex-spark` - Faster Codex variant for coding tasks

**Reasoning Effort Control** (GPT-5.x):

Use parentheses syntax to control reasoning effort:
- `gpt-5.5(none)` - No extended reasoning
- `gpt-5.5(low)` - Low reasoning effort
- `gpt-5.5(medium)` - Medium reasoning effort
- `gpt-5.5(high)` - High reasoning effort
- `gpt-5.5(xhigh)` - Extra high reasoning effort

This works with any supported GPT-5.x model: `gpt-5.5(high)`, `gpt-5.4(medium)`, `gpt-5.3-codex(high)`, etc.

Keep CLIProxyAPI current with `make download-binary` (or the GitHub update workflow) so new models appear as soon as upstream supports them.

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

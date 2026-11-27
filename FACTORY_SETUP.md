# Using Factory AI with VibeConde (Linux)

A simplified guide for using Factory CLI (Droid) with your personal Claude and ChatGPT subscriptions through VibeConde on Linux.

## What is This?

This guide shows you how to use [Factory CLI](https://app.factory.ai/r/FM8BJHFQ) with your personal Claude Code Pro/Max and ChatGPT Plus/Pro subscriptions instead of paying for separate API access. VibeConde acts as a bridge that handles authentication and routing automatically.

**How it works:**

```
Factory CLI  →  VibeConde  →  [OAuth Authentication]  →  Claude / ChatGPT APIs
```

VibeConde manages OAuth tokens, auto-refreshes them, routes requests, and handles API format conversion — all automatically in the background.

## Prerequisites

- Linux (tested on Ubuntu 22.04+/24.04, Debian 12+/Trixie, Fedora 38+; also via Podman Ubuntu/Debian containers)
- Go 1.27+ (for building from source)
- Active **Claude Code Pro/Max** subscription for Anthropic access
- Active **ChatGPT Plus/Pro** subscription for OpenAI Codex access
- **Google account** for Antigravity access (provides Gemini 3.1/3 Pro models - optional)
- **GitHub Copilot** subscription for Copilot model access (optional) — Claude, GPT, and Gemini via GitHub's API
- **Google Cloud account** with Gemini API access for Gemini 2.x models (optional)
- Factory CLI installed: `curl -fsSL https://app.factory.ai/cli | sh`

> See the main [README](README.md) for general VibeConde install, config, and architecture. This guide focuses on Factory CLI.

## Step 1: Install VibeConde

### Option A: Quick Install (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/Darknight92228/vibeconde/main/install.sh | bash
```

This installs `vibeconde` / `vibeconded` to `~/.local/bin`, places `cli-proxy-api-plus` under `~/.local/share/vibeconde/bin/`, and sets up the systemd user service.

For a clean Ubuntu test environment with Podman, see [Try in Podman (Ubuntu)](README.md#try-in-podman-ubuntu) in the main README (`INSTALL_SYSTEMD=false` inside containers).

### Option B: Build from Source

```bash
# Clone the repository
git clone https://github.com/Darknight92228/vibeconde.git
cd vibeconde

# Download the CLIProxyAPI binary (same upstream as VibeProxy)
make download-binary

# Build VibeConde
make build

# Install to ~/.local/bin (or /usr/local/bin with sudo)
make install PREFIX=$HOME/.local

# Install systemd user service (optional, for auto-start)
make install-systemd
```

### Option C: Manual Release Tarball

```bash
# amd64 example — use vibeconde-linux-arm64.tar.gz on ARM
curl -LO https://github.com/Darknight92228/vibeconde/releases/latest/download/vibeconde-linux-amd64.tar.gz
tar xzf vibeconde-linux-amd64.tar.gz
mkdir -p ~/.local/bin ~/.local/share/vibeconde/bin
install -m 755 vibeconde vibeconded ~/.local/bin/
install -m 755 cli-proxy-api-plus ~/.local/share/vibeconde/bin/
```

Ensure `~/.local/bin` is on your `PATH` (`install.sh` adds it to `~/.bashrc` automatically; for a manual install, add `export PATH="$PATH:$HOME/.local/bin"` yourself).

## Step 2: Start the Daemon

```bash
# Preferred: start via CLI (manages the daemon)
vibeconde start

# Or use systemd (if installed)
systemctl --user start vibeconde
systemctl --user enable vibeconde  # Auto-start on login
```

Verify it's running:

```bash
vibeconde status
```

You should see something like:
```
Status: Running
  PID: 12345
  Proxy Port: 8317
  Backend Port: 8318
  Version: v0.1.13
```

## Step 3: Connect Your Accounts

Use the CLI to authenticate with each service:

### Claude Code (Required for Claude models)

```bash
vibeconde login claude
```

Your browser will open for authentication. Complete the login process.

### Codex (Required for GPT models)

```bash
vibeconde login codex
```

Follow the browser authentication process.

### GitHub Copilot / Gemini / Qwen (existing tokens only)

CLIProxyAPI **7.3.17** and later (including the bundled **8.0.54**) do not define `-github-copilot-login`, `-login` (Gemini), and `-qwen-login`. Existing credential files under `~/.cli-proxy-api/` still work and still round-robin through `localhost:8317`.

New Copilot / Gemini / Qwen OAuth from this CLI is not available until upstream restores those flags. Use Antigravity for Gemini 3.x / `gemini-claude-*`.

### Antigravity (Optional - for Gemini 3.1/3 Pro and gemini-claude-*)

```bash
vibeconde login antigravity
```

Sign in with your Google account to access Gemini 3.1/3 Pro and Claude-via-Antigravity models.

### Kimi (Optional)

```bash
vibeconde login kimi
```

### xAI / Grok CLI (Optional)

```bash
vibeconde login xai
# aliases: vibeconde login grok
```

Uses the same OAuth device flow as Grok CLI / xAI (`--xai-login` in CLIProxyAPI). Auth is stored under `~/.cli-proxy-api/xai-*.json`. Multiple Grok accounts can be added; they round-robin through `localhost:8317` like other providers.

### Z.AI GLM (Optional - API key)

```bash
vibeconde login zai --api-key YOUR_ZAI_KEY
# or:
vibeconde zai add YOUR_ZAI_KEY
```

### Verify Your Accounts

```bash
vibeconde accounts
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
      "model_display_name": "CC: Opus 5.5",
      "model": "claude-opus-5-5",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Opus 5.5 (thinking)",
      "model": "claude-opus-5-5-thinking-10000",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "Codex: GPT-6 Astra",
      "model": "gpt-6-astra",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Codex: GPT-6 Luna (high)",
      "model": "gpt-6-luna(high)",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "xAI: Grok 4.7",
      "model": "grok-4.7",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "CC: Opus 5",
      "model": "claude-opus-5",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Sonnet 5 (sub-agent)",
      "model": "claude-sonnet-5",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "CC: Fable 5.1",
      "model": "claude-fable-5-1",
      "base_url": "http://localhost:8317",
      "api_key": "dummy-not-used",
      "provider": "anthropic"
    },
    {
      "model_display_name": "Codex: GPT-6 Sol",
      "model": "gpt-6-sol",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Codex: GPT-5.6 Sol",
      "model": "gpt-5.6-sol",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Codex: GPT-5.6 Luna (sub-agent)",
      "model": "gpt-5.6-luna",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "xAI: Grok 4.6",
      "model": "grok-4.6",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "xAI: Grok 4.7 Build Fast (sub-agent)",
      "model": "grok-4.7-build-fast",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "AG: Gemini 3.8 Flash (sub-agent)",
      "model": "gemini-3.8-flash-high",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "Z.AI: GLM-5",
      "model": "glm-5",
      "base_url": "http://localhost:8317/v1",
      "api_key": "dummy-not-used",
      "provider": "openai"
    },
    {
      "model_display_name": "DeepSeek: V4.1 Flash (custom)",
      "model": "deepseek-flash",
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

3. **Start coding!** Factory will route all requests through VibeConde.

## CLI Reference

```bash
# Daemon control
vibeconde start              # Start the proxy
vibeconde stop               # Stop the proxy
vibeconde status             # Check status
vibeconde start -f           # Foreground (debug)

# Account management
vibeconde accounts           # List all accounts
vibeconde login <service>    # Login (claude, codex, kimi, antigravity, xai, zai)
vibeconde logout <service>   # Logout from a service

# Providers / Z.AI
vibeconde provider list
vibeconde provider enable claude
vibeconde provider disable codex
vibeconde zai add YOUR_ZAI_KEY
vibeconde zai list

# Logs
vibeconde logs               # View recent logs
vibeconde logs -f            # Follow logs in real-time

vibeconde version
```

## Available Models

**Policy: current generation + one generation back.** Older IDs still exist in CLIProxyAPI's catalog; they are not recommended. They cost more for less depth. Cheap small/fast models are for **sub-agents** (many parallel instances), not main agents.

IDs below are in bundled CLIProxyAPI **8.0.54**. A public name can still 404 here until that catalog (or a custom openai-compat provider) lists it.

### Generation floor (v0.1.10)

| Family | Current (main agent) | One gen back | Sub-agent (cheap/fast) | Do not use |
|--------|----------------------|--------------|------------------------|------------|
| Claude | `claude-opus-5-5` | `claude-opus-5`, `claude-sonnet-5`, `claude-fable-5-1` | `claude-sonnet-5` | Opus 4.8 / 4.7 / 4.6, Sonnet 4.6, Haiku 4.5 and older |
| GPT / Codex | `gpt-6-astra`, `gpt-6-sol` | `gpt-5.6-sol`, `gpt-5.6-terra` | `gpt-6-luna`, `gpt-5.6-luna` | GPT-5.5, 5.4, 5.3-codex and older |
| Grok | `grok-4.7` | `grok-4.6` | `grok-4.7-build-fast`, `grok-build-0.1` | Grok 4.5 / 4.3 and older |
| DeepSeek | `deepseek-flash` (V4.1 Flash, custom provider) | — | same Flash id, many instances | old `deepseek-v4-pro` as if it were still Pro |
| Gemini (Antigravity) | `gemini-3.8-flash-high` / `gemini-3.7-flash-high` | `gemini-3.6-flash-high` | flash-lite / flash-image | Gemini 2.x |
| Z.AI | `glm-5` | `glm-4.7` | `glm-4-flash` | GLM-4-Plus / Air as main agents |

| Model | Through VibeConde v0.1.10? | Login |
|-------|---------------------------|-------|
| `claude-opus-5-5` | **Yes** | `vibeconde login claude` |
| `gpt-6-astra` | **Yes** (Codex Plus/Pro/Team, not Free) | `vibeconde login codex` |
| `gpt-6-sol` / `gpt-6-luna` | **Yes** | `login codex` |
| `grok-4.7` / `grok-4.6` | **Yes** | `vibeconde login xai` |
| `muse-spark-1.3` | **In the 8.0.54 catalog** (found in the binary, not yet exercised live) | `vibeconde login meta` |
| `deepseek-flash` | **Custom provider only** | `vibeconde provider key-add` |
| Sonnet 5.5 / Haiku 5.5 | **In the 8.0.54 catalog** (`claude-sonnet-5-5`, `claude-haiku-5-5`; found in the binary, not yet exercised live) | `vibeconde login claude` |
| GPT-6.1 (`gpt-6.1-sol`, `gpt-6.1-terra`) | **In the 8.0.54 catalog** (found in the binary, not yet exercised live; generation floor above not yet moved) | `vibeconde login codex` |

Use exact catalog IDs. `gpt-6-luna-high` is a LiteLLM display name — send `gpt-6-luna` or `gpt-6-luna(high)`.

### Claude (Claude Code OAuth)

- **Main:** `claude-opus-5-5` (adaptive thinking always on; `-thinking-N` strips to this id and sets `thinking.type=adaptive`)
- **One back:** `claude-opus-5`, `claude-fable-5-1`
- **Sub-agent:** `claude-sonnet-5`

### Codex / GPT

- **Main:** `gpt-6-astra` (Plus/Pro/Team), `gpt-6-sol`
- **One back:** `gpt-5.6-sol`, `gpt-5.6-terra`
- **Sub-agent:** `gpt-6-luna`, `gpt-5.6-luna` (many parallel instances)

#### GPT-6 Luna effort (not separate models)

Luna is **one** catalog id: `gpt-6-luna`. Low / medium / high / xhigh / max are **effort levels** on that id, forwarded by CLIProxyAPI 8.0.54 (`thinking.levels`). They are not five different models.

| Factory `model` | Meaning |
|-----------------|--------|
| `gpt-6-luna` | Default effort (Codex/account default) |
| `gpt-6-luna(low)` | Low |
| `gpt-6-luna(medium)` | Medium |
| `gpt-6-luna(high)` | High |
| `gpt-6-luna(xhigh)` | Extra high |
| `gpt-6-luna(max)` | Max |

`none` is **not** in the 8.0.54 Luna/Astra/Sol catalog. Same suffix works on `gpt-6-sol`, `gpt-6-astra`, and `gpt-5.6-luna`.

**Will every level work?** VibeConde will send it. Whether Codex **accepts** it depends on the logged-in ChatGPT/Codex plan (Free vs Plus/Pro/Team) and OpenAI. If a tier 400s, that account cannot use it — try the next lower suffix. `gpt-6-astra` is not on Codex Free in this catalog.

### Grok (`vibeconde login xai`)

- **Main:** `grok-4.7` and `grok-4.6`
- **Sub-agent:** `grok-4.7-build-fast` (or the next cheap Build successor). Run many instances of the cheap/fast id, not a second main-agent Grok.

### Meta Muse Spark (`vibeconde login meta`)

- **Main:** `muse-spark-1.3` (1M context). One back: `muse-spark-1.2`.
- `-contributor` ids (`muse-spark-1.3-contributor`) are much cheaper, but Meta uses that traffic to improve its products. Do not send private code to them.

Login is a device flow: open the printed URL and enter the code. Factory: `"provider": "openai"`, `base_url` `http://localhost:8317/v1`.

### Antigravity Gemini

`vibeconde login antigravity`. Use current Gemini 3.x flash-high ids as sub-agents. Claude-via-Antigravity 4.6 ids are below the Claude floor — skip them.

Factory: `"provider": "openai"`, `base_url` `http://localhost:8317/v1`.

### DeepSeek (not OAuth)

Official V4.1 Flash id: `deepseek-flash`. Point an openai-compat provider at `https://api.deepseek.com`, then `vibeconde provider key-add deepseek YOUR_KEY`.

### Z.AI GLM

API key at [z.ai](https://z.ai/manage-apikey/apikey-list). Main: `glm-5`. One back: `glm-4.7`. Sub-agent: `glm-4-flash`.

The bundled backend is CLIProxyAPI **8.0.54**. After `make download-binary`, run `make test-regression`. When a new generation ships, drop the old floor (e.g. when Opus 5.6 exists, drop Opus 5).

## Troubleshooting

### Check Service Status

```bash
# Is the daemon running?
vibeconde status

# Check logs for errors
vibeconde logs

# Test the proxy endpoint
curl http://localhost:8317/
```

### Common Issues

| Problem | Solution |
|---------|----------|
| "Daemon not running" | Run `vibeconde start` or `systemctl --user start vibeconde` |
| "No accounts found" | Run `vibeconde login <service>` |
| Factory 404 errors | Ensure VibeConde is running on port 8317 (`vibeconde status`) |
| Authentication expired | Run `vibeconde logout <service>` then `vibeconde login <service>` |
| Old `vibeconduit` paths/binaries | Reinstall; move `~/.config/vibeconduit` → `~/.config/vibeconde` if needed |

### Systemd Service

```bash
# Check service status
systemctl --user status vibeconde

# View service logs
journalctl --user -u vibeconde -f

# Restart service
systemctl --user restart vibeconde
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
./bin/vibeconde-tray

# Install autostart
make install-autostart
```

## File Locations

| File | Location |
|------|----------|
| Config | `~/.config/vibeconde/config.yaml` |
| Factory config | `~/.factory/config.json` |
| Auth tokens | `~/.cli-proxy-api/*.json` |
| Merged backend config | `~/.cli-proxy-api/merged-config.yaml` |
| PID file | `$XDG_RUNTIME_DIR/vibeconde/vibeconde.pid` |
| Socket | `$XDG_RUNTIME_DIR/vibeconde/vibeconde.sock` |
| Logs | `~/.local/state/vibeconde/` |
| Binary data | `~/.local/share/vibeconde/` |

## Security

- All authentication tokens are stored locally in `~/.cli-proxy-api/`
- Token files are secured with proper permissions (0600)
- VibeConde only binds to localhost (127.0.0.1)
- All upstream traffic uses HTTPS
- Tokens are auto-refreshed before expiration

---

> **Warning**: By using VibeConde, you acknowledge that this approach may violate the Terms of Service of AI model providers. You assume all risks. See the [macOS version disclaimer](https://github.com/automazeio/vibeproxy) for full details.

---

## Acknowledgments

VibeConde is inspired by [VibeProxy](https://github.com/automazeio/vibeproxy) for macOS, built on top of [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI).

## References

- **CLIProxyAPI**: https://github.com/router-for-me/CLIProxyAPI
- **VibeProxy (macOS)**: https://github.com/automazeio/vibeproxy
- **Factory CLI**: https://docs.factory.ai/cli

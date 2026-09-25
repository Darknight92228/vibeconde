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
- Go 1.22+ (for building from source)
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

Ensure `~/.local/bin` is on your `PATH`.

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
  Version: v0.1.5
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

CLIProxyAPI **7.3.17** (bundled in VibeConde v0.1.5) dropped `-github-copilot-login`, `-login` (Gemini), and `-qwen-login`. Existing credential files under `~/.cli-proxy-api/` still work and still round-robin through `localhost:8317`.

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
      "model_display_name": "Codex: GPT-6 Luna",
      "model": "gpt-6-luna",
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

IDs below are in bundled CLIProxyAPI **7.3.17** (`internal/registry/models/models.json`). A name can exist in the world and still 404 here until that catalog (or a custom openai-compat provider) lists it. After `make download-binary`, new upstream models appear without a VibeConde code change.

### Will Opus 5.5 / GPT-6 / Grok 4.7 / DeepSeek 4.1 work?

| Model | Official ID | Through VibeConde v0.1.5? | Login |
|-------|-------------|---------------------------|-------|
| Claude Opus 5.5 | `claude-opus-5-5` | **Yes** (Claude catalog) | `vibeconde login claude` |
| Claude Opus 5 / Sonnet 5 / Fable 5.1 | `claude-opus-5`, `claude-sonnet-5`, `claude-fable-5-1` | **Yes** | `login claude` |
| GPT-6 Astra | `gpt-6-astra` | **Yes** on Codex Plus/Pro/Team (not Codex Free in this catalog) | `vibeconde login codex` |
| GPT-6 Sol / Luna | `gpt-6-sol`, `gpt-6-luna` | **Yes** (Luna also on Codex Free) | `login codex` |
| GPT-5.6 Sol / Terra / Luna | `gpt-5.6-sol`, `gpt-5.6-terra`, `gpt-5.6-luna` | **Yes** | `login codex` |
| Grok 4.7 | `grok-4.7`, `grok-4.7-build-fast` | **Yes** | `vibeconde login xai` |
| DeepSeek V4.1 Flash | `deepseek-flash` | **Not OAuth.** Add a custom openai-compat provider + DeepSeek API key (`vibeconde provider key-add`). | API key |
| Claude Sonnet 5.5 / Haiku 5.5 | (announced, not in 7.3.17 catalog) | **Not yet** in this binary | wait for CLIProxyAPI bump |

Use exact catalog IDs. `gpt-6-luna-high` is a *LiteLLM/proxy display name*, not a Codex model id — send `gpt-6-luna` plus effort `gpt-6-luna(high)` if you need a reasoning tier.

### Claude Models (Claude Code OAuth)

**Claude 5.x (in 7.3.17):**
- `claude-opus-5-5` — Opus 5.5 (API id, Sep 2026). Adaptive thinking is always on upstream; `-thinking-N` still strips to `claude-opus-5-5` and sets `thinking.type=adaptive`.
- `claude-opus-5` — Opus 5
- `claude-sonnet-5` — Sonnet 5
- `claude-fable-5-1` / `claude-fable-5` — Fable 5.x

**Claude 4.x still in catalog:**
- `claude-opus-4-8`, `claude-opus-4-7`, `claude-opus-4-6`
- `claude-sonnet-4-6`
- `claude-haiku-4-5-20251001` and older dated snapshots

**Extended thinking suffixes** (`*-thinking-NUMBER`):
- Opus 4.6+ / Opus 5 / Fable 5 → `{"thinking": {"type": "adaptive"}}` (no `budget_tokens`)
- Older Claude → `{"thinking": {"type": "enabled", "budget_tokens": N}}`
- Presets: `-thinking-4000`, `-thinking-10000`, `-thinking-32000`

### GitHub Copilot Models

If you have a GitHub Copilot subscription, VibeConde can route requests through GitHub's API, giving you access to many of the same models via a separate quota.

**Key models:**
- `claude-opus-4.6` - Claude Opus 4.6 (3x rate)
- `claude-sonnet-4.6` - Claude Sonnet 4.6 (1x rate, default in Copilot)
- `claude-haiku-4.5` - Claude Haiku 4.5 (0.33x rate, fast)
- `gpt-5.3-codex` - GPT-5.3 Codex (1x rate)
- `gemini-3.1-pro-preview` - Gemini 3.1 Pro (1x rate)

> [!NOTE]
> Copilot model names use **dot-notation** (`claude-opus-4.6`) while Claude Code subscription models use dash-notation (`claude-opus-4-7`). Both work through VibeConde but route through different auth backends. Use `provider: "openai"` and `base_url` with `/v1` for Copilot models.

**Discovering new model names:** Run `copilot --help` and check the `--model` option for the current list of available models.

### Claude Models via Antigravity

Antigravity provides access to Claude models with a generous usage quota (shared with Sonnet and GPT-OSS). These models are accessed via the OpenAI-compatible API format and require **Antigravity** authentication.

**Available Models:**
- `gemini-claude-opus-4-6-thinking` - Claude Opus 4.6 with extended thinking (backend-controlled budget)
- `gemini-claude-sonnet-4-6-thinking` - Claude Sonnet 4.6 with extended thinking (backend-controlled budget)
- `gemini-claude-sonnet-4-6` - Claude Sonnet 4.6 (no thinking)

> [!TIP]
> See the [Step 4 configuration example](#step-4-configure-factory-cli) above for the full Factory CLI config including these models.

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
> - Keep the backend current with `make download-binary` (or re-run the installer) so new models appear as upstream adds them
>
> Connect to Antigravity: `vibeconde login antigravity` → sign in with Google → `vibeconde stop && vibeconde start` to reload.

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
> Z.AI GLM models require an API key instead of OAuth authentication. Get your API key at [z.ai/manage-apikey/apikey-list](https://z.ai/manage-apikey/apikey-list) and add it in VibeConde auth dir (`~/.cli-proxy-api/`) with a Z.AI key file (same format as VibeProxy).

### OpenAI / Codex models

**GPT-6** (Codex OAuth; IDs from CLIProxyAPI 7.3.17):
- `gpt-6-astra` — GPT-6 Astra (flagship; Plus/Pro/Team catalog, not Codex Free in this build)
- `gpt-6-sol` — GPT-6 Sol
- `gpt-6-luna` — GPT-6 Luna

**GPT-5.6 family:**
- `gpt-5.6-sol`, `gpt-5.6-terra`, `gpt-5.6-luna`

**GPT-5.5 / 5.4 / Codex:**
- `gpt-5.5` — GPT-5.5
- `gpt-5.4` / `gpt-5.4-mini`
- `gpt-5.3-codex` / `gpt-5.3-codex-spark`

**Reasoning effort** (parentheses, OpenAI-compat path):
- `gpt-6-astra(high)`, `gpt-6-luna(medium)`, `gpt-5.6-sol(xhigh)`
- `gpt-5.5(none|low|medium|high|xhigh)` — same pattern as older GPT-5.x

Astra effort starts at **low** (no `none`) on the API. Sol/Luna accept `none` through `max`.

### xAI / Grok models

Requires `vibeconde login xai`. Catalog includes:
- `grok-4.7` — Grok 4.7
- `grok-4.7-build-fast` — faster Grok 4.7 tier
- `grok-4.6`, `grok-4.5`, `grok-4.3`
- `grok-build-0.1`, `grok-composer-2.5-fast`

### DeepSeek (custom provider, not bundled OAuth)

DeepSeek is **not** an OAuth login in CLIProxyAPI 7.3.17. Official V4.1 Flash id is `deepseek-flash` (DeepSeek API). Wire it as an openai-compat provider pointing at `https://api.deepseek.com` (or your gateway), then `vibeconde provider key-add deepseek YOUR_KEY`. Compatibility aliases `deepseek-v4-flash` / `deepseek-v4-pro` may still be accepted *by DeepSeek*, not by VibeConde OAuth.

v0.1.5 ships CLIProxyAPI **7.3.17**. Keep it current with `make download-binary` (or the GitHub update workflow) so new models appear as soon as upstream supports them. After a bump, run `make test-regression` to confirm the Linux control plane still matches this fork.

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

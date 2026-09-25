# VibeConde regression contracts

Run this package after every VibeProxy / CLIProxyAPI version bump.
It does not replace unit tests. It locks the **Linux-server structure**
this fork must keep, even when upstream macOS Swift code moves.

## What it checks

| File | Contract |
|------|----------|
| `layout_test.go` | Go module, cmd binaries, XDG/systemd names, curated assets |
| `paths_test.go` | XDG dirs, Unix socket, no `~/.vibeconde` |
| `ports_config_test.go` | Defaults: 8317 / 8318 / 127.0.0.1, Amp off, Vercel off |
| `ipc_contract_test.go` | JSON-RPC methods the CLI/tray depend on |
| `composer_test.go` | `merged-config.yaml` composition, Z.AI inject, oauth excludes |
| `thinking_alias_test.go` | Copilot aliases + Claude thinking transforms |
| `binary_test.go` | Bundled CLIProxyAPI version + login flags vs `vibeconde login` |

## How to run

From the repo root:

```bash
# Full tree (excludes CGO tray)
make test

# This contract suite only (use after a version pull)
make test-regression
```

Direct:

```bash
CGO_ENABLED=0 go test ./test/regression -count=1
```

`binary_test.go` needs `assets/cli-proxy-api-plus/cli-proxy-api-plus`.
That file is gitignored. After `CLIPROXY_VERSION=<ver> make download-binary`
(or a local extract), the binary tests run. If the binary is missing they skip.

## After an upstream pull

1. Keep Linux control plane: XDG, Unix IPC, systemd, composer, ThinkingProxy.
2. Run `make test-regression`.
3. Failures mean the new version broke a VibeConde requirement — fix the Go
   port, do not paper over by deleting the assertion.

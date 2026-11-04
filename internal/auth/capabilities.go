package auth

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// parseDefinedFlags extracts flag names (without leading dashes) from Go's
// standard flag usage output, e.g. "  -codex-login" or "  -config string".
func parseDefinedFlags(help string) map[string]bool {
	flags := make(map[string]bool)
	for _, line := range strings.Split(help, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || !strings.HasPrefix(fields[0], "-") {
			continue
		}
		if name := strings.TrimLeft(fields[0], "-"); name != "" {
			flags[name] = true
		}
	}
	return flags
}

// backendDefinesFlag probes the bundled backend's -h output. probed is false
// when the probe failed or produced no flags, in which case callers should
// fall back to trying the flag anyway.
func backendDefinesFlag(binaryPath, flag string) (defined, probed bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	out, _ := exec.CommandContext(ctx, binaryPath, "-h").CombinedOutput()
	flags := parseDefinedFlags(string(out))
	if len(flags) == 0 {
		return false, false
	}
	return flags[strings.TrimLeft(flag, "-")], true
}

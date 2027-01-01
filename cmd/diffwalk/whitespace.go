package main

import (
	"fmt"

	"github.com/lonsty/diffwalk/internal/ui"
)

// envIgnoreWhitespace reports whether DIFFWALK_WHITESPACE enables the
// whitespace-ignoring view by default. It delegates to the TUI's shared
// parser so the TUI and the read-only CLIs never diverge on accepted values.
func envIgnoreWhitespace() bool {
	return ui.IgnoreWhitespaceFromEnv()
}

// cliIgnoreWhitespace resolves the ignore-whitespace view for a command that
// accepts --ignore-whitespace and --no-ignore-whitespace: the two flags are
// mutually exclusive (both given is a usage error), either flag overrides the
// environment default, and with neither the DIFFWALK_WHITESPACE default
// applies. It returns an error for the mutual-exclusion conflict; the caller
// prints it with its command prefix.
func cliIgnoreWhitespace(pf parsedFlags) (bool, error) {
	on := pf.bools["ignore-whitespace"]
	off := pf.bools["no-ignore-whitespace"]
	if on && off {
		return false, fmt.Errorf("--ignore-whitespace cannot be combined with --no-ignore-whitespace")
	}
	if on {
		return true, nil
	}
	if off {
		return false, nil
	}
	return envIgnoreWhitespace(), nil
}

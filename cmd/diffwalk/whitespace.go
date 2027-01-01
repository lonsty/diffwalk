package main

import (
	"fmt"
	"os"

	"github.com/lonsty/diffwalk/internal/config"
)

// errWhitespaceFlagsConflict is the usage error returned when both
// --ignore-whitespace and --no-ignore-whitespace are given; callers exit 2
// for it while config-file errors exit 1.
var errWhitespaceFlagsConflict = fmt.Errorf("--ignore-whitespace cannot be combined with --no-ignore-whitespace")

// cliIgnoreWhitespace resolves the ignore-whitespace view for a command that
// accepts --ignore-whitespace and --no-ignore-whitespace: the two flags are
// mutually exclusive (both given is a usage error), either flag overrides the
// environment default, and with neither the DIFFWALK_WHITESPACE environment
// variable (non-empty) or the config file's whitespace key applies. A config
// file that cannot be read or parsed is returned as an error (wrapping
// errWhitespaceFlagsConflict only for the flag conflict) so read-only CLIs
// report it instead of silently ignoring a broken file.
func cliIgnoreWhitespace(pf parsedFlags) (bool, error) {
	on := pf.bools["ignore-whitespace"]
	off := pf.bools["no-ignore-whitespace"]
	if on && off {
		return false, errWhitespaceFlagsConflict
	}
	if on {
		return true, nil
	}
	if off {
		return false, nil
	}
	if v := os.Getenv("DIFFWALK_WHITESPACE"); v != "" {
		return config.BoolWord(v), nil
	}
	cfg, err := config.Load()
	if err != nil {
		return false, err
	}
	return config.BoolWord(cfg.Whitespace), nil
}

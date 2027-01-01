package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lonsty/diffwalk/internal/config"
	"github.com/lonsty/diffwalk/internal/git"
)

// configCLI holds the injectable environment for `diffwalk config`.
type configCLI struct {
	stdout io.Writer
	stderr io.Writer
}

const configUsage = `usage:
  diffwalk config path [--json|--jsonl]
  diffwalk config show [--json|--jsonl]
  diffwalk config init

path prints the global configuration file path
($XDG_CONFIG_HOME/diffwalk/config, default ~/.config/diffwalk/config) and
whether it exists (--json: {"path","exists"}; --jsonl: one compact line).
show prints the six settings (base, compare, layout, theme, icons,
whitespace) with their effective value and source (env, config or default;
icons/whitespace are shown as on/off; NO_COLOR reports theme as mono from
env). --json prints {"path","exists","settings":{key:{"value","source"}}}
and --jsonl prints one {"key","value","source"} object per setting in that
order. show reads the config file like the TUI: an unreadable or malformed
file exits 1 naming the error.
init writes the commented default config to the global path and never
overwrites an existing file (exit 1 when one is already there).
--jsonl cannot be combined with --json (exit 2); unknown flags or
subcommands exit 2. path and show are read-only; none create the database or
any directory except init creating the config directory.
`

func runConfigCLI(args []string) int {
	c := &configCLI{stdout: os.Stdout, stderr: os.Stderr}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, configUsage)
		return 2
	}
	return c.run(args)
}

func (c *configCLI) run(args []string) int {
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help":
		fmt.Fprint(c.stdout, configUsage)
		return 0
	case "path":
		return c.cmdPath(rest)
	case "show":
		return c.cmdShow(rest)
	case "init":
		return c.cmdInit(rest)
	default:
		fmt.Fprintf(c.stderr, "diffwalk config: unknown subcommand %q\n\n%s", sub, configUsage)
		return 2
	}
}

// subHelp reports whether args asks for help (-h/--help), printing the usage
// and returning true so the caller exits 0.
func (c *configCLI) subHelp(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" || a == "help" {
			fmt.Fprint(c.stdout, configUsage)
			return true
		}
	}
	return false
}

// parseSimple parses the shared path/show flags. It returns (pf, exitCode, ok)
// where ok is false when the caller should return exitCode immediately.
func (c *configCLI) parseSimple(sub string, args []string) (parsedFlags, int, bool) {
	if c.subHelp(args) {
		return parsedFlags{}, 0, false
	}
	pf, err := parseFlags(args, nil, []string{"json", "jsonl"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk config %s: %v\n", sub, err)
		return pf, 2, false
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintf(c.stderr, "diffwalk config %s: --jsonl cannot be combined with --json\n", sub)
		return pf, 2, false
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk config %s: unexpected argument %q\n", sub, pf.pos[0])
		return pf, 2, false
	}
	return pf, 0, true
}

type configPathResult struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
}

func (c *configCLI) cmdPath(args []string) int {
	pf, code, ok := c.parseSimple("path", args)
	if !ok {
		return code
	}
	path := config.Path()
	if path == "" {
		fmt.Fprintln(c.stderr, "diffwalk config path: cannot resolve the config path (HOME and XDG_CONFIG_HOME unset)")
		return 1
	}
	exists := false
	if _, err := os.Stat(path); err == nil {
		exists = true
	}
	if pf.bools["json"] || pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		if pf.bools["json"] {
			enc.SetIndent("", "  ")
		}
		if err := enc.Encode(configPathResult{Path: path, Exists: exists}); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk config path: %v\n", err)
			return 1
		}
		return 0
	}
	yn := "no"
	if exists {
		yn = "yes"
	}
	fmt.Fprintf(c.stdout, "path: %s\n", path)
	fmt.Fprintf(c.stdout, "exists: %s\n", yn)
	return 0
}

type configSettingJSON struct {
	Value  string `json:"value"`
	Source string `json:"source"`
}

type configSettingLineJSON struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

type configShowResult struct {
	Path     string                       `json:"path"`
	Exists   bool                         `json:"exists"`
	Settings map[string]configSettingJSON `json:"settings"`
}

// configDefaults are the built-in values shown by `config show` when neither
// an environment variable nor the config file sets the key.
var configDefaults = map[string]string{
	"base":       "",
	"compare":    "two-dot",
	"layout":     "auto",
	"theme":      "auto",
	"icons":      "on",
	"whitespace": "off",
}

// normalizeSetting renders a valid setting value the way it takes effect
// (icons/whitespace become on/off; compare/layout/theme lowercase). ok is
// false for an unrecognized value. fromEnv selects the TUI's environment
// rules: DIFFWALK_ICONS only turns icons off for "0" (any other value keeps
// the default), while the config file accepts the boolean words.
func normalizeSetting(key, v string, fromEnv bool) (string, bool) {
	lv := strings.ToLower(strings.TrimSpace(v))
	switch key {
	case "icons":
		if fromEnv {
			if lv == "0" {
				return "off", true
			}
			return "on", true
		}
		if config.BoolWord(lv) {
			return "on", true
		}
		return "off", true
	case "whitespace":
		if config.BoolWord(lv) {
			return "on", true
		}
		return "off", true
	case "compare":
		if mode, err := git.ParseCompareMode(lv); err == nil {
			return mode.String(), true
		}
	case "layout":
		switch lv {
		case "auto", "unified", "split":
			return lv, true
		}
	case "theme":
		switch lv {
		case "auto", "dark", "light":
			return lv, true
		}
	}
	return "", false
}

// resolveSetting resolves one setting: non-empty env beats config beats the
// built-in default. An invalid env value is ignored and falls back to the
// default (the TUI does the same); config file values were validated on load.
func resolveSetting(key, envVal, cfgVal string) configSettingJSON {
	def := configDefaults[key]
	if v := strings.TrimSpace(envVal); v != "" {
		if key == "theme" && os.Getenv("NO_COLOR") != "" {
			// NO_COLOR beats theme in the TUI (colourless mono theme).
			return configSettingJSON{Value: "mono", Source: "env"}
		}
		if nv, ok := normalizeSetting(key, v, true); ok {
			return configSettingJSON{Value: nv, Source: "env"}
		}
		if key == "base" {
			return configSettingJSON{Value: v, Source: "env"}
		}
		return configSettingJSON{Value: def, Source: "default"}
	}
	if v := strings.TrimSpace(cfgVal); v != "" {
		if nv, ok := normalizeSetting(key, v, false); ok {
			return configSettingJSON{Value: nv, Source: "config"}
		}
	}
	return configSettingJSON{Value: def, Source: "default"}
}

func (c *configCLI) cmdShow(args []string) int {
	pf, code, ok := c.parseSimple("show", args)
	if !ok {
		return code
	}
	path := config.Path()
	exists := false
	var cfg config.Config
	if path != "" {
		if _, err := os.Stat(path); err == nil {
			exists = true
		}
		loaded, err := config.LoadFile(path)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk config show: %v\n", err)
			return 1
		}
		cfg = loaded
	}
	settings := map[string]configSettingJSON{}
	order := make([]configSettingLineJSON, 0, len(config.Keys))
	for _, key := range config.Keys {
		st := resolveSetting(key, os.Getenv("DIFFWALK_"+strings.ToUpper(key)), cfg.Get(key))
		settings[key] = st
		order = append(order, configSettingLineJSON{Key: key, Value: st.Value, Source: st.Source})
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(configShowResult{Path: path, Exists: exists, Settings: settings}); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk config show: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, line := range order {
			if err := enc.Encode(line); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk config show: %v\n", err)
				return 1
			}
		}
		return 0
	}
	if path == "" {
		fmt.Fprintln(c.stdout, "path: (unresolved)")
	} else {
		yn := "no"
		if exists {
			yn = "yes"
		}
		fmt.Fprintf(c.stdout, "path: %s (exists: %s)\n", path, yn)
	}
	for _, s := range order {
		val := s.Value
		if val == "" {
			val = "(auto)"
		}
		fmt.Fprintf(c.stdout, "%s: %s (%s)\n", s.Key, val, s.Source)
	}
	return 0
}

func (c *configCLI) cmdInit(args []string) int {
	if c.subHelp(args) {
		return 0
	}
	pf, err := parseFlags(args, nil, nil)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk config init: %v\n", err)
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk config init: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	path := config.Path()
	if path == "" {
		fmt.Fprintln(c.stderr, "diffwalk config init: cannot determine the config path")
		return 1
	}
	if err := config.WriteDefault(path); err != nil {
		if errors.Is(err, os.ErrExist) {
			fmt.Fprintf(c.stderr, "diffwalk config init: config already exists: %s\n", path)
			return 1
		}
		fmt.Fprintf(c.stderr, "diffwalk config init: %v\n", err)
		return 1
	}
	fmt.Fprintf(c.stdout, "wrote %s\n", path)
	return 0
}

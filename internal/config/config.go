// Package config reads diffwalk's optional user configuration file
// ($XDG_CONFIG_HOME/diffwalk/config, default ~/.config/diffwalk/config).
//
// The file holds one "key = value" assignment per line; a line starting with
// "#" is a comment and blank lines are ignored. Supported keys are base,
// compare, layout, theme, icons and whitespace. Values here are stored as
// trimmed strings; callers validate/normalize them with the same parsers as
// the environment variables. Command-line options always win over both the
// environment and this file; a non-empty environment variable wins over the
// file.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Keys are the accepted configuration keys in display order.
var Keys = []string{"base", "compare", "layout", "theme", "icons", "whitespace"}

// Config holds the parsed configuration values. Empty strings mean "not set".
type Config struct {
	Path       string
	Base       string
	Compare    string
	Layout     string
	Theme      string
	Icons      string
	Whitespace string
}

// Get returns the value of key ("" when unset or unknown).
func (c Config) Get(key string) string {
	switch key {
	case "base":
		return c.Base
	case "compare":
		return c.Compare
	case "layout":
		return c.Layout
	case "theme":
		return c.Theme
	case "icons":
		return c.Icons
	case "whitespace":
		return c.Whitespace
	}
	return ""
}

// Path returns the global configuration path: $XDG_CONFIG_HOME/diffwalk/config,
// or ~/.config/diffwalk/config when XDG_CONFIG_HOME is unset. It returns ""
// when neither can be resolved.
func Path() string {
	if dir := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); dir != "" {
		return filepath.Join(dir, "diffwalk", "config")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "diffwalk", "config")
}

// Load reads the configuration file at Path. A missing path or file is not an
// error: it returns an empty Config. An unreadable or malformed file returns
// the error together with the empty Config so callers can report it and keep
// running on defaults.
func Load() (Config, error) {
	path := Path()
	if path == "" {
		return Config{}, nil
	}
	return LoadFile(path)
}

// LoadFile reads and validates the configuration file at path. A missing file
// returns an empty Config and a nil error.
func LoadFile(path string) (Config, error) {
	cfg := Config{Path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := parseInto(&cfg, string(data)); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// parseInto parses the "key = value" lines into cfg. Unknown keys, lines
// without "=", duplicate keys and invalid values are errors naming the line
// number.
func parseInto(cfg *Config, text string) error {
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(text))
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return fmt.Errorf("line %d: expected key = value", lineNo)
		}
		key := strings.ToLower(strings.TrimSpace(line[:eq]))
		val := strings.TrimSpace(line[eq+1:])
		if i := strings.Index(val, " #"); i >= 0 {
			// Inline comment after a value (separated by whitespace).
			val = strings.TrimSpace(val[:i])
		}
		if !isKey(key) {
			return fmt.Errorf("line %d: unknown key %q (use %s)", lineNo, key, strings.Join(Keys, ", "))
		}
		if seen[key] {
			return fmt.Errorf("line %d: duplicate key %q", lineNo, key)
		}
		if err := validateValue(key, val); err != nil {
			return fmt.Errorf("line %d: %v", lineNo, err)
		}
		seen[key] = true
		switch key {
		case "base":
			cfg.Base = val
		case "compare":
			cfg.Compare = strings.ToLower(val)
		case "layout":
			cfg.Layout = strings.ToLower(val)
		case "theme":
			cfg.Theme = strings.ToLower(val)
		case "icons":
			cfg.Icons = strings.ToLower(val)
		case "whitespace":
			cfg.Whitespace = strings.ToLower(val)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return nil
}

func isKey(key string) bool {
	for _, k := range Keys {
		if k == key {
			return true
		}
	}
	return false
}

// validateValue checks that key's value is one of its accepted forms.
func validateValue(key, val string) error {
	lv := strings.ToLower(val)
	switch key {
	case "base":
		if val == "" {
			return fmt.Errorf("base needs a ref")
		}
	case "compare":
		if lv != "two-dot" && lv != "three-dot" {
			return fmt.Errorf("compare %q: use two-dot or three-dot", val)
		}
	case "layout":
		if lv != "auto" && lv != "unified" && lv != "split" {
			return fmt.Errorf("layout %q: use auto, unified or split", val)
		}
	case "theme":
		if lv != "auto" && lv != "dark" && lv != "light" {
			return fmt.Errorf("theme %q: use auto, dark or light", val)
		}
	case "icons":
		if !isBoolWord(lv) {
			return fmt.Errorf("icons %q: use 0, 1, true or false", val)
		}
	case "whitespace":
		if lv != "ignore" && !isBoolWord(lv) {
			return fmt.Errorf("whitespace %q: use ignore, 1, 0, true, false or off", val)
		}
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	return nil
}

func isBoolWord(v string) bool {
	switch v {
	case "0", "1", "true", "false", "off":
		return true
	}
	return false
}

// BoolWord interprets a validated icons/whitespace value as a bool.
func BoolWord(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "ignore":
		return true
	}
	return false
}

// Template is the commented default file written by `diffwalk config init`.
const Template = `# diffwalk configuration
#
# One "key = value" per line; lines starting with # are comments. Command-line
# flags override these values, and non-empty DIFFWALK_* environment variables
# override the file.
#
# base ref used when no positional base is given (default: auto-detected)
# base = origin/master
#
# comparison mode: two-dot (default) or three-dot
# compare = two-dot
#
# diff layout: auto (default, side-by-side on wide terminals), unified, split
# layout = auto
#
# colour theme: auto (default, follow terminal), dark, light
# theme = auto
#
# Nerd Font icons: 1/true (default) or 0/false
# icons = 1
#
# hide whitespace-only changes by default: ignore, 1, true (default off) or 0, false, off
# whitespace = off
`

// WriteDefault writes Template to path, creating parent directories as needed.
// It never overwrites an existing file: a conflict wraps os.ErrExist.
func WriteDefault(path string) error {
	if path == "" {
		return fmt.Errorf("cannot determine the config path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", os.ErrExist, path)
		}
		return err
	}
	if _, err := f.WriteString(Template); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Validate checks key and value with the same rules LoadFile applies and
// returns the normalized form to write back: compare/layout/theme lowercase,
// icons/whitespace lowercase boolean word, base trimmed. ok is false for an
// unknown key or an invalid value.
func Validate(key, val string) (string, bool) {
	k := strings.ToLower(strings.TrimSpace(key))
	v := strings.TrimSpace(val)
	if !isKey(k) {
		return "", false
	}
	if err := validateValue(k, v); err != nil {
		return "", false
	}
	switch k {
	case "base":
		return v, true
	default:
		return strings.ToLower(v), true
	}
}

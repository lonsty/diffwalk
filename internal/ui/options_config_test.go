package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// uiConfigEnv pins XDG_CONFIG_HOME to a temp dir and clears the DIFFWALK_*
// option env vars; it returns the config path inside it.
func uiConfigEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	for _, k := range []string{"DIFFWALK_BASE", "DIFFWALK_COMPARE", "DIFFWALK_LAYOUT", "DIFFWALK_THEME", "DIFFWALK_ICONS", "DIFFWALK_WHITESPACE", "NO_COLOR"} {
		t.Setenv(k, "")
	}
	return filepath.Join(dir, "diffwalk", "config")
}

func writeUIConfig(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOptionsFromConfigFile(t *testing.T) {
	path := uiConfigEnv(t)
	writeUIConfig(t, path, "base = origin/main\ncompare = three-dot\nlayout = unified\ntheme = light\nicons = 0\nwhitespace = ignore\n")
	opts := OptionsFromEnv()
	if opts.ConfigErr != "" {
		t.Fatalf("ConfigErr = %q", opts.ConfigErr)
	}
	if opts.Base != "origin/main" || opts.Compare.String() != "three-dot" || opts.Layout != layoutUnified ||
		opts.Theme.Name != "light" || opts.Icons || !opts.IgnoreWhitespace {
		t.Fatalf("config not applied: %+v", opts)
	}
	// Environment variables override the config file.
	t.Setenv("DIFFWALK_BASE", "HEAD~2")
	t.Setenv("DIFFWALK_COMPARE", "two-dot")
	t.Setenv("DIFFWALK_LAYOUT", "split")
	t.Setenv("DIFFWALK_THEME", "dark")
	t.Setenv("DIFFWALK_ICONS", "1")
	t.Setenv("DIFFWALK_WHITESPACE", "off")
	opts = OptionsFromEnv()
	if opts.Base != "HEAD~2" || opts.Compare.String() != "two-dot" || opts.Layout != layoutSplit ||
		opts.Theme.Name != "dark" || !opts.Icons || opts.IgnoreWhitespace {
		t.Fatalf("env did not override config: %+v", opts)
	}
}

func TestOptionsFromBrokenConfig(t *testing.T) {
	path := uiConfigEnv(t)
	writeUIConfig(t, path, "layout = unified\ncompare = bogus\n")
	opts := OptionsFromEnv()
	if opts.ConfigErr == "" || !strings.Contains(opts.ConfigErr, "line 2") {
		t.Fatalf("ConfigErr = %q", opts.ConfigErr)
	}
	// A broken file is ignored entirely; defaults apply.
	if opts.Layout != layoutAuto || opts.Compare.String() != "two-dot" {
		t.Fatalf("broken config applied partially: %+v", opts)
	}
	// The tree page status bar shows the error.
	_, m := newModelRepo(t)
	m.opts.ConfigErr = opts.ConfigErr
	m.width, m.height = 120, 30
	status, _ := treePage.Status(m)
	if !strings.Contains(status, "config: ") || !strings.Contains(status, "line 2") {
		t.Fatalf("tree status = %q", status)
	}
}

func TestOptionsConfigWhitespaceEnvWords(t *testing.T) {
	path := uiConfigEnv(t)
	writeUIConfig(t, path, "whitespace = ignore\n")
	// Unset env -> config on.
	if !OptionsFromEnv().IgnoreWhitespace {
		t.Fatal("config whitespace=ignore not applied")
	}
	// An env value outside the accepted set ("off") disables the view rather
	// than falling back to the config file.
	t.Setenv("DIFFWALK_WHITESPACE", "off")
	if OptionsFromEnv().IgnoreWhitespace {
		t.Fatal("DIFFWALK_WHITESPACE=off should disable")
	}
	t.Setenv("DIFFWALK_WHITESPACE", "")
	if !IgnoreWhitespaceFromEnv() {
		t.Fatal("IgnoreWhitespaceFromEnv should fall back to config")
	}
}

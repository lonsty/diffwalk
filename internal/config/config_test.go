package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathUsesXDGOrHome(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if got := Path(); got != filepath.Join(xdg, "diffwalk", "config") {
		t.Fatalf("Path() = %q", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	if got := Path(); got != filepath.Join(home, ".config", "diffwalk", "config") {
		t.Fatalf("Path() fallback = %q", got)
	}
}

func TestLoadFileParsesAndValidates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte("# c\n\nbase = origin/main\ncompare = THREE-DOT\nlayout = split\ntheme = light\nicons = 0\nwhitespace = ignore\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if cfg.Base != "origin/main" || cfg.Compare != "three-dot" || cfg.Layout != "split" || cfg.Theme != "light" || cfg.Icons != "0" || cfg.Whitespace != "ignore" {
		t.Fatalf("cfg = %+v", cfg)
	}
	if !BoolWord(cfg.Whitespace) || BoolWord(cfg.Icons) {
		t.Fatal("BoolWord mismatch")
	}
}

func TestLoadFileMissingIsEmpty(t *testing.T) {
	cfg, err := LoadFile(filepath.Join(t.TempDir(), "nope"))
	if err != nil || cfg.Base != "" || cfg.Layout != "" {
		t.Fatalf("missing file: cfg=%+v err=%v", cfg, err)
	}
}

func TestLoadFileErrors(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"no equals", "layout unified\n", "line 1"},
		{"unknown key", "foo = bar\n", `unknown key "foo"`},
		{"bad compare", "compare = bogus\n", "line 1: compare"},
		{"bad layout", "layout = grid\n", "line 1: layout"},
		{"bad theme", "theme = solarized\n", "line 1: theme"},
		{"bad icons", "icons = maybe\n", "line 1: icons"},
		{"bad whitespace", "whitespace = sometimes\n", "line 1: whitespace"},
		{"template off accepted", "whitespace = off\n", ""},
		{"empty base", "base = \n", "line 1: base needs a ref"},
		{"duplicate", "layout = split\nlayout = unified\n", `line 2: duplicate key "layout"`},
		{"line number", "# ok\n\n# ok\nlayout = nope\n", "line 4: layout"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			if err := os.WriteFile(path, []byte(c.body), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := LoadFile(path)
			if c.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("error missing path: %v", err)
			}
		})
	}
}

func TestWriteDefaultNoOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config")
	if err := WriteDefault(path); err != nil {
		t.Fatalf("WriteDefault: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != Template {
		t.Fatalf("written content mismatch: %v", err)
	}
	// The template itself must parse cleanly (comments only -> empty config).
	if cfg, err := LoadFile(path); err != nil || cfg.Base != "" {
		t.Fatalf("template does not load: %+v %v", cfg, err)
	}
	if err := WriteDefault(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("second write err = %v, want ErrExist", err)
	}
	if err := WriteDefault(""); err == nil {
		t.Fatal("empty path must fail")
	}
}

func TestGetAndBoolWord(t *testing.T) {
	cfg := Config{Base: "b", Compare: "c", Layout: "l", Theme: "t", Icons: "1", Whitespace: "w"}
	for k, want := range map[string]string{"base": "b", "compare": "c", "layout": "l", "theme": "t", "icons": "1", "whitespace": "w", "other": ""} {
		if got := cfg.Get(k); got != want {
			t.Fatalf("Get(%q) = %q want %q", k, got, want)
		}
	}
	for _, v := range []string{"1", "true", "TRUE", "ignore", " Ignore "} {
		if !BoolWord(v) {
			t.Fatalf("BoolWord(%q) = false", v)
		}
	}
	for _, v := range []string{"0", "false", "off", ""} {
		if BoolWord(v) {
			t.Fatalf("BoolWord(%q) = true", v)
		}
	}
}

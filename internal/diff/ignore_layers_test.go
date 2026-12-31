package diff

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepoIgnoreTemplateParsesToNoRules(t *testing.T) {
	tmpl := RepoIgnoreTemplate()
	if !strings.Contains(tmpl, "# diffwalk repository ignore rules") || !strings.Contains(tmpl, "!") {
		t.Fatalf("template missing header or negation hint:\n%s", tmpl)
	}
	if got := ParseIgnoreRules(tmpl).Rules(); len(got) != 0 {
		t.Fatalf("template must not contain active rules, got %+v", got)
	}
	if !strings.HasSuffix(tmpl, "\n") {
		t.Fatal("template must end with a newline")
	}
}

func TestWriteRepoIgnoreFile(t *testing.T) {
	dir := t.TempDir()
	if err := WriteRepoIgnoreFile(dir); err != nil {
		t.Fatalf("write: %v", err)
	}
	p := filepath.Join(dir, RepoIgnoreName)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != RepoIgnoreTemplate() {
		t.Fatalf("written content mismatch:\n%s", data)
	}
	// Existing file must not be overwritten.
	if err := os.WriteFile(p, []byte("*.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteRepoIgnoreFile(dir); !errors.Is(err, os.ErrExist) {
		t.Fatalf("second write: err = %v, want os.ErrExist", err)
	}
	if data, _ := os.ReadFile(p); string(data) != "*.md\n" {
		t.Fatalf("existing file overwritten: %q", data)
	}
	// An empty repository directory cannot be initialized.
	if err := WriteRepoIgnoreFile(""); err == nil {
		t.Fatal("empty repoDir must fail")
	}
}

func TestWriteRepoIgnoreFilePermissionError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o755) })
	err := WriteRepoIgnoreFile(dir)
	if err == nil || errors.Is(err, os.ErrExist) {
		t.Fatalf("write into read-only repo: err = %v, want permission error", err)
	}
}

func TestLoadIgnoreLayers(t *testing.T) {
	global := filepath.Join(t.TempDir(), "ignore")
	repo := t.TempDir()

	// No global file, no repo file: defaults only, Repo nil.
	layers, err := LoadIgnoreLayers(global, repo)
	if err != nil {
		t.Fatalf("missing both: %v", err)
	}
	if layers.Repo != nil || layers.Global == nil || layers.Effective == nil {
		t.Fatalf("layers = %+v", layers)
	}
	if !layers.Effective.Match("go.sum") || len(layers.Effective.Rules()) != len(layers.Global.Rules()) {
		t.Fatalf("effective must equal defaults when no repo file: %+v", layers.Effective.Rules())
	}

	// Global file present + repo file present.
	if err := os.WriteFile(global, []byte("*.txt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, RepoIgnoreName), []byte("!a.txt\n*.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	layers, err = LoadIgnoreLayers(global, repo)
	if err != nil {
		t.Fatalf("both files: %v", err)
	}
	if layers.Repo == nil || !layers.Repo.Match("notes.md") || layers.Repo.Match("a.txt") {
		t.Fatalf("repo layer wrong: %+v", layers.Repo.Rules())
	}
	if !layers.Global.Match("a.txt") || layers.Global.Match("notes.md") {
		t.Fatalf("global layer wrong: %+v", layers.Global.Rules())
	}
	// Effective: repo negation re-enables a.txt, repo *.md hides notes.md,
	// and the built-in default go.sum is replaced by the global file.
	if layers.Effective.Match("a.txt") || !layers.Effective.Match("notes.md") || layers.Effective.Match("go.sum") {
		t.Fatalf("effective wrong: %+v", layers.Effective.Rules())
	}
	// The legacy wrapper must match Effective.
	eff, err := LoadEffectiveIgnoreRules(global, repo)
	if err != nil {
		t.Fatalf("effective wrapper: %v", err)
	}
	if len(eff.Rules()) != len(layers.Effective.Rules()) {
		t.Fatalf("wrapper rules = %+v", eff.Rules())
	}
	for i, info := range eff.Rules() {
		if info != layers.Effective.Rules()[i] {
			t.Fatalf("wrapper rule %d = %+v, want %+v", i, info, layers.Effective.Rules()[i])
		}
	}
	// Rules from the repo layer are tagged "repo".
	repoRule := false
	for _, info := range layers.Repo.Rules() {
		if info.Source != "repo" {
			t.Fatalf("repo rule source = %q", info.Source)
		}
		repoRule = true
	}
	if !repoRule {
		t.Fatal("repo layer has no rules")
	}
}

func TestLoadIgnoreLayersErrors(t *testing.T) {
	global := filepath.Join(t.TempDir(), "ignore")
	repo := t.TempDir()

	// Repo path is a directory: error mentions directory, Global still usable.
	if err := os.Mkdir(filepath.Join(repo, RepoIgnoreName), 0o755); err != nil {
		t.Fatal(err)
	}
	layers, err := LoadIgnoreLayers(global, repo)
	if err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("dir repo: err = %v", err)
	}
	if layers.Repo != nil || layers.Global == nil || layers.Effective == nil {
		t.Fatalf("dir repo layers = %+v", layers)
	}
	if !layers.Effective.Match("go.sum") {
		t.Fatal("defaults must remain effective when the repo file is a directory")
	}
	if err := os.Remove(filepath.Join(repo, RepoIgnoreName)); err != nil {
		t.Fatal(err)
	}

	// Global path is a directory: error mentions directory, defaults usable.
	if err := os.Mkdir(global, 0o755); err != nil {
		t.Fatal(err)
	}
	layers, err = LoadIgnoreLayers(global, repo)
	if err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("dir global: err = %v", err)
	}
	if layers.Effective == nil || !layers.Effective.Match("go.sum") {
		t.Fatalf("defaults must remain effective when global is a directory: %+v", layers)
	}
}

func TestLoadIgnoreLayersUnreadableLocalStillErrors(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	global := filepath.Join(t.TempDir(), "ignore")
	repo := t.TempDir()
	p := filepath.Join(repo, RepoIgnoreName)
	if err := os.WriteFile(p, []byte("*.md\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(p, 0o644) })
	layers, err := LoadIgnoreLayers(global, repo)
	if err == nil {
		t.Fatal("unreadable repo file must report an error")
	}
	if layers.Repo != nil {
		t.Fatalf("unreadable repo layer must stay nil: %+v", layers.Repo)
	}
	if !layers.Effective.Match("go.sum") {
		t.Fatal("base defaults must remain effective")
	}
}

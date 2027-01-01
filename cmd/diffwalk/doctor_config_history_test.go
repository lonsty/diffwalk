package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// doctorCheckByName finds a check in the doctor JSON report.
func doctorCheckByName(t *testing.T, out, name string) doctorCheck {
	t.Helper()
	var rep doctorReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("doctor json: %v\n%s", err, out)
	}
	for _, ch := range rep.Checks {
		if ch.Name == name {
			return ch
		}
	}
	t.Fatalf("check %q missing from %v", name, rep.Checks)
	return doctorCheck{}
}

// TestDoctorConfigAndHistoryDefaults: with no config file and no history.json
// both new checks are ok and report their path as absent.
func TestDoctorConfigAndHistoryDefaults(t *testing.T) {
	dir, home := doctorRepo(t)
	code, out, errs := runDoctor(t, dir, "--json")
	if code != 0 {
		t.Fatalf("doctor: code=%d stderr=%q", code, errs)
	}
	cfgChk := doctorCheckByName(t, out, "config")
	if cfgChk.Status != "ok" || !strings.Contains(cfgChk.Detail, "absent (") || !strings.Contains(cfgChk.Detail, "; defaults") {
		t.Fatalf("config check = %+v", cfgChk)
	}
	histChk := doctorCheckByName(t, out, "history")
	if histChk.Status != "ok" || !strings.Contains(histChk.Detail, "absent (") || !strings.Contains(histChk.Detail, filepath.Join(home, "history.json")) {
		t.Fatalf("history check = %+v", histChk)
	}
}

// TestDoctorConfigOverrides: known config keys and DIFFWALK_* env values are
// listed with their source, env winning over the file (invalid env values
// fall back to the default and are not reported as active).
func TestDoctorConfigOverrides(t *testing.T) {
	dir, _ := doctorRepo(t)
	cfgDir := os.Getenv("XDG_CONFIG_HOME")
	cfgPath := filepath.Join(cfgDir, "diffwalk", "config")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("layout = unified\ntheme = light\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIFFWALK_THEME", "dark")
	t.Setenv("NO_COLOR", "")
	code, out, errs := runDoctor(t, dir, "--json")
	if code != 0 {
		t.Fatalf("doctor: code=%d stderr=%q", code, errs)
	}
	chk := doctorCheckByName(t, out, "config")
	if chk.Status != "ok" || !strings.Contains(chk.Detail, "layout=unified (file)") || !strings.Contains(chk.Detail, "theme=dark (env)") {
		t.Fatalf("config check = %+v", chk)
	}
	if strings.Contains(chk.Detail, "theme=light") {
		t.Fatalf("env value should win over the file: %q", chk.Detail)
	}
	// An invalid env value is ignored like config show does; NO_COLOR turns
	// theme into mono (env) and wins over DIFFWALK_THEME.
	t.Setenv("DIFFWALK_LAYOUT", "grid")
	t.Setenv("NO_COLOR", "1")
	_, out2, _ := runDoctor(t, dir, "--json")
	chk2 := doctorCheckByName(t, out2, "config")
	// An invalid DIFFWALK_LAYOUT resolves to the default (as config show
	// does), so layout is not reported; NO_COLOR makes theme mono (env).
	if chk2.Status != "ok" || strings.Contains(chk2.Detail, "layout=") || !strings.Contains(chk2.Detail, "theme=mono (env)") {
		t.Fatalf("config check with invalid env/NO_COLOR = %+v", chk2)
	}
	// --jsonl carries the same checks as one object per line (restore the
	// normal env before this run so layout=unified (file) is the override).
	t.Setenv("DIFFWALK_LAYOUT", "")
	t.Setenv("NO_COLOR", "")
	code, jl, errs := runDoctor(t, dir, "--jsonl")
	if code != 0 || errs != "" {
		t.Fatalf("doctor --jsonl: code=%d errs=%q", code, errs)
	}
	found := false
	for _, ln := range nonEmptyLines(jl) {
		var ch doctorCheck
		if err := json.Unmarshal([]byte(ln), &ch); err == nil && ch.Name == "config" && strings.Contains(ch.Detail, "layout=unified (file)") {
			found = true
		}
	}
	if !found {
		t.Fatalf("jsonl missing config check with overrides:\n%s", jl)
	}
}

// TestDoctorConfigInvalid: a malformed config file is a warn (doctor exits 0)
// naming the parse error.
func TestDoctorConfigInvalid(t *testing.T) {
	dir, _ := doctorRepo(t)
	cfgDir := os.Getenv("XDG_CONFIG_HOME")
	cfgPath := filepath.Join(cfgDir, "diffwalk", "config")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("layout\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runDoctor(t, dir, "--json")
	if code != 0 {
		t.Fatalf("dry-run invalid config should stay exit 0: code=%d stderr=%q", code, errs)
	}
	chk := doctorCheckByName(t, out, "config")
	if chk.Status != "warn" || !strings.Contains(chk.Detail, "config invalid") || !strings.Contains(chk.Detail, "; defaults") {
		t.Fatalf("invalid config check = %+v", chk)
	}
}

// TestDoctorHistoryStates: entries and kinds are counted; corrupt JSON is a
// fail (exit 1); an unsupported version is a warn; doctor never writes the
// history file.
func TestDoctorHistoryStates(t *testing.T) {
	dir, home := doctorRepo(t)
	histPath := filepath.Join(home, "history.json")
	body := `{"version":1,"histories":{"tree-filter":["a","b"],"diff-search":["x"]}}`
	if err := os.WriteFile(histPath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runDoctor(t, dir, "--json")
	if code != 0 {
		t.Fatalf("doctor valid history: code=%d stderr=%q", code, errs)
	}
	chk := doctorCheckByName(t, out, "history")
	if chk.Status != "ok" || !strings.Contains(chk.Detail, "2 inputs, 3 entries") {
		t.Fatalf("history check = %+v", chk)
	}
	// Unknown kinds and blank entries are not counted (the UI drops them).
	if err := os.WriteFile(histPath, []byte(`{"version":1,"histories":{"old-kind":["a"],"tree-filter":["","  "],"diff-search":["x"]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runDoctor(t, dir, "--json")
	chk = doctorCheckByName(t, out, "history")
	if code != 0 || !strings.Contains(chk.Detail, "1 inputs, 1 entries") {
		t.Fatalf("history unknown kinds/blank: code=%d check=%+v", code, chk)
	}
	// Unsupported version: warn, exit 0, detail explains it is not overwritten.
	if err := os.WriteFile(histPath, []byte(`{"version":2,"histories":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runDoctor(t, dir, "--json")
	chk = doctorCheckByName(t, out, "history")
	if code != 0 || chk.Status != "warn" || !strings.Contains(chk.Detail, "unsupported history version 2") || !strings.Contains(chk.Detail, "not overwritten") {
		t.Fatalf("history version 2: code=%d check=%+v", code, chk)
	}
	// Corrupt JSON: fail and exit 1.
	if err := os.WriteFile(histPath, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runDoctor(t, dir, "--json")
	chk = doctorCheckByName(t, out, "history")
	if code != 1 || chk.Status != "fail" {
		t.Fatalf("history corrupt: code=%d check=%+v", code, chk)
	}
	// The file is untouched by doctor (same bytes).
	got, err := os.ReadFile(histPath)
	if err != nil || string(got) != "{not json" {
		t.Fatalf("doctor modified history.json: %q err=%v", string(got), err)
	}
}

// TestDoctorConfigHistoryTextAndUsage: text rows carry the new check names and
// the usage/README mention them.
func TestDoctorConfigHistoryTextAndUsage(t *testing.T) {
	dir, _ := doctorRepo(t)
	code, out, _ := runDoctor(t, dir)
	if code != 0 || !strings.Contains(out, "config    ") || !strings.Contains(out, "history   ") {
		t.Fatalf("text doctor missing new checks (code=%d):\n%s", code, out)
	}
	_, help, _ := runDoctor(t, dir, "--help")
	if !strings.Contains(help, "config, history") {
		t.Fatalf("doctor usage missing new checks")
	}
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil || !strings.Contains(string(readme), "history.json") {
		t.Fatalf("README missing doctor history documentation: %v", err)
	}
}

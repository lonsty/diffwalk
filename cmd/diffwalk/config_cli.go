package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lonsty/diffwalk/internal/config"
	"github.com/lonsty/diffwalk/internal/git"
)

// configCLI holds the injectable environment for `diffwalk config`.
type configCLI struct {
	stdout io.Writer
	stderr io.Writer
}

var configSubSummaries = [][2]string{{"path", "print the config file path"}, {"show", "print effective values and their sources"}, {"init", "write a commented config template (never overwrites)"}, {"set", "set a config key"}, {"unset", "remove a config key"}}

var configUsage = legacyGroupDoc("diffwalk config — show, init, set or unset settings", legacyConfigUsage, configSubSummaries)

// ConfigSubDoc is the per-subcommand help document (same text as config <sub> --help).
func configSubDoc(sub string) usageDoc {
	return legacySubDoc("config", "diffwalk config "+sub+" — "+subUsageSummary(configSubSummaries, sub), legacyConfigUsage, sub, subNames(configSubSummaries))
}

const legacyConfigUsage = `usage:
  diffwalk config path [--json|--jsonl]
  diffwalk config show [--json|--jsonl]
  diffwalk config init
  diffwalk config set [--dry-run] [--json|--jsonl] KEY VALUE
  diffwalk config unset [--dry-run] [--json|--jsonl] KEY [KEY...]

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
set validates KEY (base, compare, layout, theme, icons, whitespace) and
VALUE (the same rules the file parser enforces, normalized to lowercase),
replaces the key's line in place or appends it (a missing file starts from
the default template), and writes atomically; comments and other keys are
kept. unset removes the listed keys' assignment lines (a key that is not
set is a no-op); unknown keys exit 2 before anything is written. Both accept
--dry-run (print what would change, write nothing) and --json/--jsonl
({path,key,value,changed} / {path,keys,removed,changed}, plus dryRun when
previewing).
--jsonl cannot be combined with --json (exit 2); unknown flags or
subcommands exit 2. path and show are read-only; none create the database or
any directory except init and set creating the config directory.
`

func runConfigCLI(args []string) int {
	c := &configCLI{stdout: os.Stdout, stderr: os.Stderr}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, configUsage))
		return 2
	}
	return c.run(args)
}

func (c *configCLI) run(args []string) int {
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help", "-?":
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, configUsage))
		return 0
	case "path":
		return c.cmdPath(rest)
	case "show":
		return c.cmdShow(rest)
	case "init":
		return c.cmdInit(rest)
	case "set":
		return c.cmdSet(rest)
	case "unset":
		return c.cmdUnset(rest)
	default:
		fmt.Fprintf(c.stderr, "diffwalk config: unknown subcommand %q%s\n\n%s", sub, suggestNote(sub, append(subNames(configSubSummaries), "help")), usageTextFor(c.stderr, configUsage))
		return 2
	}
}

// subHelp reports whether args asks for help (-h/--help), printing the usage
// and returning true so the caller exits 0.
func (c *configCLI) subHelp(sub string, args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" || a == "-?" || a == "help" {
			fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, configSubDoc(sub)))
			return true
		}
	}
	return false
}

// parseSimple parses the shared path/show flags. It returns (pf, exitCode, ok)
// where ok is false when the caller should return exitCode immediately.
func (c *configCLI) parseSimple(sub string, args []string) (parsedFlags, int, bool) {
	if c.subHelp(sub, args) {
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
	if c.subHelp("init", args) {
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

type configSetResult struct {
	Path    string `json:"path"`
	Key     string `json:"key"`
	Value   string `json:"value"`
	Changed bool   `json:"changed"`
	DryRun  bool   `json:"dryRun,omitempty"`
}

type configUnsetResult struct {
	Path    string   `json:"path"`
	Keys    []string `json:"keys"`
	Removed []string `json:"removed"`
	Changed bool     `json:"changed"`
	DryRun  bool     `json:"dryRun,omitempty"`
}

// configEntryLine reports whether line is an active "key = value" assignment
// for key (comments, blank lines and other keys do not match).
func configEntryLine(line, key string) bool {
	t := strings.TrimSpace(line)
	if t == "" || strings.HasPrefix(t, "#") {
		return false
	}
	eq := strings.IndexByte(t, '=')
	if eq < 0 {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(t[:eq]), key)
}

// configInlineComment returns the " #..." suffix of an assignment line (the
// part parseInto ignores) so set can keep it when rewriting the line.
func configInlineComment(line string) string {
	eq := strings.IndexByte(line, '=')
	if eq < 0 {
		return ""
	}
	val := line[eq+1:]
	if i := strings.Index(val, " #"); i >= 0 {
		return val[i:]
	}
	return ""
}

// setConfigLine replaces key's assignment line with "key = value" (keeping a
// trailing inline comment when the old line had one) or appends one when key
// is absent; every other line, including comments and blank lines, is kept
// verbatim. A validated config file has at most one line per key.
func setConfigLine(text, key, value string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines)+1)
	replaced := false
	for _, line := range lines {
		if !replaced && configEntryLine(line, key) {
			out = append(out, key+" = "+value+configInlineComment(line))
			replaced = true
			continue
		}
		out = append(out, line)
	}
	res := strings.Join(out, "\n")
	if !replaced {
		if res != "" && !strings.HasSuffix(res, "\n") {
			res += "\n"
		}
		res += key + " = " + value + "\n"
	}
	return res
}

// unsetConfigLines removes every assignment line of the listed keys and
// returns the text plus the keys whose lines were actually removed (in the
// caller's key order).
func unsetConfigLines(text string, keys []string) (string, []string) {
	keySet := make(map[string]bool, len(keys))
	for _, k := range keys {
		keySet[k] = true
	}
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		dropped := false
		for key := range keySet {
			if configEntryLine(line, key) {
				dropped = true
				break
			}
		}
		if !dropped {
			out = append(out, line)
		}
	}
	res := strings.Join(out, "\n")
	removed := make([]string, 0, len(keys))
	for _, key := range keys {
		for _, line := range lines {
			if configEntryLine(line, key) {
				removed = append(removed, key)
				break
			}
		}
	}
	return res, removed
}

// writeConfigAtomic replaces path with data through a same-directory temp
// file and rename, preserving an existing file's mode (0644 for new files).
func writeConfigAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	f, err := os.CreateTemp(dir, ".config.tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// readConfigForEdit loads the current config text for set/unset: a missing
// file yields base (Template for set, "" for unset) and existed=false; an
// unreadable or malformed existing file is an error so a broken file is
// never rewritten silently.
func readConfigForEdit(path string, missingBase string) (text string, existed bool, err error) {
	data, rerr := os.ReadFile(path)
	if rerr != nil {
		if errors.Is(rerr, os.ErrNotExist) {
			return missingBase, false, nil
		}
		return "", false, rerr
	}
	if _, lerr := config.LoadFile(path); lerr != nil {
		return "", true, lerr
	}
	return string(data), true, nil
}

func (c *configCLI) cmdSet(args []string) int {
	if c.subHelp("set", args) {
		return 0
	}
	pf, err := parseFlags(args, nil, []string{"json", "jsonl", "dry-run"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk config set: %v\n", err)
		return 2
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk config set: --jsonl cannot be combined with --json")
		return 2
	}
	if len(pf.pos) != 2 {
		fmt.Fprintln(c.stderr, "diffwalk config set: usage: diffwalk config set [--dry-run] [--json|--jsonl] KEY VALUE")
		return 2
	}
	rawKey, rawVal := pf.pos[0], pf.pos[1]
	key := strings.ToLower(strings.TrimSpace(rawKey))
	val, ok := config.Validate(key, rawVal)
	if !ok {
		if !configKeyKnown(key) {
			fmt.Fprintf(c.stderr, "diffwalk config set: unknown key %q (use %s)\n", rawKey, strings.Join(config.Keys, ", "))
		} else {
			fmt.Fprintf(c.stderr, "diffwalk config set: invalid value %q for %s\n", rawVal, key)
		}
		return 2
	}
	path := config.Path()
	if path == "" {
		fmt.Fprintln(c.stderr, "diffwalk config set: cannot resolve the config path (HOME and XDG_CONFIG_HOME unset)")
		return 1
	}
	text, _, err := readConfigForEdit(path, config.Template)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk config set: %v\n", err)
		return 1
	}
	updated := setConfigLine(text, key, val)
	changed := updated != text
	dryRun := pf.bools["dry-run"]
	if changed && !dryRun {
		if err := writeConfigAtomic(path, []byte(updated)); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk config set: %v\n", err)
			return 1
		}
	}
	res := configSetResult{Path: path, Key: key, Value: val, Changed: changed, DryRun: dryRun}
	if pf.bools["json"] || pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		if pf.bools["json"] {
			enc.SetIndent("", "  ")
		}
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk config set: %v\n", err)
			return 1
		}
		return 0
	}
	if dryRun {
		if changed {
			fmt.Fprintf(c.stdout, "would set %s = %s\n", key, val)
		} else {
			fmt.Fprintf(c.stdout, "would set %s = %s (unchanged)\n", key, val)
		}
		return 0
	}
	if changed {
		fmt.Fprintf(c.stdout, "set %s = %s in %s\n", key, val, path)
	} else {
		fmt.Fprintf(c.stdout, "%s = %s is already set\n", key, val)
	}
	return 0
}

// configKeyKnown reports whether key (already lowercased/trimmed) is one of
// the accepted configuration keys.
func configKeyKnown(key string) bool {
	for _, k := range config.Keys {
		if k == key {
			return true
		}
	}
	return false
}

func (c *configCLI) cmdUnset(args []string) int {
	if c.subHelp("unset", args) {
		return 0
	}
	pf, err := parseFlags(args, nil, []string{"json", "jsonl", "dry-run"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk config unset: %v\n", err)
		return 2
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk config unset: --jsonl cannot be combined with --json")
		return 2
	}
	if len(pf.pos) == 0 {
		fmt.Fprintln(c.stderr, "diffwalk config unset: usage: diffwalk config unset [--dry-run] [--json|--jsonl] KEY [KEY...]")
		return 2
	}
	keys := make([]string, 0, len(pf.pos))
	seenKey := map[string]bool{}
	for _, raw := range pf.pos {
		key := strings.ToLower(strings.TrimSpace(raw))
		if !configKeyKnown(key) {
			fmt.Fprintf(c.stderr, "diffwalk config unset: unknown key %q (use %s)\n", raw, strings.Join(config.Keys, ", "))
			return 2
		}
		if seenKey[key] {
			continue
		}
		seenKey[key] = true
		keys = append(keys, key)
	}
	path := config.Path()
	if path == "" {
		fmt.Fprintln(c.stderr, "diffwalk config unset: cannot resolve the config path (HOME and XDG_CONFIG_HOME unset)")
		return 1
	}
	text, existed, err := readConfigForEdit(path, "")
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk config unset: %v\n", err)
		return 1
	}
	updated, removed := unsetConfigLines(text, keys)
	if !existed {
		removed = []string{}
	}
	changed := existed && updated != text
	dryRun := pf.bools["dry-run"]
	if changed && !dryRun {
		if err := writeConfigAtomic(path, []byte(updated)); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk config unset: %v\n", err)
			return 1
		}
	}
	if removed == nil {
		removed = []string{}
	}
	res := configUnsetResult{Path: path, Keys: keys, Removed: removed, Changed: changed, DryRun: dryRun}
	if pf.bools["json"] || pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		if pf.bools["json"] {
			enc.SetIndent("", "  ")
		}
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk config unset: %v\n", err)
			return 1
		}
		return 0
	}
	if len(removed) == 0 {
		fmt.Fprintln(c.stdout, "nothing to unset")
		return 0
	}
	for _, key := range removed {
		if dryRun {
			fmt.Fprintf(c.stdout, "would unset %s\n", key)
		} else {
			fmt.Fprintf(c.stdout, "unset %s\n", key)
		}
	}
	return 0
}

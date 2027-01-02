package main

import (
	"bytes"
	"strings"
	"testing"
)

func runHelp(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &helpCLI{stdout: &out, stderr: &errb}
	code := c.run(args)
	return code, out.String(), errb.String()
}

// TestHelpSubcommandTopics guards "diffwalk help" dispatch: no args prints the
// top-level help, a command name prints its group usage, sub names resolve to
// the group, and help keys prints the full key reference.
func TestHelpSubcommandTopics(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	code, out, errs := runHelp(t)
	if code != 0 || errs != "" {
		t.Fatalf("help: code=%d stderr=%q", code, errs)
	}
	for _, want := range []string{"USAGE", "COMMANDS", "OPTIONS", "ENVIRONMENT", "FILES", "EXAMPLES"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help missing %q:\n%s", want, out)
		}
	}
	if strings.HasPrefix(out, "diffwalk keys —") || strings.Contains(out, "\nKEYS\n") || strings.Contains(out, "  navigation:\n") {
		t.Fatal("top-level help must not dump the keymap")
	}
	// Every command group resolves to the same usage its --help prints.
	cases := map[string]string{
		"comment":    commentUsage,
		"ignore":     ignoreUsage,
		"mark":       markUsage,
		"bookmark":   bookmarkUsage,
		"completion": completionUsage,
		"doctor":     doctorUsage,
		"stats":      statsUsage,
		"config":     configUsage,
	}
	for topic, raw := range cases {
		code, out, errs := runHelp(t, topic)
		if code != 0 || errs != "" {
			t.Fatalf("help %s: code=%d stderr=%q", topic, code, errs)
		}
		if out != usageText(raw) {
			t.Fatalf("help %s text differs from %s --help", topic, topic)
		}
		// A known sub name resolves to its group; an unknown one is a usage
		// error naming the subcommand.
		if topic != "doctor" && topic != "stats" {
			sub := topic + " list"
			switch topic {
			case "completion":
				sub = "completion bash"
			case "config":
				sub = "config show"
			case "ignore":
				sub = "ignore rules"
			case "bookmark":
				sub = "bookmark checks"
			}
			// Every group's subcommand help is its own document (USAGE scoped
			// to the subcommand), not the group overview.
			wantSub := out
			switch topic {
			case "comment":
				wantSub = commentSubText("list")
			case "mark":
				wantSub = usageDocText(markSubDoc("list"))
			case "bookmark":
				wantSub = usageDocText(bookmarkSubDoc("checks"))
			case "ignore":
				wantSub = usageDocText(ignoreSubDoc("rules"))
			case "config":
				wantSub = usageDocText(configSubDoc("show"))
			case "completion":
				wantSub = usageDocText(completionSubDoc("bash"))
			}
			if code, out2, _ := runHelp(t, strings.Fields(sub)...); code != 0 || out2 != wantSub {
				t.Fatalf("help %s: code=%d, differs from expected usage", sub, code)
			}
			if code, _, errs := runHelp(t, topic, "bogus"); code != 2 || !strings.Contains(errs, "unknown subcommand") {
				t.Fatalf("help %s bogus: code=%d errs=%q", topic, code, errs)
			}
		}
	}
	// help keys: full key reference with the same entries as the keymap usage.
	code, out, errs = runHelp(t, "keys")
	flatKeys := strings.Join(strings.Fields(out), " ")
	if code != 0 || errs != "" || !strings.HasPrefix(out, "diffwalk keys — full TUI key reference\n\nsections: ") || !strings.Contains(flatKeys, "sections: navigation · tree · repo picker · ref picker · diff · comment editor · comments · claude sessions · help · mouse KEYS") || !strings.Contains(out, "  tree:\n") || !strings.Contains(out, "  diff:\n") {
		t.Fatalf("help keys: code=%d stderr=%q out=%.120q", code, errs, out)
	}
	code, out2, _ := runHelp(t, "keys")
	if out != out2 {
		t.Fatal("help keys output not deterministic")
	}
	// help version mirrors --version.
	if code, out, _ := runHelp(t, "version"); code != 0 || !strings.HasPrefix(out, "diffwalk ") {
		t.Fatalf("help version: code=%d out=%q", code, out)
	}
	// help help prints the help usage itself.
	if code, out, _ := runHelp(t, "help"); code != 0 || !strings.Contains(out, "diffwalk help") {
		t.Fatalf("help help: code=%d out=%.80q", code, out)
	}
}

// TestHelpSubcommandErrors guards unknown topics, extra arguments and the
// -h/--help flag: usage errors exit 2 on stderr, flags win and exit 0.
func TestHelpSubcommandErrors(t *testing.T) {
	code, out, errs := runHelp(t, "nosuch")
	if code != 2 || out != "" || !strings.Contains(errs, "unknown topic") || !strings.Contains(errs, "diffwalk help") {
		t.Fatalf("unknown topic: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = runHelp(t, "keys", "extra")
	if code != 2 || out != "" || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("keys extra: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = runHelp(t, "-h")
	if code != 0 || errs != "" || !strings.Contains(out, "diffwalk help [COMMAND...]") || !strings.Contains(out, "help keys") {
		t.Fatalf("-h: code=%d errs=%q out=%.80q", code, errs, out)
	}
	code, out, errs = runHelp(t, "--help")
	if code != 0 || errs != "" || !strings.Contains(out, "diffwalk help") {
		t.Fatalf("--help: code=%d errs=%q", code, errs)
	}
	// -- terminates the flag scan: the word after it is the topic, and a
	// topic after -- is a literal (so "-- keys" still prints the keys, while
	// "-- --help" is an unknown topic, not the help flag).
	code, out, errs = runHelp(t, "--", "keys")
	if code != 0 || errs != "" || !strings.HasPrefix(out, "diffwalk keys — full TUI key reference\n") {
		t.Fatalf("-- keys: code=%d errs=%q out=%.60q", code, errs, out)
	}
	code, out, errs = runHelp(t, "--", "--help")
	if code != 2 || out != "" || !strings.Contains(errs, "unknown topic") {
		t.Fatalf("-- --help: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = runHelp(t, "comment", "list", "extra")
	if code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("comment list extra: code=%d errs=%q", code, errs)
	}
}

// TestTopHelpSections guards the top-level --help layout: titled sections in
// order, a COMMANDS row per command with the help row, and no keymap dump.
func TestTopHelpSections(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	out := usageTopText()
	order := []string{"USAGE", "COMMANDS", "OPTIONS", "ENVIRONMENT", "FILES", "EXAMPLES"}
	last := -1
	for _, sec := range order {
		idx := strings.Index(out, "\n"+sec+"\n")
		if idx < 0 {
			t.Fatalf("top help missing section %q:\n%s", sec, out)
		}
		if idx < last {
			t.Fatalf("section %q out of order", sec)
		}
		last = idx
	}
	for _, cmd := range []string{"comment", "mark", "bookmark", "ignore", "stats", "config", "doctor", "completion", "help", "version"} {
		if !strings.Contains(out, "\n  "+cmd+" ") {
			t.Fatalf("COMMANDS missing %q", cmd)
		}
	}
	for _, env := range []string{"DIFFWALK_HOME", "DIFFWALK_BASE", "DIFFWALK_COMPARE", "DIFFWALK_LAYOUT", "DIFFWALK_WHITESPACE", "DIFFWALK_THEME", "DIFFWALK_ICONS", "NO_COLOR"} {
		if !strings.Contains(out, env) {
			t.Fatalf("ENVIRONMENT missing %q", env)
		}
	}
	for _, file := range []string{"diffwalk.db", "history.json", "diffwalk/config", "diffwalk/ignore", ".diffwalkignore"} {
		if !strings.Contains(out, file) {
			t.Fatalf("FILES missing %q", file)
		}
	}
	if !strings.Contains(out, "diffwalk help keys") || !strings.Contains(out, "diffwalk <command> --help") {
		t.Fatalf("top help missing pointers to command help and help keys")
	}
}

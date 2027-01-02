package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lonsty/diffwalk/internal/ui"
)

// helpDoc is the structured help for the help subcommand itself.
func helpDoc() usageDoc {
	return usageDoc{
		Title: "diffwalk help — show help for a command or the key reference",
		Usage: []string{
			"diffwalk help [COMMAND...]",
			"diffwalk help keys",
			"diffwalk help ?",
		},
		Sections: []usageSection{
			{Heading: "NOTES", Lines: usageNotes(
				"With no arguments it prints the top-level help (USAGE, COMMANDS, OPTIONS, ENVIRONMENT, FILES, EXAMPLES); \"?\" (or \"diffwalk ?\" / \"diffwalk -?\") prints the same top-level help.",
				"With a command name (comment, mark, bookmark, ignore, stats, config, doctor, completion) it prints that command's help, the same text as \"diffwalk <command> --help\"; subcommand names are accepted too and resolve to the same group help (comment, ignore, config, mark and bookmark subcommands print their own document, the same as \"diffwalk <group> <subcommand> --help\").",
				"\"help keys\" prints the full TUI key reference derived from the single keymap table (the same source as the \"?\" overlay and the README key tables).",
				"Read-only: never touches a repository, the database or the config file.",
			)},
		},
	}
}

var helpUsage = helpDoc().render()

func runHelpCLI(args []string) int {
	c := &helpCLI{stdout: os.Stdout, stderr: os.Stderr}
	return c.run(args)
}

type helpCLI struct {
	stdout io.Writer
	stderr io.Writer
}

// helpGroupUsage maps each command group to its usage text and its known
// subcommand names (sub names resolve to the same group help; unknown ones
// are usage errors).
// helpGroups lists each command group's usage text, known subcommands and an
// optional per-subcommand help resolver (comment has structured per-subcommand
// help; the other groups answer every subcommand with the group usage).
type helpGroup struct {
	usage   string
	subs    []string
	subHelp func(sub string) (usageDoc, bool)
}

// genericSubHelp wraps a per-subcommand usageDoc resolver so unknown
// subcommand names ("help") fall back to the group overview.
func genericSubHelp(doc func(string) usageDoc, subs ...string) func(string) (usageDoc, bool) {
	return func(sub string) (usageDoc, bool) {
		for _, s := range subs {
			if s == sub {
				return doc(sub), true
			}
		}
		return usageDoc{}, false
	}
}

var helpGroupUsage = map[string]helpGroup{
	"comment": {commentUsage, append(append([]string{}, commentSubOrder...), "help"), func(sub string) (usageDoc, bool) {
		if sub == "help" {
			return usageDoc{}, false
		}
		return commentSubDoc(sub), true
	}},
	"ignore":     {ignoreUsage, []string{"check", "rules", "path", "init", "help"}, genericSubHelp(ignoreSubDoc, "check", "rules", "path", "init")},
	"mark":       {markUsage, []string{"list", "add", "remove", "clear", "prune", "help"}, genericSubHelp(markSubDoc, "list", "add", "remove", "clear", "prune")},
	"bookmark":   {bookmarkUsage, []string{"list", "add", "remove", "clear", "checks", "prune", "help"}, genericSubHelp(bookmarkSubDoc, "list", "add", "remove", "clear", "checks", "prune")},
	"completion": {completionUsage, []string{"bash", "zsh", "fish", "help"}, genericSubHelp(completionSubDoc, "bash", "zsh", "fish")},
	"doctor":     {doctorUsage, nil, nil},
	"stats":      {statsUsage, nil, nil},
	"config":     {configUsage, []string{"path", "show", "init", "set", "unset", "help"}, genericSubHelp(configSubDoc, "path", "show", "init", "set", "unset")},
}

// helpTopicCandidates lists the top-level topic names accepted after
// "diffwalk help" (subcommands need the two-word "help <group> <sub>" form,
// so they are not top-level suggestions).
func helpTopicCandidates() []string {
	out := []string{"keys", "version", "help", "?"}
	for group := range helpGroupUsage {
		out = append(out, group)
	}
	return out
}

func helpTopicNames() string {
	return "comment, mark, bookmark, ignore, stats, config, doctor, completion, keys, version, help, ?"
}

// run dispatches "diffwalk help": no arguments prints the top-level help,
// "keys" prints the full key reference, a command (or its subcommand) prints
// that command group's usage, and -h/--help prints the help usage itself. A
// "--" terminator is consumed before the topic; flags after it are topics.
func (c *helpCLI) run(args []string) int {
	for i, a := range args {
		if a == "--" {
			args = append(append([]string{}, args[:i]...), args[i+1:]...)
			break
		}
		if a == "-h" || a == "--help" || a == "-?" {
			fmt.Fprint(c.stdout, usageTextFor(c.stdout, helpUsage))
			return 0
		}
	}
	if len(args) == 0 {
		fmt.Fprint(c.stdout, usageTopTextFor(c.stdout))
		return 0
	}
	topic := args[0]
	rest := args[1:]
	switch topic {
	case "?":
		if len(rest) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk help: unexpected argument %q\n\n%s", rest[0], usageTextFor(c.stderr, helpUsage))
			return 2
		}
		fmt.Fprint(c.stdout, usageTopTextFor(c.stdout))
		return 0
	case "keys":
		if len(rest) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk help: unexpected argument %q\n\n%s", rest[0], usageTextFor(c.stderr, helpUsage))
			return 2
		}
		fmt.Fprint(c.stdout, usageColorizeKeymap(ui.KeymapUsageTextAt(usageWidth()), ui.KeymapUsageDescCol(), c.stdout))
		return 0
	case "help":
		if len(rest) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk help: unexpected argument %q\n\n%s", rest[0], usageTextFor(c.stderr, helpUsage))
			return 2
		}
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, helpUsage))
		return 0
	case "version":
		if len(rest) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk help: unexpected argument %q\n\n%s", rest[0], usageTextFor(c.stderr, helpUsage))
			return 2
		}
		fmt.Fprintln(c.stdout, "diffwalk "+version)
		return 0
	}
	if g, ok := helpGroupUsage[topic]; ok {
		if len(rest) > 1 {
			fmt.Fprintf(c.stderr, "diffwalk help %s: unexpected argument %q\n\n%s", topic, rest[1], usageTextFor(c.stderr, helpUsage))
			return 2
		}
		if len(rest) == 1 {
			known := false
			for _, sub := range g.subs {
				if rest[0] == sub {
					known = true
					break
				}
			}
			if !known {
				what := "topic"
				if len(g.subs) > 0 {
					what = "subcommand"
				}
				try := ""
				if len(g.subs) > 0 {
					try = " (try: " + strings.Join(g.subs, ", ") + ")"
				}
				fmt.Fprintf(c.stderr, "diffwalk help %s: unknown %s %q%s%s\n\n%s", topic, what, rest[0], suggestNote(rest[0], g.subs), try, usageTextFor(c.stderr, helpUsage))
				return 2
			}
			if g.subHelp != nil {
				if doc, ok := g.subHelp(rest[0]); ok {
					fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, doc))
					return 0
				}
			}
		}
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, g.usage))
		return 0
	}
	fmt.Fprintf(c.stderr, "diffwalk help: unknown topic %q%s (try: %s)\n\n%s", topic, suggestNote(topic, helpTopicCandidates()), helpTopicNames(), usageTextFor(c.stderr, helpUsage))
	return 2
}

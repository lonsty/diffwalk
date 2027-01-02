package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lonsty/diffwalk/internal/ui"
)

const helpUsage = `usage:
  diffwalk help [COMMAND...]
  diffwalk help keys

Shows help for diffwalk. With no arguments it prints the top-level help
(USAGE, COMMANDS, OPTIONS, ENVIRONMENT, FILES, EXAMPLES). With a command
name (comment, mark, bookmark, ignore, stats, config, doctor, completion) it
prints that command's help, the same text as "diffwalk <command> --help";
its subcommand names are accepted too and resolve to the same group help.
"help keys" prints the full TUI key reference derived from the single keymap
table (the same source as the "?" overlay and the README key tables).
Read-only: never touches a repository, the database or the config file.
`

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
var helpGroupUsage = map[string]struct {
	usage string
	subs  []string
}{
	"comment":    {commentUsage, []string{"list", "export", "sessions", "send", "scopes", "summary", "review", "show", "reply", "edit", "add", "move", "resolve", "reopen", "delete", "help"}},
	"ignore":     {ignoreUsage, []string{"check", "rules", "path", "init", "help"}},
	"mark":       {markUsage, []string{"list", "add", "remove", "clear", "prune", "help"}},
	"bookmark":   {bookmarkUsage, []string{"list", "add", "remove", "clear", "checks", "prune", "help"}},
	"completion": {completionUsage, []string{"bash", "zsh", "fish", "help"}},
	"doctor":     {doctorUsage, nil},
	"stats":      {statsUsage, nil},
	"config":     {configUsage, []string{"path", "show", "init", "set", "unset", "help"}},
}

func helpTopicNames() string {
	return "comment, mark, bookmark, ignore, stats, config, doctor, completion, keys"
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
		if a == "-h" || a == "--help" {
			fmt.Fprint(c.stdout, usageText(helpUsage))
			return 0
		}
	}
	if len(args) == 0 {
		fmt.Fprint(c.stdout, usageTopText())
		return 0
	}
	topic := args[0]
	rest := args[1:]
	switch topic {
	case "keys":
		if len(rest) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk help: unexpected argument %q\n\n%s", rest[0], usageText(helpUsage))
			return 2
		}
		fmt.Fprint(c.stdout, ui.KeymapUsageTextAt(usageWidth()))
		return 0
	case "help":
		if len(rest) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk help: unexpected argument %q\n\n%s", rest[0], usageText(helpUsage))
			return 2
		}
		fmt.Fprint(c.stdout, usageText(helpUsage))
		return 0
	case "version":
		if len(rest) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk help: unexpected argument %q\n\n%s", rest[0], usageText(helpUsage))
			return 2
		}
		fmt.Fprintln(c.stdout, "diffwalk "+version)
		return 0
	}
	if g, ok := helpGroupUsage[topic]; ok {
		if len(rest) > 1 {
			fmt.Fprintf(c.stderr, "diffwalk help %s: unexpected argument %q\n\n%s", topic, rest[1], usageText(helpUsage))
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
				fmt.Fprintf(c.stderr, "diffwalk help %s: unknown %s %q (try: %s)\n\n%s", topic, what, rest[0], strings.Join(g.subs, ", "), usageText(helpUsage))
				return 2
			}
		}
		fmt.Fprint(c.stdout, usageText(g.usage))
		return 0
	}
	fmt.Fprintf(c.stderr, "diffwalk help: unknown topic %q (try: %s)\n\n%s", topic, helpTopicNames(), usageText(helpUsage))
	return 2
}

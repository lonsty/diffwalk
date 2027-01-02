package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

var completionSubSummaries = [][2]string{{"bash", "print the bash completion script"}, {"zsh", "print the zsh completion script"}, {"fish", "print the fish completion script"}}

var completionUsage = legacyGroupDoc("diffwalk completion — print a bash, zsh or fish completion script", legacyCompletionUsage, completionSubSummaries)

// CompletionSubDoc is the per-subcommand help document (same text as completion <sub> --help).
func completionSubDoc(sub string) usageDoc {
	return legacySubDoc("completion", "diffwalk completion "+sub+" — "+subUsageSummary(completionSubSummaries, sub), legacyCompletionUsage, sub, subNames(completionSubSummaries))
}

const legacyCompletionUsage = `usage:
  diffwalk completion <bash|zsh|fish>

Prints a shell completion script for diffwalk, built from the same
subcommand/flag table:
  eval "$(diffwalk completion bash)"                     # current bash session
  diffwalk completion zsh > "${fpath[1]}/_diffwalk"      # zsh (autoloaded via fpath)
  diffwalk completion fish > ~/.config/fish/completions/diffwalk.fish

The zsh script registers itself with compdef, so eval "$(diffwalk completion zsh)"
also works in the current shell.

The scripts complete the top-level options and subcommands (comment, ignore,
mark, bookmark, completion, doctor, stats, config, help, version), each
subcommand's sub-subcommands and
flags, and the fixed values of value-taking options (--compare, --status,
--sort, --source): after such an option only its values are offered, and
after a free-form value option (--path, --base, ...) no flag words are offered.
`

func runCompletionCLI(args []string) int {
	c := &completionCLI{stdout: os.Stdout, stderr: os.Stderr}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, completionUsage))
		return 2
	}
	return c.run(args)
}

type completionCLI struct {
	stdout io.Writer
	stderr io.Writer
}

func (c *completionCLI) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, completionUsage))
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help", "-?":
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, completionUsage))
		return 0
	}
	if len(rest) > 0 {
		if (rest[0] == "-h" || rest[0] == "--help" || rest[0] == "-?") && (sub == "bash" || sub == "zsh" || sub == "fish") {
			fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, completionSubDoc(sub)))
			return 0
		}
		fmt.Fprintf(c.stderr, "diffwalk completion: unexpected argument %q\n\n%s", rest[0], usageTextFor(c.stderr, completionUsage))
		return 2
	}
	var script string
	switch sub {
	case "bash":
		script = buildBashCompletion()
	case "zsh":
		script = buildZshCompletion()
	case "fish":
		script = buildFishCompletion()
	default:
		fmt.Fprintf(c.stderr, "diffwalk completion: unknown shell %q%s (use bash, zsh or fish)\n\n%s", sub, suggestNote(sub, append(subNames(completionSubSummaries), "help")), usageTextFor(c.stderr, completionUsage))
		return 2
	}
	if _, err := io.WriteString(c.stdout, script); err != nil {
		fmt.Fprintf(c.stderr, "diffwalk completion: %v\n", err)
		return 1
	}
	return 0
}

// completionOpt declares one command-line option or bare word for completion.
// values lists the fixed allowed values of an enum option (which consumes the
// next word); takesValue marks a free-form option that consumes the next word
// (for example --path or --base). Bare words such as "help" are plain entries
// with takesValue false and no values.
type completionOpt struct {
	name       string
	values     []string
	takesValue bool
}

func completionBool(name string) completionOpt { return completionOpt{name: name} }
func completionValue(name string) completionOpt {
	return completionOpt{name: name, takesValue: true}
}
func completionEnum(name string, values ...string) completionOpt {
	return completionOpt{name: name, values: values, takesValue: true}
}

// completionGroup is one subcommand family: its sub-subcommands and the
// options each sub-subcommand accepts.
type completionGroup struct {
	name string
	subs []string
	// subOpts maps a sub-subcommand to its declared options; the three shell
	// generators derive both flag lists and value completion from it.
	subOpts map[string][]completionOpt
}

var completionTopOpts = []completionOpt{
	completionEnum("--compare", "two-dot", "three-dot"),
	completionBool("--debug-diff"),
	completionBool("--json"),
	completionBool("-h"),
	completionBool("--help"),
	completionBool("-?"),
	completionBool("-v"),
	completionBool("--version"),
}

var completionShellWords = []string{"bash", "zsh", "fish", "help"}

// helpCompletionWords are the topics "diffwalk help" accepts.
var helpCompletionWords = []string{"comment", "ignore", "mark", "bookmark", "completion", "doctor", "stats", "config", "keys", "version", "help", "?"}

var statsCompletionOpts = []completionOpt{
	completionBool("--json"),
	completionBool("--jsonl"),
	completionBool("--by-dir"),
	completionBool("--by-status"),
	completionBool("--by-file"),
	completionBool("--reverse"),
	completionBool("--ignore-whitespace"),
	completionBool("--no-ignore-whitespace"),
	completionValue("--base"),
	completionValue("--head"),
	completionValue("--path"),
	completionValue("--depth"),
	completionValue("--limit"),
	completionValue("--offset"),
	completionEnum("--sort", "path", "files", "added", "deleted", "low", "avg", "attention", "status", "bookmarks"),
	completionEnum("--compare", "two-dot", "three-dot"),
	completionBool("help"),
	completionBool("-h"),
	completionBool("--help"),
}

var doctorCompletionOpts = []completionOpt{
	completionBool("--json"),
	completionBool("--jsonl"),
	completionBool("help"),
	completionBool("-h"),
	completionBool("--help"),
}

var completionGroups = []completionGroup{
	{
		name: "comment",
		subs: []string{"list", "export", "sessions", "send", "scopes", "summary", "review", "show", "reply", "edit", "add", "move", "resolve", "reopen", "delete", "help"},
		subOpts: map[string][]completionOpt{
			"list": {
				completionBool("--json"), completionBool("--jsonl"), completionBool("--count"),
				completionEnum("--sort", "path", "line", "created", "updated", "status", "replies", "author", "unresolved", "open", "outdated"),
				completionBool("--reverse"), completionValue("--limit"), completionValue("--offset"),
				completionEnum("--status", "open", "resolved", "outdated", "unresolved"),
				completionValue("--path"), completionValue("--author"), completionValue("--text"),
				completionValue("--since"), completionValue("--until"), completionValue("--scope"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"export": {
				completionBool("--json"), completionBool("--jsonl"), completionBool("--diff"),
				completionBool("--include-resolved"), completionBool("--exclude-outdated"), completionBool("--include-patch"),
				completionValue("--out"),
				completionEnum("--status", "open", "resolved", "outdated", "unresolved"),
				completionValue("--path"), completionValue("--author"), completionValue("--text"),
				completionValue("--since"), completionValue("--until"), completionValue("--scope"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"sessions": {
				completionBool("--json"), completionBool("--jsonl"), completionValue("--match"),
			},
			"send": {
				completionValue("--to"), completionBool("--dry-run"), completionBool("--json"),
				completionEnum("--status", "open"),
				completionValue("--path"), completionValue("--author"), completionValue("--text"),
				completionValue("--scope"), completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"scopes": {
				completionBool("--json"), completionBool("--jsonl"), completionBool("--empty"),
				completionValue("--match"),
				completionEnum("--sort", "updated", "comments", "bookmarks", "key"),
				completionBool("--reverse"), completionValue("--limit"), completionValue("--offset"),
				completionBool("--prune"), completionBool("--dry-run"), completionValue("--as"),
			},
			"summary": {
				completionBool("--json"), completionBool("--jsonl"), completionBool("--by-dir"),
				completionBool("--by-author"), completionBool("--stale"), completionValue("--depth"),
				completionEnum("--sort", "path", "total", "open", "resolved", "outdated", "unresolved", "author", "updated"),
				completionBool("--reverse"), completionValue("--limit"), completionValue("--offset"),
				completionEnum("--status", "open", "resolved", "outdated", "unresolved"),
				completionValue("--path"), completionValue("--author"), completionValue("--text"),
				completionValue("--since"), completionValue("--until"), completionValue("--scope"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"review": {
				completionBool("--json"), completionBool("--jsonl"), completionBool("--markdown"),
				completionValue("--out"), completionBool("--check"),
				completionEnum("--sort", "path", "size", "added", "deleted", "status", "low", "reviewed", "unreviewed", "comments", "open", "outdated", "unresolved", "bookmarks"),
				completionBool("--reverse"), completionValue("--limit"), completionValue("--offset"),
				completionBool("--ignore-whitespace"), completionBool("--no-ignore-whitespace"),
				completionEnum("--status", "open", "resolved", "outdated", "unresolved"),
				completionValue("--path"), completionValue("--author"), completionValue("--text"),
				completionValue("--since"), completionValue("--until"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"show": {
				completionBool("--json"), completionBool("--jsonl"),
				completionValue("--scope"), completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"reply": {
				completionValue("--as"), completionValue("--message"),
				completionBool("--stdin"), completionBool("--resolve"), completionBool("--reopen"),
				completionBool("--dry-run"), completionBool("--json"),
			},
			"edit": {
				completionValue("--seq"), completionValue("--as"), completionValue("--message"),
				completionBool("--stdin"), completionBool("--dry-run"), completionBool("--json"),
			},
			"add": {
				completionValue("--path"), completionValue("--new"), completionValue("--old"),
				completionBool("--stdin"), completionValue("--as"), completionValue("--message"),
				completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"move": {
				completionValue("--path"), completionValue("--new"), completionValue("--old"),
				completionBool("--stdin"), completionValue("--as"),
				completionBool("--json"), completionBool("--dry-run"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"resolve": {
				completionBool("--all"), completionBool("--stdin"),
				completionValue("--path"), completionValue("--author"), completionValue("--text"),
				completionValue("--since"), completionValue("--until"),
				completionBool("--dry-run"), completionBool("--json"),
				completionValue("--scope"), completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
				completionValue("--as"),
			},
			"reopen": {
				completionBool("--all"), completionBool("--stdin"),
				completionValue("--path"), completionValue("--author"), completionValue("--text"),
				completionValue("--since"), completionValue("--until"),
				completionBool("--dry-run"), completionBool("--json"),
				completionValue("--scope"), completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
				completionValue("--as"),
			},
			"delete": {
				completionBool("--all"), completionValue("--seq"), completionBool("--stdin"),
				completionEnum("--status", "open", "resolved", "outdated", "unresolved"),
				completionValue("--path"), completionValue("--author"), completionValue("--text"),
				completionValue("--since"), completionValue("--until"),
				completionBool("--dry-run"), completionBool("--json"),
				completionValue("--scope"), completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
				completionValue("--as"),
			},
		},
	},
	{
		name: "ignore",
		subs: []string{"check", "rules", "path", "init", "help"},
		subOpts: map[string][]completionOpt{
			"check": {
				completionBool("--stdin"), completionBool("--null"),
				completionBool("--json"), completionBool("--jsonl"), completionBool("--quiet"),
			},
			"rules": {
				completionBool("--json"), completionBool("--jsonl"), completionBool("--count"),
				completionEnum("--source", "default", "global", "repo"),
			},
			"path": {
				completionBool("--json"), completionBool("--jsonl"),
			},
			"init": {
				completionBool("--repo"),
			},
		},
	},
	{
		name: "mark",
		subs: []string{"list", "add", "remove", "clear", "prune", "help"},
		subOpts: map[string][]completionOpt{
			"list": {
				completionBool("--json"), completionBool("--jsonl"), completionBool("--count"),
				completionBool("--reviewed"), completionBool("--unreviewed"), completionBool("--low-attention"),
				completionBool("--stale"), completionValue("--scope"), completionValue("--path"),
				completionEnum("--sort", "path", "size", "added", "deleted", "status", "low", "reviewed", "unreviewed"),
				completionBool("--reverse"), completionValue("--limit"), completionValue("--offset"),
				completionBool("--ignore-whitespace"), completionBool("--no-ignore-whitespace"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"add": {
				completionBool("--all"), completionValue("--path"), completionBool("--stdin"),
				completionBool("--null"), completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"remove": {
				completionBool("--all"), completionValue("--path"), completionBool("--stdin"),
				completionBool("--null"), completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"clear": {
				completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"prune": {
				completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
		},
	},
	{
		name: "bookmark",
		subs: []string{"list", "add", "remove", "clear", "checks", "prune", "help"},
		subOpts: map[string][]completionOpt{
			"list": {
				completionBool("--json"), completionBool("--jsonl"), completionValue("--scope"),
				completionValue("--path"), completionEnum("--side", "new", "old"),
				completionEnum("--sort", "path", "line"), completionBool("--reverse"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"add": {
				completionValue("--path"), completionValue("--new"), completionValue("--old"),
				completionBool("--stdin"), completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"remove": {
				completionValue("--path"), completionValue("--new"), completionValue("--old"),
				completionBool("--stdin"), completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"clear": {
				completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"checks": {
				completionBool("--json"), completionBool("--jsonl"), completionValue("--scope"),
				completionValue("--path"), completionEnum("--sort", "path", "line"),
				completionBool("--reverse"), completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
			"prune": {
				completionBool("--dry-run"), completionBool("--json"),
				completionValue("--base"), completionValue("--head"),
				completionEnum("--compare", "two-dot", "three-dot"),
			},
		},
	},
	{
		name: "config",
		subs: []string{"path", "show", "init", "set", "unset", "help"},
		subOpts: map[string][]completionOpt{
			"path": {
				completionBool("--json"), completionBool("--jsonl"),
			},
			"show": {
				completionBool("--json"), completionBool("--jsonl"),
			},
			"init": {},
			"set": {
				completionBool("--dry-run"), completionBool("--json"), completionBool("--jsonl"),
			},
			"unset": {
				completionBool("--dry-run"), completionBool("--json"), completionBool("--jsonl"),
			},
		},
	},
}

// optNames returns the option/word names of opts in declaration order.
func optNames(opts []completionOpt) []string {
	out := make([]string, 0, len(opts))
	for _, o := range opts {
		out = append(out, o.name)
	}
	return out
}

// valueOptNames returns the names of every option in opts that consumes the
// next word (enum or free-form).
func valueOptNames(opts []completionOpt) []string {
	var out []string
	for _, o := range opts {
		if o.takesValue {
			out = append(out, o.name)
		}
	}
	return out
}

// enumOpts returns the options of opts with fixed values, in declaration order.
func enumOpts(opts []completionOpt) []completionOpt {
	var out []completionOpt
	for _, o := range opts {
		if len(o.values) > 0 {
			out = append(out, o)
		}
	}
	return out
}

// freeValueNames returns the value-taking options of opts with no fixed
// allowed values (--path, --base, ...).
func freeValueNames(opts []completionOpt) []string {
	var out []string
	for _, o := range opts {
		if o.takesValue && len(o.values) == 0 {
			out = append(out, o.name)
		}
	}
	return out
}

// topCompareValues returns the fixed values of the top-level --compare option.
func topCompareValues() []string {
	for _, o := range completionTopOpts {
		if o.name == "--compare" {
			return o.values
		}
	}
	return nil
}

func completionTopWords() []string {
	words := []string{"comment", "ignore", "mark", "bookmark", "completion", "doctor", "stats", "config", "help", "version"}
	return append(words, optNames(completionTopOpts)...)
}

// completionSubWords lists the sub-subcommand names of a group (top-level
// flags are NOT valid here: the group dispatcher treats unknown first words as
// subcommands, so only the sub names are offered).
func completionSubWords(g completionGroup) []string {
	return append([]string{}, g.subs...)
}

func quoteWords(words []string) string {
	quoted := make([]string, 0, len(words))
	for _, w := range words {
		quoted = append(quoted, "'"+strings.ReplaceAll(w, "'", `'\''`)+"'")
	}
	return strings.Join(quoted, " ")
}

// writeBashOptCase emits a bash case block that handles the previous word
// when it is a value-taking option: enum options offer only their own values,
// free-form value options offer nothing. The caller then prints its default
// flag list for every other previous word.
func writeBashOptCase(b *strings.Builder, opts []completionOpt, indent string) {
	enums := enumOpts(opts)
	free := freeValueNames(opts)
	if len(enums) == 0 && len(free) == 0 {
		return
	}
	fmt.Fprintf(b, "%scase \"${prev}\" in\n", indent)
	for _, o := range enums {
		fmt.Fprintf(b, "%s  %s) COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0 ;;\n", indent, o.name, strings.Join(o.values, " "))
	}
	if len(free) > 0 {
		fmt.Fprintf(b, "%s  %s) return 0 ;;\n", indent, strings.Join(free, "|"))
	}
	fmt.Fprintf(b, "%sesac\n", indent)
}

// writeBashOptCaseInline emits a one-line bash case block for a subcommand
// entry: value-taking options only offer their own values (or nothing for
// free-form options), followed by the default flag list on the same line so
// every subcommand entry stays a single line in the generated script.
func writeBashOptCaseInline(b *strings.Builder, opts []completionOpt) {
	enums := enumOpts(opts)
	free := freeValueNames(opts)
	if len(enums) == 0 && len(free) == 0 {
		return
	}
	b.WriteString("case \"${prev}\" in ")
	for _, o := range enums {
		fmt.Fprintf(b, "%s) COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0 ;; ", o.name, strings.Join(o.values, " "))
	}
	if len(free) > 0 {
		fmt.Fprintf(b, "%s) return 0 ;; ", strings.Join(free, "|"))
	}
	b.WriteString("esac; ")
}

// writeZshOptCaseInline emits a one-line zsh case block for a subcommand
// entry: value-taking options handled before the default flag list.
func writeZshOptCaseInline(b *strings.Builder, opts []completionOpt) {
	enums := enumOpts(opts)
	free := freeValueNames(opts)
	if len(enums) == 0 && len(free) == 0 {
		return
	}
	b.WriteString("case \"${words[CURRENT-1]}\" in ")
	for _, o := range enums {
		fmt.Fprintf(b, "%s) compadd -- %s ; return ;; ", o.name, strings.Join(o.values, " "))
	}
	if len(free) > 0 {
		fmt.Fprintf(b, "%s) return ;; ", strings.Join(free, "|"))
	}
	b.WriteString("esac; ")
}

// buildBashCompletion renders a static bash completion script from the
// declaration table.
func buildBashCompletion() string {
	var b strings.Builder
	b.WriteString("# bash completion for diffwalk\n")
	b.WriteString("_diffwalk_complete() {\n")
	b.WriteString("  local cur prev cmd sub\n")
	b.WriteString("  COMPREPLY=()\n")
	b.WriteString("  cur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
	b.WriteString("  prev=\"${COMP_WORDS[COMP_CWORD-1]}\"\n")
	fmt.Fprintf(&b, "  if [[ ${COMP_CWORD} -eq 1 ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0; fi\n", strings.Join(completionTopWords(), " "))
	fmt.Fprintf(&b, "  if [[ ${COMP_CWORD} -eq 2 && \"${COMP_WORDS[1]}\" == \"--compare\" ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0; fi\n", strings.Join(topCompareValues(), " "))
	b.WriteString("  cmd=\"${COMP_WORDS[1]}\"\n")
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"completion\" ]]; then if [[ ${COMP_CWORD} -eq 2 ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); fi; return 0; fi\n", strings.Join(completionShellWords, " "))
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"help\" ]]; then if [[ ${COMP_CWORD} -ge 3 ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); fi; return 0; fi\n", strings.Join(helpCompletionWords, " "))
	// doctor, stats: flags all come after the command word.
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"doctor\" ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0; fi\n", strings.Join(optNames(doctorCompletionOpts), " "))
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"stats\" ]]; then\n")
	writeBashOptCase(&b, statsCompletionOpts, "    ")
	fmt.Fprintf(&b, "    COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0\n", strings.Join(optNames(statsCompletionOpts), " "))
	fmt.Fprintf(&b, "  fi\n")
	fmt.Fprintf(&b, "  if [[ \"--compare\" == \"${cmd}\" || \"--debug-diff\" == \"${cmd}\" ]]; then return 0; fi\n")
	fmt.Fprintf(&b, "  if [[ ${COMP_CWORD} -eq 2 ]]; then case \"${cmd}\" in\n")
	for _, g := range completionGroups {
		fmt.Fprintf(&b, "    %s) COMPREPLY=( $(compgen -W %q -- \"${cur}\") ) ;;\n", g.name, strings.Join(completionSubWords(g), " "))
	}
	b.WriteString("  esac; return 0; fi\n")
	b.WriteString("  sub=\"${COMP_WORDS[2]}\"\n")
	b.WriteString("  case \"${cmd}:${sub}\" in\n")
	for _, g := range completionGroups {
		for _, sub := range g.subs {
			if sub == "help" {
				continue
			}
			opts := g.subOpts[sub]
			key := g.name + ":" + sub
			if len(valueOptNames(opts)) == 0 {
				fmt.Fprintf(&b, "    %q) COMPREPLY=( $(compgen -W %q -- \"${cur}\") ) ;;\n", key, strings.Join(optNames(opts), " "))
				continue
			}
			fmt.Fprintf(&b, "    %q) ", key)
			writeBashOptCaseInline(&b, opts)
			fmt.Fprintf(&b, "COMPREPLY=( $(compgen -W %q -- \"${cur}\") ) ;;\n", strings.Join(optNames(opts), " "))
		}
	}
	b.WriteString("  esac\n")
	b.WriteString("  return 0\n")
	b.WriteString("}\n\n")
	b.WriteString("complete -F _diffwalk_complete diffwalk\n")
	return b.String()
}

// writeZshOptCase emits a zsh case block handling the previous word when it
// is a value-taking option: enum options add only their own values, free-form
// value options return so no flag words are offered.
func writeZshOptCase(b *strings.Builder, opts []completionOpt, indent string) {
	enums := enumOpts(opts)
	free := freeValueNames(opts)
	if len(enums) == 0 && len(free) == 0 {
		return
	}
	fmt.Fprintf(b, "%scase \"${words[CURRENT-1]}\" in\n", indent)
	for _, o := range enums {
		fmt.Fprintf(b, "%s  %s) compadd -- %s ; return ;;\n", indent, o.name, strings.Join(o.values, " "))
	}
	if len(free) > 0 {
		fmt.Fprintf(b, "%s  %s) return ;;\n", indent, strings.Join(free, "|"))
	}
	fmt.Fprintf(b, "%sesac\n", indent)
}

// buildZshCompletion renders a static zsh completion script from the
// declaration table.
func buildZshCompletion() string {
	var b strings.Builder
	b.WriteString("#compdef diffwalk\n\n")
	b.WriteString("_diffwalk() {\n")
	fmt.Fprintf(&b, "  local -a opts\n  opts=( %s )\n", quoteWords(completionTopWords()))
	b.WriteString("  if (( CURRENT == 2 )); then _describe 'command' opts; return; fi\n")
	fmt.Fprintf(&b, "  if [[ \"${words[2]}\" == \"--compare\" ]] && (( CURRENT == 3 )); then compadd -- %s; return; fi\n", strings.Join(topCompareValues(), " "))
	b.WriteString("  local cmd=\"${words[2]}\" sub=\"${words[3]}\"\n")
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"completion\" ]]; then if (( CURRENT == 3 )); then compadd -- %s; fi; return; fi\n", strings.Join(completionShellWords, " "))
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"help\" ]]; then if (( CURRENT >= 4 )); then compadd -- %s; fi; return; fi\n", strings.Join(helpCompletionWords, " "))
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"doctor\" ]]; then compadd -- %s; return; fi\n", strings.Join(optNames(doctorCompletionOpts), " "))
	b.WriteString("  if [[ \"${cmd}\" == \"stats\" ]]; then\n")
	writeZshOptCase(&b, statsCompletionOpts, "    ")
	fmt.Fprintf(&b, "    compadd -- %s\n", quoteWords(optNames(statsCompletionOpts)))
	b.WriteString("    return; fi\n")
	b.WriteString("  if [[ \"${cmd}\" == --* ]]; then return; fi\n")
	b.WriteString("  if (( CURRENT == 3 )); then\n    case \"${cmd}\" in\n")
	for _, g := range completionGroups {
		fmt.Fprintf(&b, "      %s) compadd -- %s ;;\n", g.name, quoteWords(completionSubWords(g)))
	}
	b.WriteString("    esac\n    return\n  fi\n")
	b.WriteString("  case \"${cmd}:${sub}\" in\n")
	for _, g := range completionGroups {
		for _, sub := range g.subs {
			if sub == "help" {
				continue
			}
			opts := g.subOpts[sub]
			key := g.name + ":" + sub
			if len(valueOptNames(opts)) == 0 {
				fmt.Fprintf(&b, "    %q) compadd -- %s ;;\n", key, quoteWords(optNames(opts)))
				continue
			}
			fmt.Fprintf(&b, "    %q) ", key)
			writeZshOptCaseInline(&b, opts)
			fmt.Fprintf(&b, "compadd -- %s ;;\n", quoteWords(optNames(opts)))
		}
	}
	b.WriteString("  esac\n")
	b.WriteString("}\n\n")
	b.WriteString("if [ \"$funcstack[1]\" = \"_diffwalk\" ]; then\n  _diffwalk \"$@\"\nelse\n  compdef _diffwalk diffwalk\nfi\n")
	return b.String()
}

// writeFishOptRules emits fish completion rules for one condition: a flag
// list line that suppresses flag words while the previous argument is a
// value-taking option, and one value rule per enum option.
func writeFishOptRules(b *strings.Builder, cond string, opts []completionOpt) {
	values := valueOptNames(opts)
	flagCond := cond
	if len(values) > 0 {
		flagCond += "; and not __fish_prev_arg_in " + strings.Join(values, " ")
	}
	fmt.Fprintf(b, "complete -c diffwalk -n '%s' -a '%s'\n", flagCond, strings.Join(optNames(opts), " "))
	for _, o := range enumOpts(opts) {
		valueCond := cond + "; and __fish_prev_arg_in " + o.name
		fmt.Fprintf(b, "complete -c diffwalk -n '%s' -l '%s' -x -a '%s'\n", valueCond, strings.TrimLeft(o.name, "-"), strings.Join(o.values, " "))
	}
}

// buildFishCompletion renders a static fish completion script from the
// declaration table. Conditions use fish's built-in __fish_use_subcommand and
// __fish_seen_subcommand_from helpers; file completion is left enabled so
// path-taking commands (mark add/remove, comment add --path) keep it.
func buildFishCompletion() string {
	var b strings.Builder
	b.WriteString("# fish completion for diffwalk\n")
	// config joins the flat top-level commands (its subcommands are listed by
	// the group loop below).
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_use_subcommand' -a '%s'\n", strings.Join(append([]string{"completion", "doctor", "stats", "help", "version"}, completionSubWordsOfAll()...), " "))
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from completion' -a '%s'\n", strings.Join(completionShellWords, " "))
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from help; and not __fish_seen_subcommand_from %s' -a '%s'\n", strings.Join(helpCompletionWords, " "), strings.Join(helpCompletionWords, " "))
	writeFishOptRules(&b, "__fish_seen_subcommand_from doctor", doctorCompletionOpts)
	writeFishOptRules(&b, "__fish_seen_subcommand_from stats", statsCompletionOpts)
	// Top-level options: flags only while the previous argument is not the
	// value-taking --compare, whose values get their own rule.
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_use_subcommand; and not __fish_prev_arg_in %s' -a '%s'\n", strings.Join(valueOptNames(completionTopOpts), " "), strings.Join(optNames(completionTopOpts), " "))
	for _, o := range enumOpts(completionTopOpts) {
		fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_use_subcommand; and __fish_prev_arg_in %s' -l '%s' -x -a '%s'\n", o.name, strings.TrimLeft(o.name, "-"), strings.Join(o.values, " "))
	}
	for _, g := range completionGroups {
		// Offer the group's subcommands only until one has been typed: a
		// plain __fish_seen_subcommand_from matches the group name anywhere
		// on the line, including after a subcommand and its options.
		subList := make([]string, 0, len(g.subs))
		for _, sub := range g.subs {
			if sub != "help" {
				subList = append(subList, sub)
			}
		}
		fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from %s; and not __fish_seen_subcommand_from %s' -a '%s'\n", g.name, strings.Join(subList, " "), strings.Join(g.subs, " "))
		for _, sub := range g.subs {
			if sub == "help" {
				continue
			}
			cond := fmt.Sprintf("__fish_seen_subcommand_from %s; and __fish_seen_subcommand_from %s", g.name, sub)
			writeFishOptRules(&b, cond, g.subOpts[sub])
		}
	}
	return b.String()
}

// completionSubWordsOfAll is every subcommand family name in table order.
func completionSubWordsOfAll() []string {
	names := make([]string, 0, len(completionGroups))
	for _, g := range completionGroups {
		names = append(names, g.name)
	}
	return names
}

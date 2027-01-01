package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const completionUsage = `usage:
  diffwalk completion <bash|zsh|fish>

Prints a shell completion script for diffwalk, built from the same
subcommand/flag table:
  eval "$(diffwalk completion bash)"                     # current bash session
  diffwalk completion zsh > "${fpath[1]}/_diffwalk"      # zsh (autoloaded via fpath)
  diffwalk completion fish > ~/.config/fish/completions/diffwalk.fish

The zsh script registers itself with compdef, so eval "$(diffwalk completion zsh)"
also works in the current shell.

The scripts complete the top-level options and subcommands (comment, ignore,
mark, completion, doctor, stats, config), each subcommand's sub-subcommands and flags, and the
fixed values of --compare (two-dot|three-dot) and --status
(open|resolved|outdated|unresolved).
`

func runCompletionCLI(args []string) int {
	c := &completionCLI{stdout: os.Stdout, stderr: os.Stderr}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageText(completionUsage))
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
		fmt.Fprint(c.stderr, usageText(completionUsage))
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help":
		fmt.Fprint(c.stdout, usageText(completionUsage))
		return 0
	}
	if len(rest) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk completion: unexpected argument %q\n\n%s", rest[0], usageText(completionUsage))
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
		fmt.Fprintf(c.stderr, "diffwalk completion: unknown shell %q (use bash, zsh or fish)\n\n%s", sub, usageText(completionUsage))
		return 2
	}
	if _, err := io.WriteString(c.stdout, script); err != nil {
		fmt.Fprintf(c.stderr, "diffwalk completion: %v\n", err)
		return 1
	}
	return 0
}

// completionGroup is one subcommand family: its sub-subcommands and the
// options each sub-subcommand accepts.
type completionGroup struct {
	name string
	subs []string
	// subFlags maps a sub-subcommand to its options. Value-hinted options are
	// written "flag(a|b)": the completion offers the values.
	subFlags map[string][]string
}

var completionTopFlags = []string{"--compare(two-dot|three-dot)", "--debug-diff", "--json", "-h", "--help", "-v", "--version"}

var completionGroups = []completionGroup{
	{
		name: "comment",
		subs: []string{"list", "export", "sessions", "send", "scopes", "summary", "review", "show", "reply", "edit", "add", "move", "resolve", "reopen", "delete", "help"},
		subFlags: map[string][]string{
			"list":     {"--json", "--jsonl", "--count", "--sort(path|line|created|updated|status|replies|author|unresolved|open|outdated)", "--reverse", "--limit", "--offset", "--status(open|resolved|outdated|unresolved)", "--path", "--author", "--text", "--since", "--until", "--scope", "--base", "--head", "--compare(two-dot|three-dot)"},
			"export":   {"--json", "--jsonl", "--diff", "--include-resolved", "--exclude-outdated", "--include-patch", "--out", "--status(open|resolved|outdated|unresolved)", "--path", "--author", "--text", "--since", "--until", "--scope", "--base", "--head", "--compare(two-dot|three-dot)"},
			"sessions": {"--json", "--jsonl", "--match"},
			"send":     {"--to", "--dry-run", "--json", "--status(open)", "--path", "--author", "--text", "--scope", "--base", "--head", "--compare(two-dot|three-dot)"},
			"scopes":   {"--json", "--jsonl", "--empty", "--match", "--sort(updated|comments|key)", "--reverse", "--limit", "--offset", "--prune", "--dry-run", "--as"},
			"summary":  {"--json", "--jsonl", "--by-dir", "--by-author", "--stale", "--depth", "--sort(path|total|open|resolved|outdated|unresolved|author|updated)", "--reverse", "--limit", "--offset", "--status(open|resolved|outdated|unresolved)", "--path", "--author", "--text", "--since", "--until", "--scope", "--base", "--head", "--compare(two-dot|three-dot)"},
			"review":   {"--json", "--jsonl", "--markdown", "--out", "--check", "--sort(path|size|added|deleted|status|low|reviewed|unreviewed|comments|open|outdated|unresolved)", "--reverse", "--limit", "--offset", "--ignore-whitespace", "--no-ignore-whitespace", "--status(open|resolved|outdated|unresolved)", "--path", "--author", "--text", "--since", "--until", "--base", "--head", "--compare(two-dot|three-dot)"},
			"show":     {"--json", "--jsonl", "--scope", "--base", "--head", "--compare(two-dot|three-dot)"},
			"reply":    {"--as", "--message", "--stdin", "--resolve", "--reopen", "--dry-run", "--json"},
			"edit":     {"--seq", "--as", "--message", "--stdin", "--dry-run", "--json"},
			"add":      {"--path", "--new", "--old", "--stdin", "--as", "--message", "--dry-run", "--json", "--base", "--head", "--compare(two-dot|three-dot)"},
			"move":     {"--path", "--new", "--old", "--stdin", "--as", "--json", "--dry-run", "--base", "--head", "--compare(two-dot|three-dot)"},
			"resolve":  {"--all", "--stdin", "--path", "--author", "--text", "--since", "--until", "--dry-run", "--json", "--scope", "--base", "--head", "--compare(two-dot|three-dot)", "--as"},
			"reopen":   {"--all", "--stdin", "--path", "--author", "--text", "--since", "--until", "--dry-run", "--json", "--scope", "--base", "--head", "--compare(two-dot|three-dot)", "--as"},
			"delete":   {"--all", "--seq", "--stdin", "--status(open|resolved|outdated|unresolved)", "--path", "--author", "--text", "--since", "--until", "--dry-run", "--json", "--scope", "--base", "--head", "--compare(two-dot|three-dot)", "--as"},
		},
	},
	{
		name: "ignore",
		subs: []string{"check", "rules", "path", "init", "help"},
		subFlags: map[string][]string{
			"check": {"--stdin", "--null", "--json", "--jsonl", "--quiet"},
			"rules": {"--json", "--jsonl", "--count", "--source(default|global|repo)"},
			"path":  {"--json", "--jsonl"},
			"init":  {"--repo"},
		},
	},
	{
		name: "mark",
		subs: []string{"list", "add", "remove", "clear", "prune", "help"},
		subFlags: map[string][]string{
			"list":   {"--json", "--jsonl", "--count", "--reviewed", "--unreviewed", "--low-attention", "--stale", "--scope", "--path", "--sort(path|size|added|deleted|status|low|reviewed|unreviewed)", "--reverse", "--limit", "--offset", "--ignore-whitespace", "--no-ignore-whitespace", "--base", "--head", "--compare(two-dot|three-dot)"},
			"add":    {"--all", "--path", "--stdin", "--null", "--dry-run", "--json", "--base", "--head", "--compare(two-dot|three-dot)"},
			"remove": {"--all", "--path", "--stdin", "--null", "--dry-run", "--json", "--base", "--head", "--compare(two-dot|three-dot)"},
			"clear":  {"--dry-run", "--json", "--base", "--head", "--compare(two-dot|three-dot)"},
			"prune":  {"--dry-run", "--json", "--base", "--head", "--compare(two-dot|three-dot)"},
		},
	},
	{
		name: "config",
		subs: []string{"path", "show", "init", "set", "unset", "help"},
		subFlags: map[string][]string{
			"path":  {"--json", "--jsonl"},
			"show":  {"--json", "--jsonl"},
			"init":  {},
			"set":   {"--dry-run", "--json", "--jsonl"},
			"unset": {"--dry-run", "--json", "--jsonl"},
		},
	},
}

// flagWords strips a value hint from a "flag(a|b)" entry.
func flagWords(entries []string) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if i := strings.IndexByte(e, '('); i >= 0 {
			e = e[:i]
		}
		out = append(out, e)
	}
	return out
}

// flagValueHints returns "flag=value" pairs for the flagged words, for the
// shells that can offer option values directly.
func flagValueHints(entries []string) []string {
	var out []string
	for _, e := range entries {
		i := strings.IndexByte(e, '(')
		if i < 0 || !strings.HasSuffix(e, ")") {
			continue
		}
		flag := e[:i]
		for _, v := range strings.Split(e[i+1:len(e)-1], "|") {
			out = append(out, flag+"="+v)
		}
	}
	return out
}

func completionTopWords() []string {
	words := []string{"comment", "ignore", "mark", "completion", "doctor", "stats", "config"}
	return append(words, flagWords(completionTopFlags)...)
}

// completionSubWords lists the sub-subcommand names of a group (top-level
// flags are NOT valid here: the group dispatcher treats unknown first words as
// subcommands, so only the sub names are offered).
func completionSubWords(g completionGroup) []string {
	return append([]string{}, g.subs...)
}

// completionFlagWordsFor lists the options a sub-subcommand accepts plus the
// fixed values of its value-hinted options (bash's flat compgen list).
func completionFlagWordsFor(g completionGroup, sub string) []string {
	words := append([]string{}, flagWords(g.subFlags[sub])...)
	for _, h := range flagValueHints(g.subFlags[sub]) {
		if i := strings.IndexByte(h, '='); i >= 0 {
			words = append(words, h[i+1:])
		}
	}
	return words
}

// topValueHints returns the fixed values of the top-level options.
func topValueHints() []string {
	var out []string
	for _, h := range flagValueHints(completionTopFlags) {
		if i := strings.IndexByte(h, '='); i >= 0 {
			out = append(out, h[i+1:])
		}
	}
	return out
}

func quoteWords(words []string) string {
	quoted := make([]string, 0, len(words))
	for _, w := range words {
		quoted = append(quoted, "'"+strings.ReplaceAll(w, "'", `'\''`)+"'")
	}
	return strings.Join(quoted, " ")
}

// buildBashCompletion renders a static bash completion script from the
// metadata table.
func buildBashCompletion() string {
	var b strings.Builder
	b.WriteString("# bash completion for diffwalk\n")
	b.WriteString("_diffwalk_complete() {\n")
	b.WriteString("  local cur prev cmd sub\n")
	b.WriteString("  COMPREPLY=()\n")
	b.WriteString("  cur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
	b.WriteString("  prev=\"${COMP_WORDS[COMP_CWORD-1]}\"\n")
	fmt.Fprintf(&b, "  if [[ ${COMP_CWORD} -eq 1 ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0; fi\n", strings.Join(completionTopWords(), " "))
	fmt.Fprintf(&b, "  if [[ ${COMP_CWORD} -eq 2 && \"${COMP_WORDS[1]}\" == \"--compare\" ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0; fi\n", strings.Join(topValueHints(), " "))
	b.WriteString("  cmd=\"${COMP_WORDS[1]}\"\n")
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"completion\" ]]; then if [[ ${COMP_CWORD} -eq 2 ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); fi; return 0; fi\n", "bash zsh fish help")
	// doctor and stats are flat top-level commands: their flags all come
	// after the command word, at any position and in any combination.
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"doctor\" ]]; then COMPREPLY=( $(compgen -W %q -- \"${cur}\") ); return 0; fi\n", "--json --jsonl help -h --help")
	// stats: when the previous word is a value option, offer only that
	// option's values (--compare) or nothing (--base/--head take a ref).
	fmt.Fprintf(&b, "  if [[ \"${cmd}\" == \"stats\" ]]; then\n")
	fmt.Fprintf(&b, "    case \"${prev}\" in\n")
	fmt.Fprintf(&b, "      --compare) COMPREPLY=( $(compgen -W %q -- \"${cur}\") ) ;;\n", "two-dot three-dot")
	fmt.Fprintf(&b, "      --base|--head|--path|--depth|--limit|--offset) ;;\n")
	fmt.Fprintf(&b, "      --sort) COMPREPLY=( $(compgen -W %q -- \"${cur}\") ) ;;\n", "path files added deleted low avg attention status")
	fmt.Fprintf(&b, "      *) COMPREPLY=( $(compgen -W %q -- \"${cur}\") ) ;;\n", "--json --jsonl --by-dir --by-status --by-file --depth --sort --reverse --limit --offset --ignore-whitespace --no-ignore-whitespace --base --head --path --compare two-dot three-dot help -h --help")
	fmt.Fprintf(&b, "    esac; return 0; fi\n")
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
			words := completionFlagWordsFor(g, sub)
			if g.name == "mark" && sub == "list" {
				// After --path the next token is the glob pattern: offer no
				// flag words (file completion stays on).
				fmt.Fprintf(&b, "    %q) if [[ \"${prev}\" == \"--path\" ]]; then return 0; fi; COMPREPLY=( $(compgen -W %q -- \"${cur}\") ) ;;\n", g.name+":"+sub, strings.Join(words, " "))
				continue
			}
			fmt.Fprintf(&b, "    %q) COMPREPLY=( $(compgen -W %q -- \"${cur}\") ) ;;\n", g.name+":"+sub, strings.Join(words, " "))
		}
	}
	b.WriteString("  esac\n")
	b.WriteString("  return 0\n")
	b.WriteString("}\n\n")
	b.WriteString("complete -F _diffwalk_complete diffwalk\n")
	return b.String()
}

// buildZshCompletion renders a static zsh completion script from the
// metadata table.
func buildZshCompletion() string {
	var b strings.Builder
	b.WriteString("#compdef diffwalk\n\n")
	b.WriteString("_diffwalk() {\n")
	fmt.Fprintf(&b, "  local -a opts\n  opts=( %s )\n", quoteWords(completionTopWords()))
	b.WriteString("  if (( CURRENT == 2 )); then _describe 'command' opts; return; fi\n")
	fmt.Fprintf(&b, "  if [[ \"${words[2]}\" == \"--compare\" ]] && (( CURRENT == 3 )); then compadd -- %s; return; fi\n", strings.Join(topValueHints(), " "))
	b.WriteString("  local cmd=\"${words[2]}\" sub=\"${words[3]}\"\n")
	b.WriteString("  if [[ \"${cmd}\" == \"completion\" ]]; then if (( CURRENT == 3 )); then compadd -- bash zsh fish help; fi; return; fi\n")
	b.WriteString("  if [[ \"${cmd}\" == \"doctor\" ]]; then compadd -- --json --jsonl help -h --help; return; fi\n")
	b.WriteString("  if [[ \"${cmd}\" == \"stats\" ]]; then\n    case \"${words[CURRENT-1]}\" in\n      --compare) compadd -- two-dot three-dot ;;\n      --base|--head|--path|--depth|--limit|--offset) ;;\n      --sort) compadd -- path files added deleted low avg attention status ;;\n      --*) compadd -- --json --jsonl --by-dir --by-status --by-file --depth --sort --reverse --limit --offset --ignore-whitespace --no-ignore-whitespace --base --head --path --compare --help ;;\n      *) compadd -- --json --jsonl --by-dir --by-status --by-file --depth --sort path files added deleted low avg attention status --reverse --limit --offset --ignore-whitespace --no-ignore-whitespace --base --head --path --compare help -h --help ;;\n    esac; return; fi\n")
	b.WriteString("  if [[ \"${cmd}\" == \"comment\" && \"${sub}\" == \"summary\" ]]; then\n    case \"${words[CURRENT-1]}\" in\n      --depth|--scope|--base|--head|--compare|--path|--author|--text|--since|--until|--limit|--offset) ;;\n      --status) compadd -- open resolved outdated unresolved ;;\n      --sort) compadd -- path total open resolved outdated unresolved author updated ;;\n      --*) compadd -- --json --jsonl --by-dir --by-author --stale --depth --sort --reverse --limit --offset --status --path --author --text --since --until --scope --base --head --compare --help ;;\n      *) compadd -- --json --jsonl --by-dir --by-author --stale --depth --sort path total open resolved outdated unresolved author updated --reverse --limit --offset --status open resolved outdated --path --author --text --since --until --scope --base --head --compare help -h --help ;;\n    esac; return; fi\n")
	b.WriteString("  if [[ \"${cmd}\" == \"comment\" && \"${sub}\" == \"review\" ]]; then\n    case \"${words[CURRENT-1]}\" in\n      --scope|--base|--head|--compare|--path|--author|--text|--since|--until|--limit|--offset|--out) ;;\n      --status) compadd -- open resolved outdated unresolved ;;\n      --sort) compadd -- path size added deleted status low reviewed unreviewed comments open outdated unresolved ;;\n      --*) compadd -- --json --jsonl --markdown --out --check --sort --reverse --limit --offset --ignore-whitespace --no-ignore-whitespace --status --path --author --text --since --until --base --head --compare --help ;;\n      *) compadd -- --json --jsonl --markdown --out --check --sort path size added deleted status low reviewed unreviewed comments open outdated unresolved --reverse --limit --offset --ignore-whitespace --no-ignore-whitespace --status open resolved outdated --path --author --text --since --until --base --head --compare help -h --help ;;\n    esac; return; fi\n")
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
			words := completionFlagWordsFor(g, sub)
			if g.name == "mark" && sub == "list" {
				fmt.Fprintf(&b, "    %q) if [[ \"${words[CURRENT-1]}\" == \"--path\" ]]; then return; fi; compadd -- %s\n", g.name+":"+sub, quoteWords(words))
			} else {
				fmt.Fprintf(&b, "    %q) compadd -- %s\n", g.name+":"+sub, quoteWords(words))
			}
			hints := flagValueHints(g.subFlags[sub])
			if len(hints) > 0 {
				fmt.Fprintf(&b, "      compadd -- %s ;;\n", quoteWords(hints))
			} else {
				b.WriteString("      ;;\n")
			}
		}
	}
	b.WriteString("  esac\n")
	b.WriteString("  if [[ \"${cmd}\" == \"mark\" && \"${sub}\" == \"list\" && \"${words[CURRENT-1]}\" == \"--path\" ]]; then return; fi\n")
	b.WriteString("}\n\n")
	b.WriteString("if [ \"$funcstack[1]\" = \"_diffwalk\" ]; then\n  _diffwalk \"$@\"\nelse\n  compdef _diffwalk diffwalk\nfi\n")
	return b.String()
}

// buildFishCompletion renders a static fish completion script from the
// metadata table. Conditions use fish's built-in __fish_use_subcommand and
// __fish_seen_subcommand_from helpers; file completion is left enabled so
// path-taking commands (mark add/remove, comment add --path) keep it.
func buildFishCompletion() string {
	var b strings.Builder
	b.WriteString("# fish completion for diffwalk\n")
	// config joins the flat top-level commands (its subcommands are listed by
	// the group loop below).
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_use_subcommand' -a '%s'\n", strings.Join(append([]string{"completion", "doctor", "stats"}, completionSubWordsOfAll()...), " "))
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish help'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from doctor' -a '--json --jsonl help -h --help'\n")
	// stats: flags are offered only when the previous token is not a
	// value-taking option; --compare offers its fixed values.
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from stats; and not __fish_prev_arg_in --base --head --path --compare --sort --depth --limit --offset' -a '--json --jsonl --by-dir --by-status --by-file --depth --sort path files added deleted low avg attention status --reverse --limit --offset --ignore-whitespace --no-ignore-whitespace --base --head --path --compare help -h --help'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from stats; and __fish_prev_arg_in --sort' -a 'path files added deleted low avg attention status'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from stats; and __fish_prev_arg_in --compare' -a 'two-dot three-dot'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from summary; and not __fish_seen_subcommand_from --depth --scope --base --head --compare --path --author --text --since --until --sort --limit --offset --status' -a '%s'\n", "--json --jsonl --by-dir --by-author --depth --sort path total open resolved outdated unresolved author updated --reverse --limit --offset --status open resolved outdated --path --author --text --since --until --scope --base --head --compare help -h --help")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from summary; and __fish_prev_arg_in --sort' -a 'path total open resolved outdated unresolved author updated'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from summary; and __fish_prev_arg_in --status' -a 'open resolved outdated unresolved'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from summary; and __fish_prev_arg_in --compare' -a 'two-dot three-dot'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from review; and not __fish_seen_subcommand_from --scope --base --head --compare --path --author --text --since --until --sort --limit --offset --out --status' -a '%s'\n", "--json --jsonl --markdown --out --check --sort path size added deleted status low reviewed unreviewed comments open outdated unresolved --reverse --limit --offset --ignore-whitespace --no-ignore-whitespace --status open resolved outdated --path --author --text --since --until --base --head --compare help -h --help")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from review; and __fish_prev_arg_in --sort' -a 'path size added deleted status low reviewed unreviewed comments open outdated unresolved'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from review; and __fish_prev_arg_in --status' -a 'open resolved outdated unresolved'\n")
	fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from comment; and __fish_seen_subcommand_from review; and __fish_prev_arg_in --compare' -a 'two-dot three-dot'\n")
	for _, f := range completionTopFlags {
		i := strings.IndexByte(f, '(')
		if i < 0 {
			fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_use_subcommand' -a '%s'\n", f)
			continue
		}
		flag := f[:i]
		vals := strings.Split(f[i+1:len(f)-1], "|")
		fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_use_subcommand' -l '%s' -a '%s'\n", strings.TrimLeft(flag, "-"), strings.Join(vals, " "))
	}
	for _, g := range completionGroups {
		fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from %s' -a '%s'\n", g.name, strings.Join(g.subs, " "))
		for _, sub := range g.subs {
			if sub == "help" {
				continue
			}
			words := completionFlagWordsFor(g, sub)
			cond := fmt.Sprintf("__fish_seen_subcommand_from %s; and __fish_seen_subcommand_from %s", g.name, sub)
			if g.name == "mark" && sub == "list" {
				// After --path the next token is the glob pattern: suppress
				// flag words (file completion remains available).
				cond += "; and not __fish_prev_arg_in --path"
			}
			fmt.Fprintf(&b, "complete -c diffwalk -n '%s' -a '%s'\n", cond, strings.Join(words, " "))
			for _, h := range flagValueHints(g.subFlags[sub]) {
				parts := strings.SplitN(h, "=", 2)
				fmt.Fprintf(&b, "complete -c diffwalk -n '__fish_seen_subcommand_from %s; and __fish_seen_subcommand_from %s' -l '%s' -a '%s'\n", g.name, sub, strings.TrimLeft(parts[0], "-"), strings.ReplaceAll(parts[1], "|", " "))
			}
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

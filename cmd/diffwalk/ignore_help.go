package main

// ignoreCommandRows builds the COMMANDS table rows from ignoreSubSummaries so
// the group help and the unknown-subcommand suggestions cannot drift.
func ignoreCommandRows() []string {
	rows := make([]string, 0, len(ignoreSubSummaries))
	for _, kv := range ignoreSubSummaries {
		rows = append(rows, usageCommand(kv[0], kv[1]))
	}
	return rows
}

// ignoreDoc is the group overview behind "diffwalk ignore --help" and
// "diffwalk help ignore".
func ignoreDoc() usageDoc {
	return usageDoc{
		Title: "diffwalk ignore — inspect low-attention ignore rules",
		Usage: []string{
			"diffwalk ignore check [PATH...] [--stdin] [--null] [--json|--jsonl] [--quiet]",
			"diffwalk ignore rules [--json|--jsonl|--count [--json]] [--source default|global|repo]...",
			"diffwalk ignore path [--json|--jsonl]",
			"diffwalk ignore init [--repo]",
		},
		Sections: []usageSection{
			{Heading: "COMMANDS", Lines: ignoreCommandRows()},
			{Heading: "OPTIONS", Lines: []string{
				usageDef("--json", "print JSON: check prints an array of per-path objects; rules prints one object with the rules and metadata"),
				usageDef("--jsonl", "print one compact JSON object per line (check: per path, NUL-terminated with --null; rules: one rule object per line); rejects --json"),
				usageDef("--stdin", "check: read more paths from standard input after any positional ones"),
				usageDef("--null", "check: use NUL as the --stdin input separator and output record terminator (not with --json)"),
				usageDef("--quiet", "check: print nothing and only set the exit code"),
				usageDef("--source default|global|repo", "rules: keep only rules from those sources (repeatable, comma-separated); the --json metadata fields stay complete"),
				usageDef("--count", "rules: print \"<N> rules\" (\"1 rule\" for one) and with --json {total,negated,default,global,repo} over the filtered set (rejected with --jsonl)"),
				usageDef("--repo", "init: write the commented repository template to .diffwalkignore in the repository root (exit 2 outside a repository)"),
			}},
			{Heading: "NOTES", Lines: usageNotes(
				"check reports whether each path is a low-attention file under the active ignore rules and which rule line matched (exit 0 when at least one path is low-attention, 1 when none are, 2 on a usage or path error). Paths may be relative to the current directory or the repository root, or absolute inside the repository.",
				"rules lists the active rules (the user config file when present, otherwise the built-in defaults) with their source line numbers. path prints the global ignore config path and whether it exists. init writes the commented default rules to the global ignore config; it never overwrites an existing file and exits 1 when one is already there.",
				"The global ignore config path is $XDG_CONFIG_HOME/diffwalk/ignore, or ~/.config/diffwalk/ignore when XDG_CONFIG_HOME is unset. A .diffwalkignore file at the repository root is layered on top of it: its rules are appended after the global (or built-in default) rules, so a local rule can override a global one with !pattern. checks, rules and path report the local file when run inside a repository; init without --repo only writes the global config.",
			)},
		},
	}
}

var ignoreUsage = ignoreDoc().render()

// ignoreSubDoc is the per-subcommand help document (same text as ignore <sub>
// --help). An unknown name falls back to the group overview, matching
// commentSubDoc's defensive default.
func ignoreSubDoc(sub string) usageDoc {
	switch sub {
	case "check":
		return usageDoc{
			Title: "diffwalk ignore check — classify paths as low-attention or not",
			Usage: []string{
				"diffwalk ignore check [PATH...] [--stdin] [--null] [--json|--jsonl] [--quiet]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--stdin", "read more paths from standard input after any positional ones (one per line, or NUL-separated with --null)"),
					usageDef("--null", "use NUL as the --stdin input separator and the output record terminator instead of a newline (not with --json)"),
					usageDef("--json", "print per-path JSON objects"),
					usageDef("--jsonl", "print one compact JSON object per path; cannot be combined with --json"),
					usageDef("--quiet", "print nothing and only set the exit code (cannot be combined with --json, --jsonl or --null)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"check reports whether each path is a low-attention file under the active ignore rules and which rule line matched (exit 0 when at least one path is low-attention, 1 when none are, 2 on a usage or path error). Paths may be relative to the current directory or the repository root, or absolute inside the repository. --null switches both the --stdin input separator and the output record terminator to NUL instead of a newline (not with --json).",
					"The ignore rules come from the global ignore config ($XDG_CONFIG_HOME/diffwalk/ignore, or ~/.config/diffwalk/ignore when unset) and, inside a repository, the repository-root .diffwalkignore layered on top: its rules are appended after the global (or built-in default) rules, so a local rule can override a global one with !pattern.",
					"Run \"diffwalk ignore --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "rules":
		return usageDoc{
			Title: "diffwalk ignore rules — list the active ignore rules",
			Usage: []string{
				"diffwalk ignore rules [--json|--jsonl|--count [--json]] [--source default|global|repo]...",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--source default|global|repo", "keep only rules from those sources (repeatable, comma-separated); the --json metadata fields stay complete"),
					usageDef("--count", "print \"<N> rules\" (\"1 rule\" for one) and with --json {total,negated,default,global,repo} over the filtered set (rejected with --jsonl)"),
					usageDef("--json", "print one JSON object with the filtered rules and metadata"),
					usageDef("--jsonl", "print one compact rule object per line; cannot be combined with --json"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"rules lists the active rules (the user config file when present, otherwise the built-in defaults) with their source line numbers. The metadata fields of --json stay complete even when --source filters the listed rules. --jsonl cannot be combined with --json, and --count cannot be combined with --jsonl (exit 2).",
					"The global ignore config path is $XDG_CONFIG_HOME/diffwalk/ignore, or ~/.config/diffwalk/ignore when XDG_CONFIG_HOME is unset. A .diffwalkignore file at the repository root is layered on top of it: its rules are appended after the global (or built-in default) rules, so a local rule can override a global one with !pattern.",
					"Run \"diffwalk ignore --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "path":
		return usageDoc{
			Title: "diffwalk ignore path — print the ignore config paths",
			Usage: []string{
				"diffwalk ignore path [--json|--jsonl]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--json", "print {\"path\",\"exists\"}"),
					usageDef("--jsonl", "print the same object as one compact line; cannot be combined with --json"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"path prints the global ignore config path ($XDG_CONFIG_HOME/diffwalk/ignore, or ~/.config/diffwalk/ignore when XDG_CONFIG_HOME is unset) and whether it exists. Inside a repository the report includes the repository-root .diffwalkignore when present. --jsonl cannot be combined with --json (exit 2).",
					"Run \"diffwalk ignore --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "init":
		return usageDoc{
			Title: "diffwalk ignore init — write the default ignore config (never overwrites)",
			Usage: []string{
				"diffwalk ignore init [--repo]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--repo", "write the commented repository template to .diffwalkignore in the current repository root instead (exit 2 outside a repository)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"init writes the commented default rules to the global ignore config ($XDG_CONFIG_HOME/diffwalk/ignore, or ~/.config/diffwalk/ignore when XDG_CONFIG_HOME is unset); it never overwrites an existing file and exits 1 when one is already there. With --repo it writes the commented repository template to .diffwalkignore in the current repository root instead (exit 2 outside a repository; it never overwrites an existing file).",
					"Run \"diffwalk ignore --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	}
	return ignoreDoc()
}

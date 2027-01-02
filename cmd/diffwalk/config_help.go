package main

// configCommandRows builds the COMMANDS table rows from configSubSummaries,
// the same summary table the unknown-subcommand suggestions use, so the group
// help cannot drift from it.
func configCommandRows() []string {
	rows := make([]string, 0, len(configSubSummaries))
	for _, kv := range configSubSummaries {
		rows = append(rows, usageCommand(kv[0], kv[1]))
	}
	return rows
}

// configDoc is the group overview behind "diffwalk config --help" and
// "diffwalk help config".
func configDoc() usageDoc {
	return usageDoc{
		Title: "diffwalk config — show, init, set or unset settings",
		Usage: []string{
			"diffwalk config path [--json|--jsonl]",
			"diffwalk config show [--json|--jsonl]",
			"diffwalk config init",
			"diffwalk config set [--dry-run] [--json|--jsonl] KEY VALUE",
			"diffwalk config unset [--dry-run] [--json|--jsonl] KEY [KEY...]",
		},
		Sections: []usageSection{
			{Heading: "COMMANDS", Lines: configCommandRows()},
			{Heading: "OPTIONS", Lines: []string{
				usageDef("--json", "print a structured JSON object instead of text (shape per subcommand, see NOTES)"),
				usageDef("--jsonl", "print one compact JSON object per line where supported (show: one setting per line; rejected with --json)"),
				usageDef("--dry-run", "set/unset: print what would change, write nothing"),
				usageDef("base REF", "set key: base ref (for example origin/master; must not be empty)"),
				usageDef("compare MODE", "set key: two-dot (default) or three-dot comparison between base and target"),
				usageDef("layout MODE", "set key: diff layout: auto (default), unified or split"),
				usageDef("theme NAME", "set key: colour theme: auto (default), dark or light"),
				usageDef("icons BOOL", "set key: Nerd Font icons (1/true enables, 0/false/off disables; shown as on/off)"),
				usageDef("whitespace BOOL", "set key: ignore whitespace-only changes by default (ignore/1/true enables, 0/false/off disables; shown as on/off)"),
			}},
			{Heading: "NOTES", Lines: usageNotes(
				"path prints the global configuration file path ($XDG_CONFIG_HOME/diffwalk/config, default ~/.config/diffwalk/config) and whether it exists (--json: {\"path\",\"exists\"}; --jsonl: one compact line). show prints the six settings (base, compare, layout, theme, icons, whitespace) with their effective value and source (env, config or default; icons/whitespace are shown as on/off; NO_COLOR reports theme as mono from env). --json prints {\"path\",\"exists\",\"settings\":{key:{\"value\",\"source\"}}} and --jsonl prints one {\"key\",\"value\",\"source\"} object per setting in that order. show reads the config file like the TUI: an unreadable or malformed file exits 1 naming the error.",
				"init writes the commented default config to the global path and never overwrites an existing file (exit 1 when one is already there).",
				"set validates KEY (base, compare, layout, theme, icons, whitespace) and VALUE (the same rules the file parser enforces, normalized to lowercase), replaces the key's line in place or appends it (a missing file starts from the default template), and writes atomically; comments and other keys are kept. unset removes the listed keys' assignment lines (a key that is not set is a no-op); unknown keys exit 2 before anything is written. Both accept --dry-run (print what would change, write nothing) and --json/--jsonl ({path,key,value,changed} / {path,keys,removed,changed}, plus dryRun when previewing).",
				"--jsonl cannot be combined with --json (exit 2); unknown flags or subcommands exit 2. path and show are read-only; none create the database or any directory except init and set creating the config directory.",
				"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
			)},
		},
	}
}

var configUsage = configDoc().render()

// configSubDoc is the per-subcommand help document (same text as config <sub>
// --help). An unknown name falls back to the group overview.
func configSubDoc(sub string) usageDoc {
	switch sub {
	case "path":
		return usageDoc{
			Title: "diffwalk config path — print the config file path",
			Usage: []string{"diffwalk config path [--json|--jsonl]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--json", "print {\"path\",\"exists\"}"),
					usageDef("--jsonl", "print the same object as one compact line; cannot be combined with --json"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"path prints the global configuration file path ($XDG_CONFIG_HOME/diffwalk/config, default ~/.config/diffwalk/config) and whether it exists. It is read-only and never creates the file or the database.",
					"Run \"diffwalk config --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "show":
		return usageDoc{
			Title: "diffwalk config show — print effective values and their sources",
			Usage: []string{"diffwalk config show [--json|--jsonl]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--json", "print {\"path\",\"exists\",\"settings\":{key:{\"value\",\"source\"}}}"),
					usageDef("--jsonl", "print one {\"key\",\"value\",\"source\"} object per setting in that order; cannot be combined with --json"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"show prints the six settings (base, compare, layout, theme, icons, whitespace) with their effective value and source (env, config or default; icons/whitespace are shown as on/off; NO_COLOR reports theme as mono from env). show reads the config file like the TUI: an unreadable or malformed file exits 1 naming the error. It is read-only and never creates the database.",
					"Run \"diffwalk config --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "init":
		return usageDoc{
			Title: "diffwalk config init — write a commented config template (never overwrites)",
			Usage: []string{"diffwalk config init"},
			Sections: []usageSection{
				{Heading: "NOTES", Lines: usageNotes(
					"init writes the commented default config to the global path ($XDG_CONFIG_HOME/diffwalk/config, default ~/.config/diffwalk/config) and never overwrites an existing file (exit 1 when one is already there). It creates the config directory when missing and never touches the database.",
					"Run \"diffwalk config --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "set":
		return usageDoc{
			Title: "diffwalk config set — set a config key",
			Usage: []string{"diffwalk config set [--dry-run] [--json|--jsonl] KEY VALUE"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--dry-run", "print what would change, write nothing"),
					usageDef("--json", "print {path,key,value,changed} (plus dryRun when previewing)"),
					usageDef("--jsonl", "print the same object as one compact line; cannot be combined with --json"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"set validates KEY (base, compare, layout, theme, icons, whitespace) and VALUE (the same rules the file parser enforces, normalized to lowercase), replaces the key's line in place or appends it (a missing file starts from the default template), and writes atomically; comments and other keys are kept. Unknown keys or invalid values exit 2 before anything is written.",
					"Run \"diffwalk config --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "unset":
		return usageDoc{
			Title: "diffwalk config unset — remove a config key",
			Usage: []string{"diffwalk config unset [--dry-run] [--json|--jsonl] KEY [KEY...]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--dry-run", "print what would change, write nothing"),
					usageDef("--json", "print {path,keys,removed,changed} (plus dryRun when previewing)"),
					usageDef("--jsonl", "print the same object as one compact line; cannot be combined with --json"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"unset removes the listed keys' assignment lines (a key that is not set is a no-op); unknown keys exit 2 before anything is written. Comments and other keys are kept and the file is written atomically.",
					"Run \"diffwalk config --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	}
	return configDoc()
}

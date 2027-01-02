package main

// bookmarkCommandRows builds the COMMANDS table rows from bookmarkSubSummaries,
// the same summary table the unknown-subcommand suggestions use, so the group
// help cannot drift from it.
func bookmarkCommandRows() []string {
	rows := make([]string, 0, len(bookmarkSubSummaries))
	for _, kv := range bookmarkSubSummaries {
		rows = append(rows, usageCommand(kv[0], kv[1]))
	}
	return rows
}

// bookmarkDoc is the group overview behind "diffwalk bookmark --help" and
// "diffwalk help bookmark".
func bookmarkDoc() usageDoc {
	return usageDoc{
		Title: "diffwalk bookmark — manage line bookmarks",
		Usage: []string{
			"diffwalk bookmark list [--json|--jsonl] [--scope KEY] [--path PATTERN]... [--side new|old] [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk bookmark add (PATH:LINE | --path PATH (--new N | --old M) | --stdin) [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk bookmark remove (PATH:LINE | --path PATH (--new N | --old M) | --stdin) [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk bookmark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk bookmark checks [--json|--jsonl] [--path PATTERN]... [--scope KEY] [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk bookmark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
		},
		Sections: []usageSection{
			{Heading: "COMMANDS", Lines: bookmarkCommandRows()},
			{Heading: "OPTIONS", Lines: []string{
				usageDef("--json", "print a structured JSON object instead of text (shape per subcommand, see NOTES)"),
				usageDef("--jsonl", "print one compact JSON object per bookmark (list: per bookmark, checks: per entry); cannot be combined with --json"),
				usageDef("--path PATTERN", "list/checks: keep only matching paths (repeatable gitignore-style glob, each flag one whole pattern, union); add/remove: single anchor path with --new N or --old M"),
				usageDef("--scope KEY", "list/checks: use an explicit stored scope instead of deriving the comparison (checks reports \"stored\")"),
				usageDef("--side new|old", "list: keep only new-side or old-side anchors before sorting"),
				usageDef("--sort path|line", "list/checks: path (default) or line first"),
				usageDef("--reverse", "list/checks: flip the order"),
				usageDef("--new N", "add/remove: new-side line number (positive integer, with --path)"),
				usageDef("--old M", "add/remove: old-side line number (positive integer, with --path)"),
				usageDef("--stdin", "add/remove: read JSONL bookmark records from standard input"),
				usageDef("--dry-run", "add/remove/clear/prune: validate and preview without writing (never creates the database)"),
				usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
				usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
				usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
			}},
			{Heading: "NOTES", Lines: usageNotes(
				"diffwalk bookmark reads and updates the diff page bookmarks (the B key in the TUI) from the global SQLite database. Bookmarks are stored per repository and review scope, keyed by file path and line anchor (new-side line, or old-side line for deletions).",
				"list prints every bookmark of the current comparison, one \"<path>:<line>  new N\" (or \"old M\") line per bookmark in path order; --sort line orders by line first, --reverse flips the order. --path PATTERN (repeatable; gitignore-style glob, * and ? within one segment, ** across segments, case-sensitive; each flag is one whole pattern; union) keeps only matching paths; --side new|old keeps only new-side or old-side anchors before sorting. --json prints {scope,base,head,compare,bookmarks:[{path,old,new,line,anchorKey}]}; --jsonl prints one bookmark object per line. --scope KEY lists an explicit stored scope without deriving the comparison (the JSON carries \"stored\": true and omits base/head/compare). With no bookmarks it prints \"no bookmarks\".",
				"add/remove set or delete one bookmark of the current derived comparison. The anchor is a new-side PATH:LINE or --path PATH with --new N / --old M (mutually exclusive, positive integers). Both are idempotent: adding an existing bookmark or removing a missing one prints changed=false in JSON. Text output is \"bookmarked <path>:<line>\" / \"unbookmarked <path>:<line>\". --dry-run validates and previews without writing. --stdin reads JSONL records from standard input instead of a single target: each line has \"path\" (optionally with a :LINE suffix) plus \"new\" or \"old\" (positive integers) or \"anchorKey\" (n:N / o:N); all lines are parsed and validated before anything runs (malformed JSON, unknown fields, non-positive lines or missing fields exit 2 and write nothing). Valid records whose anchor is not in the derived diff are reported as failed results (error text, not written) while the rest proceed; the command exits 1 when any failed and 0 otherwise. --json prints {action,scope,results:[{path,old,new,line,anchorKey,changed,error?}],changed,unchanged,failed,dryRun?}. --stdin cannot be combined with PATH:LINE or --path/--new/--old (exit 2).",
				"add/remove validate the target against the derived change set: the path must be a changed file and the line must exist on the requested side of its diff (old-side anchors only exist where the base has the line, new-side anchors where the head has it), so a bookmark always matches a TUI anchor. The text output reports the requested state even when it was already set; --json's changed flag says whether a write happened.",
				"clear removes every bookmark of the current derived scope; text prints one \"<path>:<line>  new N|old M  cleared\" row per bookmark (or \"no bookmarks\") and --json prints {action,scope,paths,count} with paths as <path>:<line>. --dry-run previews without deleting. checks lists every bookmark of the derived scope (or an explicit --scope KEY) with its status: \"ok\" (path in the change set and anchor in its diff), \"stale-file\" (path not in the change set) or \"stale-line\" (anchor not in the file's diff); explicit --scope skips the diff check and reports \"stored\". Text rows are \"<status>  <path>:<line>  new N|old M\", no bookmarks prints \"no bookmarks\", --json prints {scope,base,head,compare,stale,bookmarks:[...,{status,reason}]} (stale counts non-ok entries), --jsonl prints one entry per line. checks is read-only, never creates the database, and exits 0 when it only finds stale entries. --scope and --base/--head/--compare are mutually exclusive (exit 2).",
				"prune removes the current derived scope's stale bookmarks (same rule as checks): text rows are \"<path>:<line>  new N|old M  pruned\" (dry-run: \"would be pruned\"), no stale bookmarks prints \"no stale bookmarks\", --json prints {action:\"pruned\",scope,paths,count,stale} (dryRun: true when previewing). --dry-run and an empty stale set open the store read-only and never create the database. --scope is rejected (exit 2).",
				"The comparison is derived from the work tree like the mark and comment CLIs (DIFFWALK_BASE and DIFFWALK_COMPARE provide defaults); --scope is only accepted by list and checks. Read-only commands (list, checks and every --dry-run) and a no-op clear or prune open the store read-only and never create the database.",
				"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
			)},
		},
	}
}

var bookmarkUsage = bookmarkDoc().render()

// bookmarkSubDoc is the per-subcommand help document (same text as bookmark
// <sub> --help). An unknown name falls back to the group overview.
func bookmarkSubDoc(sub string) usageDoc {
	switch sub {
	case "list":
		return usageDoc{
			Title: "diffwalk bookmark list — list bookmarks of the current range",
			Usage: []string{
				"diffwalk bookmark list [--json|--jsonl] [--scope KEY] [--path PATTERN]... [--side new|old] [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--json", "print {scope,base,head,compare,bookmarks:[{path,old,new,line,anchorKey}]}"),
					usageDef("--jsonl", "print one compact bookmark object per line; cannot be combined with --json"),
					usageDef("--scope KEY", "list an explicit stored scope without deriving the comparison (stored:true, no base/head/compare)"),
					usageDef("--path PATTERN", "keep only matching paths (repeatable gitignore-style glob, each flag one whole pattern, union)"),
					usageDef("--side new|old", "keep only new-side or old-side anchors before sorting"),
					usageDef("--sort path|line", "path (default) or line first"),
					usageDef("--reverse", "flip the order"),
					usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
					usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
					usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"list prints every bookmark of the current comparison, one \"<path>:<line>  new N\" (or \"old M\") line per bookmark in path order; with no bookmarks it prints \"no bookmarks\". --scope and --base/--head/--compare are mutually exclusive (exit 2). It is read-only and never creates the database.",
					"Run \"diffwalk bookmark --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "add", "remove":
		title := "diffwalk bookmark add — bookmark a line"
		usage := []string{"diffwalk bookmark add (PATH:LINE | --path PATH (--new N | --old M) | --stdin) [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]"}
		verb := "bookmarks"
		if sub == "remove" {
			title = "diffwalk bookmark remove — remove a bookmark"
			usage = []string{"diffwalk bookmark remove (PATH:LINE | --path PATH (--new N | --old M) | --stdin) [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]"}
			verb = "unbookmarks"
		}
		return usageDoc{
			Title: title,
			Usage: usage,
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--path PATH", "anchor path for --new N or --old M (mutually exclusive with PATH:LINE)"),
					usageDef("--new N", "new-side line number (positive integer, with --path)"),
					usageDef("--old M", "old-side line number (positive integer, with --path)"),
					usageDef("--stdin", "read JSONL bookmark records instead of a single target (cannot combine with PATH:LINE or --path/--new/--old)"),
					usageDef("--dry-run", "validate and preview without writing (never creates the database)"),
					usageDef("--json", "print {action,scope,path,old,new,anchorKey,changed,dryRun?} (with --stdin: the summary {action,scope,results:[...],changed,unchanged,failed,dryRun?})"),
					usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
					usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
					usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					sub+" "+verb+" one bookmark of the current derived comparison. The anchor is a new-side PATH:LINE or --path PATH with --new N / --old M (mutually exclusive, positive integers). It is idempotent: adding an existing bookmark or removing a missing one prints changed=false in JSON; text output is \"bookmarked <path>:<line>\" / \"unbookmarked <path>:<line>\". The target is validated against the derived change set: the path must be a changed file and the line must exist on the requested side of its diff.",
					"--stdin reads JSONL records from standard input instead of a single target: each line has \"path\" (optionally with a :LINE suffix) plus \"new\" or \"old\" (positive integers) or \"anchorKey\" (n:N / o:N); all lines are parsed and validated before anything runs (malformed JSON, unknown fields, non-positive lines or missing fields exit 2 and write nothing). Valid records whose anchor is not in the derived diff are reported as failed results (error text, not written) while the rest proceed; the command exits 1 when any failed and 0 otherwise. --scope is only supported by list and checks (exit 2).",
					"Run \"diffwalk bookmark --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "clear":
		return usageDoc{
			Title: "diffwalk bookmark clear — clear every bookmark of the scope",
			Usage: []string{"diffwalk bookmark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--dry-run", "preview without deleting (never creates the database)"),
					usageDef("--json", "print {action,scope,paths,count} with paths as <path>:<line> (plus dryRun when previewing)"),
					usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
					usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
					usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"clear removes every bookmark of the current derived scope; text prints one \"<path>:<line>  new N|old M  cleared\" row per bookmark (or \"no bookmarks\"). --dry-run previews without deleting; a no-op clear opens the store read-only and never creates the database. --scope is only supported by list and checks (exit 2).",
					"Run \"diffwalk bookmark --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "checks":
		return usageDoc{
			Title: "diffwalk bookmark checks — report ok / stale-file / stale-line per bookmark",
			Usage: []string{"diffwalk bookmark checks [--json|--jsonl] [--path PATTERN]... [--scope KEY] [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--json", "print {scope,base,head,compare,stale,bookmarks:[...,{status,reason}]}"),
					usageDef("--jsonl", "print one compact entry per line; cannot be combined with --json"),
					usageDef("--scope KEY", "check an explicit stored scope without deriving the comparison (reports \"stored\")"),
					usageDef("--path PATTERN", "keep only matching paths (repeatable gitignore-style glob, each flag one whole pattern, union)"),
					usageDef("--sort path|line", "path (default) or line first"),
					usageDef("--reverse", "flip the order"),
					usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
					usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
					usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"checks lists every bookmark of the derived scope (or an explicit --scope KEY) with its status: \"ok\" (path in the change set and anchor in its diff), \"stale-file\" (path not in the change set) or \"stale-line\" (anchor not in the file's diff); explicit --scope skips the diff check and reports \"stored\". Text rows are \"<status>  <path>:<line>  new N|old M\", no bookmarks prints \"no bookmarks\", --json prints {scope,base,head,compare,stale,bookmarks:[...,{status,reason}]} (stale counts non-ok entries), --jsonl prints one entry per line. checks is read-only, never creates the database, and exits 0 when it only finds stale entries. --scope and --base/--head/--compare are mutually exclusive (exit 2).",
					"Run \"diffwalk bookmark --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "prune":
		return usageDoc{
			Title: "diffwalk bookmark prune — remove stale bookmarks",
			Usage: []string{"diffwalk bookmark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--dry-run", "preview without deleting (never creates the database)"),
					usageDef("--json", "print {action:\"pruned\",scope,paths,count,stale} (plus dryRun when previewing)"),
					usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
					usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
					usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"prune removes the current derived scope's stale bookmarks (same rule as checks): text rows are \"<path>:<line>  new N|old M  pruned\" (dry-run: \"would be pruned\"), no stale bookmarks prints \"no stale bookmarks\". --dry-run and an empty stale set open the store read-only and never create the database. --scope is rejected (exit 2).",
					"Run \"diffwalk bookmark --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	}
	return bookmarkDoc()
}

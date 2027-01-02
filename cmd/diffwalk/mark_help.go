package main

// markCommandRows builds the COMMANDS table rows from markSubSummaries, the
// same summary table the unknown-subcommand suggestions use, so the group
// help cannot drift from it.
func markCommandRows() []string {
	rows := make([]string, 0, len(markSubSummaries))
	for _, kv := range markSubSummaries {
		rows = append(rows, usageCommand(kv[0], kv[1]))
	}
	return rows
}

// markDoc is the group overview behind "diffwalk mark --help" and
// "diffwalk help mark".
func markDoc() usageDoc {
	return usageDoc{
		Title: "diffwalk mark — manage reviewed marks",
		Usage: []string{
			"diffwalk mark list [--json|--jsonl|--count [--json]] [--reviewed|--unreviewed] [--low-attention] [--path PATTERN]... [--sort KEY] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk mark list --stale [--json|--jsonl] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk mark list --scope KEY [--json|--jsonl]",
			"diffwalk mark add [PATH...] [--all] [--path PATTERN]... [--stdin] [--null] [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk mark remove [PATH...] [--all] [--path PATTERN]... [--stdin] [--null] [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk mark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
			"diffwalk mark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
		},
		Sections: []usageSection{
			{Heading: "COMMANDS", Lines: markCommandRows()},
			{Heading: "OPTIONS", Lines: []string{
				usageDef("--json", "print a structured JSON object instead of text (shape per subcommand, see NOTES)"),
				usageDef("--jsonl", "print one compact JSON object per row (list: per file, stale or stored path); cannot be combined with --json"),
				usageDef("--count", "list: print \"<N> files\" (with --json {total,reviewed,unreviewed,lowAttention}) over the filtered rows before paging"),
				usageDef("--reviewed", "list: keep only reviewed files (mutually exclusive with --unreviewed)"),
				usageDef("--unreviewed", "list: keep only unreviewed files (mutually exclusive with --reviewed)"),
				usageDef("--low-attention", "list: keep only low-attention files"),
				usageDef("--path PATTERN", "list/add/remove: keep or select changed files matching a gitignore-style glob (repeatable; patterns form a union)"),
				usageDef("--sort KEY", "list: path|size|added|deleted|status|low|reviewed|unreviewed (default path; comments/open/outdated/unresolved are comment review only)"),
				usageDef("--reverse", "list: reverse the final row order (not with --stale or --scope)"),
				usageDef("--limit N", "list: page the filtered sorted rows; positive integer (not with --stale or --scope)"),
				usageDef("--offset N", "list: skip the first N rows; non-negative integer (not with --stale or --scope)"),
				usageDef("--ignore-whitespace", "list: hide files whose changes are whitespace-only (git -w); overrides DIFFWALK_WHITESPACE"),
				usageDef("--no-ignore-whitespace", "list: force the full change set; cannot be combined with --ignore-whitespace"),
				usageDef("--stale", "list: show the scope's stored marks that no longer verify (mutually exclusive with --scope)"),
				usageDef("--scope KEY", "list: list every stored mark of an explicit scope key without deriving the comparison"),
				usageDef("--all", "add/remove: apply to every changed file instead of named paths"),
				usageDef("--stdin", "add/remove: append paths read from standard input (JSONL rows or one path per line)"),
				usageDef("--null", "add/remove --stdin: use NUL-separated input and NUL-terminated text rows (not with --json)"),
				usageDef("--dry-run", "add/remove/clear/prune: print what would change, write nothing"),
				usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
				usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
				usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
			}},
			{Heading: "NOTES", Lines: usageNotes(
				"Review marks (the \"reviewed\" state shown in the tree) are stored per scope with both-sided content fingerprints, the same way the TUI stores them: a mark stops applying when the file's content changes.",
				"list prints every changed file of the current comparison with its review state (text: \"<reviewed|unreviewed>  <status>  <path>  +A -D\"). --json prints one object with scope/base/head/compare, optional baseline (the scope's recorded baseline commit, first 8 characters), counts (including lowAttention) and the files array; --count prints \"<N> files\" and with --json {total,reviewed,unreviewed,lowAttention}; --jsonl prints one compact JSON object per file row (--stale: {\"path\":...,\"stale\":true}; --scope: {\"path\":...,\"stored\":true}). --stale lists the stored marks that no longer verify; --scope KEY lists every stored mark of an explicit scope without deriving the comparison. --stale and --scope are mutually exclusive with --reviewed/--unreviewed/--low-attention, --sort/--reverse, --limit/--offset and --ignore-whitespace/--no-ignore-whitespace; --scope also rejects --base/--head/--compare (exit 2).",
				"add marks the named changed files reviewed and remove unmarks them; --all applies to every changed file. clear drops every stored mark of the scope (including stale marks); prune drops only the scope's stale marks. --path PATTERN (repeatable, mutually exclusive with explicit paths and --all; each flag is one whole pattern, no comma split) selects changed files matching a glob: * and ? within one path segment, ** across segments, case-sensitive; no match prints \"no files match PATTERN\" and exits 0; --stdin paths combine with the matches (union). Paths are resolved against the working directory and must be changed files of the current comparison. --stdin reads newline-separated paths (a line starting with { is parsed as a JSONL object whose path field is taken, so \"mark list --jsonl | mark add --stdin\" works; unknown fields, duplicate keys or an empty path exit 2 naming the line); with --null input is NUL-separated and verbatim.",
				"The comparison is derived from the work tree like the TUI and the comment CLI (DIFFWALK_BASE and DIFFWALK_COMPARE provide defaults); add/remove/clear/prune do not take --scope because they need the current change list and fingerprints. --dry-run prints what would change without writing the store; list and --dry-run never create the database.",
				"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
			)},
		},
	}
}

var markUsage = markDoc().render()

// markSubDoc is the per-subcommand help document (same text as mark <sub>
// --help). An unknown name falls back to the group overview.
func markSubDoc(sub string) usageDoc {
	switch sub {
	case "list":
		return usageDoc{
			Title: "diffwalk mark list — list changed files with their review state",
			Usage: []string{
				"diffwalk mark list [--json|--jsonl|--count [--json]] [--reviewed|--unreviewed] [--low-attention] [--path PATTERN]... [--sort KEY] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--base REF] [--head REF] [--compare MODE]",
				"diffwalk mark list --stale [--json|--jsonl] [--base REF] [--head REF] [--compare MODE]",
				"diffwalk mark list --scope KEY [--json|--jsonl]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--json", "print one object with scope/base/head/compare, optional baseline, counts and files"),
					usageDef("--jsonl", "print one compact JSON object per file row; cannot be combined with --json"),
					usageDef("--count", "print \"<N> files\" and with --json {total,reviewed,unreviewed,lowAttention} before paging"),
					usageDef("--reviewed", "keep only reviewed files (mutually exclusive with --unreviewed)"),
					usageDef("--unreviewed", "keep only unreviewed files (mutually exclusive with --reviewed)"),
					usageDef("--low-attention", "keep only low-attention files"),
					usageDef("--path PATTERN", "keep only matching changed files (repeatable gitignore-style glob; each flag is one whole pattern, no comma split; patterns form a union)"),
					usageDef("--sort KEY", "path|size|added|deleted|status|low|reviewed|unreviewed (default path)"),
					usageDef("--reverse", "reverse the final row order (not with --stale or --scope)"),
					usageDef("--limit N", "page the filtered sorted rows; positive integer"),
					usageDef("--offset N", "skip the first N rows; non-negative integer"),
					usageDef("--ignore-whitespace", "hide files whose changes are whitespace-only (git -w); overrides DIFFWALK_WHITESPACE"),
					usageDef("--no-ignore-whitespace", "force the full change set; cannot be combined with --ignore-whitespace"),
					usageDef("--stale", "list the stored marks of the scope that no longer verify"),
					usageDef("--scope KEY", "list every stored mark of an explicit scope without deriving the comparison"),
					usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
					usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
					usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"list prints every changed file of the current comparison with its review state (text: \"<reviewed|unreviewed>  <status>  <path>  +A -D\"; low-attention files append \"  low\"); no rows prints \"no files\". --count prints \"<N> files\" with --json {total,reviewed,unreviewed,lowAttention}, rejected with --jsonl, --stale and --scope; --jsonl cannot be combined with --json; --sort path|size|added|deleted|status|low|reviewed|unreviewed orders the rows (comments, open, outdated and unresolved are only supported by comment review); --limit N and --offset N page the filtered sorted rows (--json adds limit/offset when given and an explicit --offset 0 is echoed; the reviewed/unreviewed/lowAttention counts stay the full filtered totals; out-of-range pages print no rows) and are rejected with --stale and --scope. --ignore-whitespace / --no-ignore-whitespace (mutually exclusive) apply to the plain list only (exit 2 with --stale or --scope) and --json adds \"ignoreWhitespace\": true when active.",
					"--stale lists the stored marks that no longer verify (fingerprint changed or path left the change list) as \"<path>  stale\" (--json: stale:true and paths); --scope KEY lists every stored mark of an explicit scope as \"<path>  stored\" (--json: stored:true and paths) without deriving the comparison. --stale and --scope are mutually exclusive with the filters above and with each other; --scope also rejects --base/--head/--compare (exit 2).",
					"Run \"diffwalk mark --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "add", "remove":
		title := "diffwalk mark add — mark changed files reviewed"
		usage := []string{"diffwalk mark add [PATH...] [--all] [--path PATTERN]... [--stdin] [--null] [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]"}
		verb := "marks the named changed files reviewed"
		if sub == "remove" {
			title = "diffwalk mark remove — unmark changed files"
			usage = []string{"diffwalk mark remove [PATH...] [--all] [--path PATTERN]... [--stdin] [--null] [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]"}
			verb = "unmarks the named changed files"
		}
		return usageDoc{
			Title: title,
			Usage: usage,
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--all", "apply to every changed file instead of named paths (mutually exclusive with paths and --stdin)"),
					usageDef("--path PATTERN", "select changed files matching a gitignore-style glob (repeatable; mutually exclusive with explicit paths and --all)"),
					usageDef("--stdin", "append paths read from standard input (JSONL rows or one path per line)"),
					usageDef("--null", "use NUL-separated --stdin input and NUL-terminated text rows (requires --stdin; not with --json)"),
					usageDef("--dry-run", "print what would change, write nothing"),
					usageDef("--json", "print {action, scope, paths, count} (plus dryRun when previewing)"),
					usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
					usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
					usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					sub+" "+verb+" with their current fingerprints (a mark stores a fingerprint per side and stops applying when the file changes). --path PATTERN (repeatable) selects changed files matching a glob: * and ? within one path segment, ** across segments, case-sensitive; no match prints \"no files match PATTERN\" and exits 0; --stdin paths combine with the matches (union). Paths are resolved against the working directory and must be changed files of the current comparison.",
					"--stdin reads newline-separated paths from standard input (trimmed); a line starting with { is parsed as a JSONL object whose path field is taken, with the other mark list --jsonl fields accepted and ignored, so \"mark list --jsonl | mark add --stdin\" works; unknown fields, duplicate keys, trailing content or an empty path exit 2 naming the line; with --null input is NUL-separated and verbatim (for \"git diff -z --name-only\"). --all is mutually exclusive with paths and --stdin; --scope is not supported (exit 2). --dry-run prints what would change without writing the store (and never creates the database).",
					"Run \"diffwalk mark --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	case "clear", "prune":
		title := "diffwalk mark clear — drop every stored mark of the scope"
		usage := []string{"diffwalk mark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]"}
		note := "clear drops every stored mark of the scope (including stale marks of files no longer in the change list)."
		if sub == "prune" {
			title = "diffwalk mark prune — drop only the scope's stale marks"
			usage = []string{"diffwalk mark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]"}
			note = "prune drops only the scope's stale marks (fingerprint changed or path left the change list, the same set as list --stale) and keeps still-valid marks; text rows are \"<path>  pruned\" (\"<path>  would be pruned\" with --dry-run), no stale marks print \"no files\", and --json outputs {action:\"pruned\", scope, paths, count} (with dryRun when previewing)."
		}
		return usageDoc{
			Title: title,
			Usage: usage,
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--dry-run", "print what would change, write nothing (never creates the database)"),
					usageDef("--json", "print the result object (plus dryRun when previewing)"),
					usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
					usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
					usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					note+" --scope is not supported (exit 2): the scope is derived from the work tree. --dry-run writes nothing and never creates the database.",
					"Run \"diffwalk mark --help\" for every subcommand's summary and shared options.",
					"Every subcommand accepts -h/--help (and -?) and prints its own help on stdout (exit 0).",
				)},
			},
		}
	}
	return markDoc()
}

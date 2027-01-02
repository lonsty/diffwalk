package main

import "io"

// This file holds the structured help documents for the comment CLI: one
// group overview (diffwalk comment --help) and one document per subcommand
// (diffwalk comment <sub> --help, also reachable as diffwalk help comment
// <sub>). Each document is rendered through usageDoc/render and wrapped to
// the output width by formatUsage, the same pipeline as the top-level help.

// commentSubOrder is the order the group overview lists the subcommands in.
// commentSubOrder is the order the group overview lists the subcommands in.
var commentSubOrder = []string{
	"list", "export", "summary", "scopes", "review", "show",
	"reply", "edit", "add", "move", "resolve", "reopen", "delete",
	"sessions", "send",
}

// commentSubSummaries are the one-line COMMANDS rows of the group overview.
var commentSubSummaries = map[string]string{
	"list":     "list review comments of the current range",
	"export":   "export comments as Markdown, JSON or raw diff",
	"summary":  "per-path counts, optionally grouped by directory or author",
	"scopes":   "list stored scope keys; prune empty scopes",
	"review":   "read-only combined panel of files, comments, marks and bookmarks",
	"show":     "show one or more comments by id",
	"reply":    "append a reply to a thread (single id or --stdin batch)",
	"edit":     "edit the root message or a reply in place",
	"add":      "add a comment on a changed line of the current range",
	"move":     "reattach a comment to another line of the current range",
	"resolve":  "mark comments resolved by id or --all",
	"reopen":   "mark comments open by id or --all",
	"delete":   "delete comments, a reply message, or --all matches",
	"sessions": "list running Claude Code sessions",
	"send":     "send the open-comment export to a running session",
}

// commentSubNames lists the accepted comment subcommand names (including
// help) for unknown-subcommand suggestions, derived from commentSubOrder so
// the two cannot drift.
var commentSubNames = append(append([]string{}, commentSubOrder...), "help")

// commentScopesHelp lists the common range-selection flags shared by the
// read and filter commands.
func commentScopeDefs() []string {
	return []string{
		usageDef("--scope KEY", "use an explicit stored scope instead of deriving the range from the work tree"),
		usageDef("--base REF", "base ref of the derived range (default: auto-detected or DIFFWALK_BASE)"),
		usageDef("--head REF", "head ref of the derived range (default: the working tree)"),
		usageDef("--compare MODE", "two-dot (default) or three-dot (compare from the merge-base)"),
	}
}

// commentRangeDefs lists the --base/--head/--compare flags without --scope.
func commentRangeDefs() []string {
	return commentScopeDefs()[1:]
}

// commentFilterDefs lists the filter flags shared by list/export/summary/
// review and the --all batch writes.
func commentFilterDefs() []string {
	return []string{
		usageDef("--status S", "keep open, resolved, outdated or unresolved (open+outdated) comments; repeatable or comma-separated"),
		usageDef("--path PATTERN", "keep a path prefix or gitignore-style glob (* ? [...] within a segment, ** across); repeatable"),
		usageDef("--author NAME", "keep comments whose root author matches (case-insensitive); one name per flag"),
		usageDef("--text SUBSTR", "keep threads whose root or reply body contains SUBSTR; include terms OR together, !term excludes, AND across groups"),
		usageDef("--since TIME", "keep comments created at or after TIME (RFC3339, date, relative 30m/2h/7d/1w, or now)"),
		usageDef("--until TIME", "keep comments created at or before TIME (a bare date means the end of that day)"),
	}
}

// commentGroupDoc is the group overview behind "diffwalk comment --help" and
// "diffwalk help comment".
func commentGroupDoc() usageDoc {
	usage := []string{
		"diffwalk comment list [options]",
		"diffwalk comment export [--diff] [--out FILE] [options]",
		"diffwalk comment summary [--by-dir [--depth N]|--by-author] [--stale] [options]",
		"diffwalk comment scopes [--empty] [--prune [KEY]...] [options]",
		"diffwalk comment review [--markdown [--out FILE]] [--check] [options]",
		"diffwalk comment show <id>... [options]",
		"diffwalk comment reply <id> --as NAME --message TEXT|- [--resolve|--reopen]",
		"diffwalk comment reply --stdin --as NAME [--resolve|--reopen]",
		"diffwalk comment edit <id> [--seq N] --as NAME --message TEXT|-",
		"diffwalk comment edit --stdin --as NAME",
		"diffwalk comment add --path PATH (--new N | --old N) --as NAME --message TEXT|-",
		"diffwalk comment add --stdin [--message TEXT] --as NAME",
		"diffwalk comment move <id> --path PATH (--new N | --old N) --as NAME",
		"diffwalk comment move --stdin --as NAME",
		"diffwalk comment resolve <id>... | --all | --stdin --as NAME",
		"diffwalk comment reopen <id>... | --all | --stdin --as NAME",
		"diffwalk comment delete <id>... | <id> --seq N | --all | --stdin --as NAME",
		"diffwalk comment sessions [--match QUERY]",
		"diffwalk comment send --to SESSION [options]",
	}
	commands := make([]string, 0, len(commentSubOrder))
	for _, sub := range commentSubOrder {
		commands = append(commands, usageCommand(sub, commentSubSummaries[sub]))
	}
	opts := append(commentFilterDefs(), commentScopeDefs()...)
	opts = append(opts,
		usageDef("--json", "print one JSON value (an object or array of comment objects)"),
		usageDef("--jsonl", "print one compact JSON object per line; mutually exclusive with --json"),
		usageDef("--limit N", "keep at most N rows (positive integer)"),
		usageDef("--offset N", "skip the first N rows (non-negative integer)"),
		usageDef("--reverse", "flip the final row order"),
		usageDef("--dry-run", "validate and preview a write without changing the store"),
		usageDef("--as NAME", "actor recorded by write commands (agents pass e.g. --as Claude)"),
		usageDef("--stdin", "read JSONL rows from standard input (batch writes)"),
	)
	write := usageNotes(
		"Write commands (reply, edit, add, move, resolve, reopen, delete, scopes --prune) require --as NAME (send takes no --as). Explicitly empty flag values (for example --scope= or --as \"\") are usage errors (exit code 2). --dry-run runs every check with the store opened read-only and writes nothing; text prints what would change, --json prints the simulated or current objects. --stdin reads JSONL rows from standard input in one transaction: every row is validated first, a bad row or duplicate id exits 2, an unknown or foreign id exits 1 naming the input line, and the whole batch rolls back.",
	)
	readonly := usageNotes(
		"Read-only subcommands (list, export, summary, scopes without --prune, review, sessions) and every --dry-run preview open the store read-only: a missing database reads as empty and is never created, a checkpointed database leaves no -wal/-shm sidecar files, and a corrupt store exits 1 (write commands create the database on first use).",
		"Without --scope, list/export/summary/review derive the current scope from the work tree the same way the TUI does (show uses an explicit --scope when one is given). Every comment subcommand accepts -h/--help and prints that subcommand's own usage on stdout (exit 0).",
	)
	return usageDoc{
		Title: "diffwalk comment — add, inspect, resolve and export review comments",
		Usage: usage,
		Sections: []usageSection{
			{Heading: "COMMANDS", Lines: commands},
			{Heading: "OPTIONS", Lines: opts},
			{Heading: "WRITE COMMANDS", Lines: write},
			{Heading: "READ-ONLY", Lines: readonly},
		},
	}
}

// commentSubDoc returns the structured help of one comment subcommand.
func commentSubDoc(sub string) usageDoc {
	switch sub {
	case "list":
		return usageDoc{
			Title: "diffwalk comment list — list review comments",
			Usage: []string{"diffwalk comment list [--json|--jsonl|--count [--json]] [--sort KEY] [--reverse] [--limit N] [--offset N] [--status S]... [--path PATTERN]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: append([]string{
					usageDef("--json", "print a JSON array of full comment objects (same shape as show --json)"),
					usageDef("--jsonl", "print one compact comment object per line in the same filtered/sorted order"),
					usageDef("--count", "print only the number of matching comments (<N> comments, singular comment); --count --json prints {total, open, resolved, outdated, outdatedKnown} for the filtered/paged entries"),
					usageDef("--sort KEY", "order by path (default), line, created, updated, status (open, outdated, resolved), replies (message count descending), author (root author, case-insensitive, blank as unknown), unresolved (open and outdated before resolved), open or outdated; open/outdated need a derived scope"),
					usageDef("--reverse", "flip the final order"),
					usageDef("--limit N", "keep at most N rows (applies to text, --json, --jsonl and --count)"),
					usageDef("--offset N", "skip the first N rows"),
				}, append(commentFilterDefs(), commentScopeDefs()...)...)},
				{Heading: "NOTES", Lines: usageNotes(
					"--jsonl cannot be combined with --json or --count (exit 2). list always prints one comment per text row; --count prints only the count of the filtered/paged entries.",
				)},
			},
		}
	case "export":
		return usageDoc{
			Title: "diffwalk comment export — export comments as Markdown, JSON or raw diff",
			Usage: []string{"diffwalk comment export [--json|--jsonl|--diff] [--include-resolved] [--exclude-outdated] [--include-patch] [--out FILE] [--status S]... [--path PATTERN]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: append([]string{
					usageDef("--json", "print a structured object whose text field matches the Markdown"),
					usageDef("--jsonl", "print one selected comment object per line in the same order and shape as the --json comments array (empty selection prints nothing)"),
					usageDef("--diff", "print the raw unified diff of every changed file with each comment appended after its anchor line as \"  >> comment <id> [<status>] <author>: <body>\" (comments with no matching hunk line are appended after the file diff); cannot be combined with --json, --include-patch or --out, and an explicit --scope cannot produce the diff (exit 1)"),
					usageDef("--include-resolved", "also include resolved threads in the default set and Markdown body (with --status it only affects rendering, the class filter stays; never includes outdated comments)"),
					usageDef("--exclude-outdated", "drop outdated comments from the selection when --status would include them; cannot be combined with --status outdated and needs a derived scope like --status"),
					usageDef("--include-patch", "append the unified diff hunk around each comment's anchor line as a fenced diff block (truncated to 60 lines; a comment in no hunk shows the file's first up to 3 hunks) and add a \"patch\" field to each --json comment"),
					usageDef("--out FILE", "write the export text to FILE atomically (--out - streams the same text to stdout without the confirmation line)"),
				}, append(commentFilterDefs(), commentScopeDefs()...)...)},
				{Heading: "NOTES", Lines: usageNotes(
					"export prints the same compact Markdown the TUI copies with y, keeping the fixed path-grouped order. Without --status it exports open comments (not outdated). A resolved-only export without --include-resolved has a header and no bodies and says so on standard error. A comment whose file has no diff in the derived range is exported without a block, and an explicit --scope warns that the diff context is unavailable.",
					"--jsonl cannot be combined with --json, --diff or --out (exit 2).",
				)},
			},
		}
	case "summary":
		return usageDoc{
			Title: "diffwalk comment summary — per-path counts, optionally grouped by directory or author",
			Usage: []string{"diffwalk comment summary [--json|--jsonl] [--by-dir [--depth N]|--by-author] [--stale] [--sort KEY] [--reverse] [--limit N] [--offset N] [--status S]... [--path PATTERN]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: append([]string{
					usageDef("--json", "print one object with overall counts and per-path (or per-directory/per-author) rows"),
					usageDef("--jsonl", "print one path counts line (path/total/open/resolved/outdated) per path"),
					usageDef("--by-dir [--depth N]", "aggregate the rows by directory using the stats --by-dir key rule, replacing the per-path lines with per-directory lines and adding byDir/depth/dirs to --json; --depth needs --by-dir and defaults to 1"),
					usageDef("--by-author", "group by root-message author (empty author: unknown); mutually exclusive with --by-dir and --sort updated"),
					usageDef("--stale", "count only outdated comments (counts and rows mirror --status outdated; combinable with --by-dir [--depth N], filters, sorting except --sort author, and paging; --json adds \"stale\": true; rejected with --by-author and exits 1 when outdated state is unknown)"),
					usageDef("--sort KEY", "order path lines (or dir/author lines) by path (default), total, open, resolved, outdated, unresolved (counts descending), author (smallest root author) or updated (latest comment)"),
					usageDef("--reverse", "flip the final order"),
					usageDef("--limit N", "page the grouped lines while total and the other counts stay full"),
					usageDef("--offset N", "skip the first N grouped lines"),
				}, append(commentFilterDefs(), commentScopeDefs()...)...)},
				{Heading: "NOTES", Lines: usageNotes(
					"summary prints the scope overall counts (total/open/resolved/outdated) and per-path counts, optionally narrowed by --status/--path/--author/--text like list. --json echoes limit/offset when given; --jsonl lines do not carry them. summary changes no comments, scopes or marks (only scopes --prune deletes).",
				)},
			},
		}
	case "scopes":
		return usageDoc{
			Title: "diffwalk comment scopes — list stored scope keys; prune empty scopes",
			Usage: []string{"diffwalk comment scopes [--json|--jsonl] [--empty] [--match QUERY] [--sort updated|comments|bookmarks|key] [--reverse] [--limit N] [--offset N] [--prune [KEY]... [--dry-run] --as NAME]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--json", "print a JSON array of scope objects {key, mode, kind, base, comments, bookmarks, marks, updatedAt}"),
					usageDef("--jsonl", "print one compact scope object per line in the same order and shape as --json (nothing when none; cannot be combined with --json or --prune)"),
					usageDef("--empty", "narrow the list to scopes with no comments or bookmarks"),
					usageDef("--match QUERY", "keep only scopes whose key, kind or mode contains every space-separated term (case-insensitive); !term excludes; with --prune it limits the candidates (named keys outside the match are treated as not found)"),
					usageDef("--sort KEY", "order by updated (default), comments or bookmarks descending, or key ascending"),
					usageDef("--reverse", "flip the final order (both apply to text, --json and --jsonl and are rejected with --prune)"),
					usageDef("--limit N", "page the listed scopes (with --prune this option is rejected); an empty page says no scopes on this page"),
					usageDef("--offset N", "skip the first N scopes"),
					usageDef("--prune [KEY]...", "remove empty scopes, optionally only the named scope keys; a key that still has comments or bookmarks rejects the whole batch with exit code 2"),
					usageDef("--dry-run", "preview the prune selection without deleting (opens the store read-only)"),
					usageDef("--as NAME", "actor recorded by --prune (required with --prune)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"scopes lists stored scope keys for this repository (discover --scope values). The store is opened read-only unless --prune is given. With --prune, --jsonl, --sort, --reverse, --limit and --offset are rejected (exit code 2); --as is required and --dry-run only applies with --prune.",
				)},
			},
		}
	case "review":
		return usageDoc{
			Title: "diffwalk comment review — read-only combined review panel",
			Usage: []string{"diffwalk comment review [--json|--jsonl|--markdown [--out FILE]] [--check] [--sort KEY] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--status S]... [--path PATTERN]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: append([]string{
					usageDef("--json", "print the review report as one object (header scope/base/head/compare, comment counts, mark counts, baseline, bookmarks {total, files, stale}, files rows, optional check)"),
					usageDef("--jsonl", "print a type \"header\" line, one type \"file\" line per changed file and (with --check) a trailing type \"check\" line"),
					usageDef("--markdown", "print a Markdown report instead (title + header list, a ## Files checklist and a ## Comments section with the filtered threads); cannot be combined with --json"),
					usageDef("--out FILE", "with --markdown, write the report atomically to FILE and print \"exported review to <path>\" (--out - streams the report to stdout without the confirmation line)"),
					usageDef("--check", "exit 0 only when every changed file is reviewed and no open or outdated comment remains (after filters, including threads on files no longer in the change list; stale bookmarks also fail the gate), otherwise exit 1; text appends \"check   : ok\" or \"check   : pending (N unreviewed, M open, K outdated[, S stale bookmarks])\" after the file rows and --json adds a \"check\": {ok, unreviewed, open, outdated, staleBookmarks} object"),
					usageDef("--sort KEY", "order the file rows by path, size, added, deleted, status, low, reviewed, unreviewed, comments, open, outdated, unresolved or bookmarks (counts descending, status ascending, low/reviewed/unreviewed first, ties by path; the Comments section keeps its path/line order)"),
					usageDef("--reverse", "flip the final file-row order"),
					usageDef("--limit N", "page the file rows (text, --json/--jsonl files and the Markdown ## Files checklist; counts, --check and ## Comments stay full)"),
					usageDef("--offset N", "skip the first N file rows"),
					usageDef("--ignore-whitespace", "hide files whose changes are whitespace-only (git -w); file rows, mark counts, the Markdown Files checklist and Comments section follow visible files, while outdated state stays derived from the full change set and --check still counts unresolved comments on hidden files as pending; --json/--jsonl header add \"ignoreWhitespace\": true when active"),
					usageDef("--no-ignore-whitespace", "force the full change set, overriding the DIFFWALK_WHITESPACE default"),
				}, append(commentFilterDefs(), commentRangeDefs()...)...)},
				{Heading: "NOTES", Lines: usageNotes(
					"review prints a read-only combined panel of the current range derived from the work tree: scope/base/head/compare, comment counts, review-mark counts, the recorded review baseline (baseline: <short>, or (none) when the scope has no stored baseline; --json and the --jsonl header add an optional baseline field), the scope's bookmarks (text adds a \"bookmarks: N (M files, K stale)\" summary line and \"bookmarks: N\" on each file row; --json/--jsonl header carry \"bookmarks\": {total, files, stale} and each file entry carries its \"bookmarks\" count; --markdown adds the summary line and a \"N bookmarks\" suffix on files that have any) and one row per changed file with its reviewed state and (filtered) comment counts.",
					"The filters apply to the comment counts only, the store is opened read-only and never created, and --scope is rejected. --ignore-whitespace / --no-ignore-whitespace are mutually exclusive. --out needs --markdown.",
				)},
			},
		}
	case "show":
		return usageDoc{
			Title: "diffwalk comment show — show one or more comments by id",
			Usage: []string{"diffwalk comment show <id>... [--json|--jsonl] [--scope KEY] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: append([]string{
					usageDef("--json", "print one comment object; several ids become an array in input order"),
					usageDef("--jsonl", "print one compact comment object per id in input order (a single id is still one line); cannot be combined with --json"),
				}, commentScopeDefs()...)},
				{Heading: "NOTES", Lines: usageNotes(
					"show accepts one or more comment ids (space or comma separated); one id prints one comment, several print each in input order. Explicit ids must exist in the store; a missing id exits 1.",
				)},
			},
		}
	case "reply":
		return usageDoc{
			Title: "diffwalk comment reply — append a reply to a thread",
			Usage: []string{
				"diffwalk comment reply <id> --as NAME --message TEXT|- [--resolve|--reopen] [--dry-run] [--json]",
				"diffwalk comment reply --stdin --as NAME [--resolve|--reopen] [--dry-run] [--json]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--as NAME", "actor recorded as the reply author (required)"),
					usageDef("--message TEXT", "reply body; --message - reads the body from standard input (single-id mode only)"),
					usageDef("--stdin", "read JSONL rows {\"id\",\"message\"} from standard input (blank lines skipped; id and non-empty message required; the same id may appear on several rows and each row appends the next reply); rejects positional ids and --message (exit 2)"),
					usageDef("--resolve", "mark the thread resolved after replying (applies to the whole batch)"),
					usageDef("--reopen", "mark the thread open after replying (applies to the whole batch)"),
					usageDef("--dry-run", "run every check with the store opened read-only and write nothing; text prints \"<id> would reply (message N, open|resolved)\" per row and --json prints the simulated object or array"),
					usageDef("--json", "print the updated comment object (same shape as show --json); the --stdin batch variant prints an array of those objects"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"reply appends a message to the thread without replacing the root message. --resolve and --reopen still apply to the whole batch. Every row is validated before writing and the replies are appended in one transaction: a bad row exits 2, an unknown or foreign id exits 1 naming the input line and rolls the whole batch back. Text prints one \"replied to <id> (message N, open|resolved)\" line per reply; --json prints an array of comment objects (outdated derived from the current work tree).",
				)},
			},
		}
	case "edit":
		return usageDoc{
			Title: "diffwalk comment edit — edit a root message or reply in place",
			Usage: []string{
				"diffwalk comment edit <id> [--seq N] --as NAME --message TEXT|- [--dry-run] [--json]",
				"diffwalk comment edit --stdin --as NAME [--dry-run] [--json]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--as NAME", "actor recorded as the message author (required)"),
					usageDef("--message TEXT", "new message body; --message - reads the body from standard input (single-id mode only)"),
					usageDef("--seq N", "edit message N (1 = root, the default; N >= 2 = reply), keeping the other messages and authors"),
					usageDef("--stdin", "read JSONL rows {\"id\",\"seq\",\"message\"} from standard input (seq omitted defaults to 1; a null, non-integer or non-positive seq is rejected; each (id, seq) may appear once); rejects positional ids, --message and --seq (exit 2)"),
					usageDef("--dry-run", "run every check with the store opened read-only and write nothing; text prints \"<id> would be edited (message N, open|resolved)\" per row and --json prints the simulated object or array"),
					usageDef("--json", "print the updated comment object (same shape as show --json); the --stdin batch variant prints an array"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"edit replaces the message text in place; the comment id, replies and resolved state stay. Every row is validated before writing and the edits are applied in one transaction: a bad row or duplicate edit exits 2, an unknown comment or message seq exits 1 naming the input line and rolls the whole batch back. Text prints one \"edited <id> (message N, open|resolved)\" line per edit; --json prints an array of comment objects.",
				)},
			},
		}
	case "add":
		return usageDoc{
			Title: "diffwalk comment add — add a comment on a changed line",
			Usage: []string{
				"diffwalk comment add --path PATH (--new N | --old N) --as NAME --message TEXT|- [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
				"diffwalk comment add --stdin [--message TEXT] --as NAME [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--path PATH", "changed file of the derived range (single-id mode)"),
					usageDef("--new N", "anchor on new-side line N of the file's raw diff; mutually exclusive with --old"),
					usageDef("--old N", "anchor on old-side line N (deletions); mutually exclusive with --new"),
					usageDef("--as NAME", "actor recorded as the comment author (required)"),
					usageDef("--message TEXT", "comment body; --message - reads it from standard input; with --stdin a missing row message falls back to --message"),
					usageDef("--stdin", "read JSONL rows {\"path\",\"new\"|\"old\",\"message\"} from standard input (blank lines skipped; --message - and --path/--new/--old are rejected with --stdin)"),
					usageDef("--dry-run", "run every check (actor, target line, duplicate anchor, anchor conflict) with the store opened read-only and create nothing; text prints \"would add (<path> <loc>, open)\" per comment and --json prints a preview comment object (empty id/timestamps, resolved false)"),
					usageDef("--json", "print the created comment object (or an array for --stdin)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"add creates a new inline thread on a line of the current range's diff: --path must be a changed file and --new N (new side) or --old N (old side) a line in its raw diff (context lines, additions and deletions included); the quote and blob come from that line, and a line that already carries a comment (active or outdated) is rejected naming the existing id. It needs the range derived from the work tree, so --scope is not accepted (use --base/--head instead). --stdin validates every row before writing and creates the batch atomically: a bad row, duplicate anchor, conflict or write failure leaves no partial comments (exit 2 for input errors, 1 for path/conflict errors, naming the input line); text prints one \"added <id> ...\" line per comment, --json prints an array.",
				)},
			},
		}
	case "move":
		return usageDoc{
			Title: "diffwalk comment move — reattach a comment to another line",
			Usage: []string{
				"diffwalk comment move <id> --path PATH (--new N | --old N) --as NAME [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
				"diffwalk comment move --stdin --as NAME [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--path PATH", "target file (may differ from the comment's file; must be a changed file of the range)"),
					usageDef("--new N", "target new-side line N; mutually exclusive with --old"),
					usageDef("--old N", "target old-side line N; mutually exclusive with --new"),
					usageDef("--as NAME", "actor recorded on the move (required)"),
					usageDef("--stdin", "read JSONL rows {\"id\",\"path\",\"new\"|\"old\"} from standard input (blank lines skipped; comment ids, --path/--new/--old/--scope are rejected with --stdin, exit 2)"),
					usageDef("--dry-run", "run every check (actor, comment/scope, target line, anchor conflict) with the store opened read-only and leave the anchor put; text prints \"would move <id> ...\" per comment and --json prints the original comment or an array"),
					usageDef("--json", "print the moved comment object (or an array for --stdin)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"move reattaches an existing comment in the current range to a target line with the same --path/--new/--old rules, refreshing its quote and blob while keeping its id, messages and resolved state; the comment must belong to the derived scope, and a target line already carrying another comment is rejected. --stdin validates every row before writing (unknown id, wrong scope, duplicate id, duplicate target anchor or conflict aborts the whole batch) and applies all anchor updates in one transaction; input errors exit 2 and id/scope/conflict errors exit 1 naming the input line; text prints one \"moved <id> ...\" line per comment, --json prints an array.",
				)},
			},
		}
	case "resolve", "reopen":
		verb := "resolve"
		past := "resolved"
		if sub == "reopen" {
			verb = "reopen"
			past = "reopened"
		}
		return usageDoc{
			Title: "diffwalk comment " + verb + " — mark comments " + past + " by id or --all",
			Usage: []string{
				"diffwalk comment " + verb + " <id>... [--dry-run] [--json] --as NAME",
				"diffwalk comment " + verb + " --all [--path PATTERN]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE] --as NAME",
				"diffwalk comment " + verb + " --stdin --as NAME [--dry-run] [--json]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--all", "act on every matching comment in the evaluated scope (needs a derivable scope so outdated state is known; mutually exclusive with explicit ids and --stdin)"),
					usageDef("--path PATTERN", "with --all, keep comments matching the path prefix or glob; repeatable"),
					usageDef("--author NAME", "with --all, keep comments whose root author matches; repeatable"),
					usageDef("--text SUBSTR", "with --all, keep threads whose body contains SUBSTR (repeatable; !term excludes)"),
					usageDef("--since TIME", "with --all, keep comments created at or after TIME"),
					usageDef("--until TIME", "with --all, keep comments created at or before TIME"),
					usageDef("--stdin", "read JSONL rows {\"id\"} (apply the subcommand action) or {\"id\",\"resolve\":true|false} (per-row override) from standard input in one transaction"),
					usageDef("--dry-run", "preview the same selection without writing anything: text says \"<id> would be "+past+" by <actor>\", explicit ids are still checked for existence (a missing id exits 1 and names it), --json adds \"dryRun\": true"),
					usageDef("--json", "print {action, scope, ids, count} (scope is the common scope of the ids when they all share one; with --stdin an array of comment objects)"),
					usageDef("--as NAME", "actor recorded on the write (required)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					verb + " takes one or more comment ids (space or comma separated) and applies them in a single transaction: a missing id rolls back the whole batch and exits 1. --all " + verb + "s every " + map[string]string{"resolve": "open", "reopen": "resolved non-outdated"}[sub] + " comment in the evaluated scope and prints \"no " + map[string]string{"resolve": "open", "reopen": "resolved"}[sub] + " comments\" when nothing matches. Explicit-id mode rejects scope flags (--scope/--base/--head/--compare/--path/--author/--text) with exit code 2, and a missing id is named in the error. --stdin rows are validated first (id required, resolve a boolean when present, unique ids, no unknown fields, empty input exits 2) and a missing or foreign id rolls the whole batch back; text prints one \"<id> " + past + " by <as>\" line per row and --json prints an array of comment objects.",
				)},
			},
		}
	case "delete":
		return usageDoc{
			Title: "diffwalk comment delete — delete comments, a reply message or --all matches",
			Usage: []string{
				"diffwalk comment delete <id>... [--dry-run] [--json] --as NAME",
				"diffwalk comment delete <id> --seq N [--dry-run] [--json] --as NAME",
				"diffwalk comment delete --all [--status S]... [--path PATTERN]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE] --as NAME",
				"diffwalk comment delete --stdin --as NAME [--dry-run] [--json]",
			},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--seq N", "delete reply message N (N >= 2) keeping the root message, the other replies and the resolved state; remaining messages keep their seq"),
					usageDef("--all", "delete every matching comment in the derived scope (mutually exclusive with explicit ids and --stdin)"),
					usageDef("--status S", "with --all, keep open, resolved, outdated or unresolved (open+outdated) comments; repeatable or comma-separated"),
					usageDef("--path PATTERN", "with --all, keep comments matching the path prefix or glob; repeatable"),
					usageDef("--author NAME", "with --all, keep comments whose root author matches; repeatable"),
					usageDef("--text SUBSTR", "with --all, keep threads whose body contains SUBSTR (repeatable; !term excludes)"),
					usageDef("--since TIME", "with --all, keep comments created at or after TIME"),
					usageDef("--until TIME", "with --all, keep comments created at or before TIME"),
					usageDef("--stdin", "read JSONL rows {\"id\"} (delete the thread) or {\"id\",\"seq\"} (delete reply message seq >= 2) from standard input in one transaction"),
					usageDef("--dry-run", "preview without deleting: single <id> --seq N prints \"<id> message N would be deleted by <as> (<K> messages)\" and --json prints the comment without that message; --all prints what would be deleted; --stdin simulates the rows in input order without deleting"),
					usageDef("--json", "print {action, scope, ids, count} for --all or explicit ids; --seq N prints the comment without the message; --stdin prints an array of current comment objects"),
					usageDef("--as NAME", "actor recorded on the write (required)"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"delete takes one or more ids (space or comma separated) atomically; explicit-id mode rejects scope flags (--scope/--base/--head/--compare/--path/--author/--text) with exit code 2. delete --stdin reads JSONL rows {\"id\"} (delete the thread) or {\"id\",\"seq\"} (delete reply message seq >= 2) from standard input in one transaction: any bad row or missing id rolls the whole batch back and names the input line; text prints one \"deleted ...\" line per row and --json prints an array. --dry-run checks the comment and message exist with the store opened read-only and deletes nothing; text prints \"<id> message N would be deleted by <as> (<K> messages)\" or \"<id> would be deleted by <as>\" per row.",
				)},
			},
		}
	case "sessions":
		return usageDoc{
			Title: "diffwalk comment sessions — list running Claude Code sessions",
			Usage: []string{"diffwalk comment sessions [--json|--jsonl] [--match QUERY]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: []string{
					usageDef("--json", "print a JSON array of session objects {pid, sessionId, name, cwd, status, sendable}"),
					usageDef("--jsonl", "print one compact session object per line in the same order (empty output when none; cannot be combined with --json)"),
					usageDef("--match QUERY", "filter by name, directory or session id, space-separated terms all matching and a !term excluding sessions carrying it"),
				}},
				{Heading: "NOTES", Lines: usageNotes(
					"sessions lists running Claude Code sessions (same discovery as the TUI Y picker). Text rows quote a display name or working directory containing whitespace; --json keeps the raw values. Each text line shows the display name, session id, status and ~-shortened working directory, with (not sendable) when no auth key is published (no running Claude sessions when none).",
				)},
			},
		}
	case "send":
		return usageDoc{
			Title: "diffwalk comment send — send the open-comment export to a running session",
			Usage: []string{"diffwalk comment send --to SESSION [--dry-run] [--json] [--status open]... [--path PATTERN]... [--author NAME]... [--text SUBSTR]... [--scope KEY] [--base REF] [--head REF] [--compare MODE]"},
			Sections: []usageSection{
				{Heading: "OPTIONS", Lines: append([]string{
					usageDef("--to SESSION", "target session: full session id, display name (case-insensitive), session id prefix or PID (no match or several matches exit 1 naming the candidates)"),
					usageDef("--dry-run", "resolve the target and text without writing or connecting"),
					usageDef("--json", "print action/session/sessionId/pid/copy/count (plus dryRun and an empty copy under --dry-run)"),
					usageDef("--status open", "send accepts only open"),
					usageDef("--path PATTERN", "keep a path prefix or glob; repeatable"),
					usageDef("--author NAME", "keep comments whose root author matches; repeatable"),
					usageDef("--text SUBSTR", "keep threads whose body contains SUBSTR (repeatable; !term excludes)"),
				}, commentScopeDefs()...)},
				{Heading: "NOTES", Lines: usageNotes(
					"send exports the same open-comment Markdown as export and delivers it to a running session: it writes .git/diffwalk/comments.md before sending, keeps the copy when the send fails, and speaks the same socket protocol and timeout as the TUI (it never starts a Claude process). With no open comments it exits 1 and sends nothing.",
				)},
			},
		}
	}
	return commentGroupDoc()
}

// commentSubText renders one comment subcommand help wrapped to the output
// width.
func commentSubText(sub string) string {
	return usageDocText(commentSubDoc(sub))
}

// commentSubTextFor renders and styles one comment subcommand help for w.
func commentSubTextFor(w io.Writer, sub string) string {
	return usageDocTextFor(w, commentSubDoc(sub))
}

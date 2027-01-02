package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/config"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

const commentUsage = `usage:
  diffwalk comment list [--json|--jsonl|--count [--json]] [--sort path|line|created|updated|status|replies|author|unresolved|open|outdated] [--reverse] [--limit N] [--offset N] [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment export [--json|--jsonl|--diff] [--include-resolved] [--exclude-outdated] [--include-patch] [--out FILE] [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment sessions [--json|--jsonl] [--match QUERY]
  diffwalk comment send --to SESSION [--dry-run] [--json] [--status open]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--scope KEY] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment scopes [--json|--jsonl] [--empty] [--match QUERY] [--sort updated|comments|bookmarks|key] [--reverse] [--limit N] [--offset N] [--prune [KEY]... [--dry-run] --as NAME]
  diffwalk comment summary [--json|--jsonl] [--by-dir [--depth N]|--by-author] [--stale [--by-dir [--depth N]]] [--sort path|total|open|resolved|outdated|unresolved|author|updated] [--reverse] [--limit N] [--offset N] [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--scope KEY] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment review [--json|--jsonl|--markdown [--out FILE]] [--check] [--sort path|size|added|deleted|status|low|reviewed|unreviewed|comments|open|outdated|unresolved|bookmarks] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment show <id>... [--json|--jsonl] [--scope KEY] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment reply <id> --as NAME --message TEXT|- [--resolve|--reopen] [--dry-run] [--json]
  diffwalk comment reply --stdin --as NAME [--resolve|--reopen] [--dry-run] [--json]
  diffwalk comment edit <id> [--seq N] --as NAME --message TEXT|- [--dry-run] [--json]
  diffwalk comment edit --stdin --as NAME [--dry-run] [--json]
  diffwalk comment add --path PATH (--new N | --old N) --as NAME --message TEXT|- [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment add --stdin [--message TEXT] --as NAME [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment move <id> --path PATH (--new N | --old N) --as NAME [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment move --stdin --as NAME [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk comment resolve <id>... [--all [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME]] [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE] --as NAME
  diffwalk comment resolve --stdin --as NAME [--dry-run] [--json]
  diffwalk comment reopen <id>... [--all [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME]] [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE] --as NAME
  diffwalk comment reopen --stdin --as NAME [--dry-run] [--json]
  diffwalk comment delete <id>... [--all [--status open|resolved|outdated|unresolved]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME]] [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE] --as NAME
  diffwalk comment delete <id> --seq N --as NAME [--dry-run] [--json]
  diffwalk comment delete --stdin --as NAME [--dry-run] [--json]

All write commands require --as NAME (agents pass e.g. --as Claude).
Explicitly empty flag values (for example --scope= or --as "") are usage
errors (exit code 2).
resolve/reopen take one or more ids (comma-separated too) atomically, or
--all [--path PATH]... [--author NAME]... [--text SUBSTR]... to act on every open/resolved comment in the scope
(--path, --author and --text apply only with --all). --dry-run previews the batch
(prints would-be changes) without modifying the database. resolve --stdin and
reopen --stdin read JSONL rows {"id"} (apply the subcommand's action) or
{"id","resolve":true|false} (per-row override) from standard input in one
transaction: a bad row, duplicate id, missing id or unknown field rejects or
rolls back the whole batch naming the input line; text prints one
"<id> resolved by <as>" / "<id> reopened by <as>" line per row and --json
prints an array of comment objects. --dry-run runs every row check with the
store opened read-only and changes nothing: text prints "<id> would be
resolved|would be reopened by <as>" per row and --json prints the array of
current comment objects.
--message - reads the message body from standard input (reply or edit).
reply --stdin reads JSONL rows {"id","message"} from standard input (blank
lines skipped; a row id and non-empty message are required; the same id may
appear on several rows and each row appends the next reply). --stdin rejects
positional ids and --message (exit 2); --resolve and --reopen still apply to
the whole batch. Every row is validated before writing and the replies are
appended in one transaction: a bad row exits 2, an unknown or foreign id
exits 1 naming the input line and rolls the whole batch back. Text prints one
"replied to <id> (message N, open|resolved)" line per reply; --json prints an
array of comment objects (outdated derived from the current work tree).
--dry-run (single or --stdin) runs every check with the store opened read-only
and writes nothing: text prints "<id> would reply (message N, open|resolved)"
per row (batch in input order, same id rows get ascending seqs) and --json
prints the simulated comment object or array (new message appended, --resolve/
--reopen applied, outdated as show --json).
edit replaces the root message of a comment in place (id, replies and resolved
state stay); --seq N edits message N (1 = root, N >= 2 = reply), keeping the other
messages and authors. reply and edit --json print the updated comment
object (same shape as show --json); the --stdin batch variants of reply and
edit print an array of those objects.
edit --stdin reads JSONL rows {"id","seq","message"} from standard input
(blank lines skipped; seq omitted defaults to 1, the root message; a null,
non-integer or non-positive seq is rejected; id and a non-empty message are
required; each (id, seq) may appear once). --stdin rejects
positional ids, --message and --seq (exit 2); every row is validated before
writing and the edits are applied in one transaction: a bad row or duplicate
edit exits 2, an unknown comment or message seq exits 1 naming the input line
and rolls the whole batch back. Text prints one "edited <id> (message N,
open|resolved)" line per edit; --json prints an array of comment objects.
--dry-run (single or --stdin) runs every check with the store opened read-only
and writes nothing: text prints "<id> would be edited (message N, open|resolved)"
per row (batch in input order) and --json prints the simulated comment object
or array (the target message body replaced, outdated as show --json).
add creates a new inline thread on a line of the current range's diff: --path
must be a changed file and --new N (new side) or --old N (old side) a line in
its raw diff (context lines, additions and deletions included); the quote and
blob come from that line, and a line that already carries a comment (active
or outdated) is rejected naming the existing id. It needs the range derived
from the work tree, so --scope is not accepted (use --base/--head instead).
add --dry-run (single or --stdin) runs every check (actor, target line,
duplicate anchor, anchor conflict) with the store opened read-only and creates
nothing: text prints "would add (<path> <loc>, open)" per comment (batch rows
in input order) and --json prints a preview comment object whose id/timestamps
are empty and resolved false.
add --stdin reads JSONL rows {"path","new"|"old","message"} from standard
input (blank lines skipped; a missing row message falls back to --message;
--message - and --path/--new/--old are rejected with --stdin), validates every
row before writing and creates the batch atomically: a bad row, duplicate
anchor, conflict or write failure leaves no partial comments (exit 2 for input
errors, 1 for path/conflict errors, naming the input line); text prints one
"added <id> ..." line per comment, --json prints an array.
move reattaches an existing comment in the current range to a target line
with the same --path/--new/--old rules (the path may differ from the
comment's file), refreshing its quote and blob while keeping its id, messages
and resolved state; the comment must belong to the derived scope, and a target
line already carrying another comment is rejected.
move --dry-run runs every check (actor, comment/scope, target line, anchor
conflict) without writing: the store is opened read-only and the anchor stays
put; text prints "would move <id> ..." per comment (batch in input order) and
--json prints the original comment or, for a batch, an array of comments.
move --stdin reads JSONL rows {"id","path","new"|"old"} from standard input
(blank lines skipped; comment ids are rejected as arguments and --path/--new/
--old/--scope are rejected with --stdin, exit 2), validates every row before writing
(unknown id, wrong scope, duplicate id, duplicate target anchor or conflict
aborts the whole batch), and applies all anchor updates in one transaction so
no partial moves are left; input errors exit 2 and id/scope/conflict errors
exit 1 naming the input line; text prints one "moved <id> ..." line per
comment, --json prints an array.
delete <id> --seq N deletes reply message N (N >= 2) keeping the root message,
the other replies and the resolved state; remaining messages keep their seq.
--dry-run checks the comment and message exist with the store opened
read-only and deletes nothing: text prints "<id> message N would be deleted
by <as> (<K> messages)" and --json prints the comment without that message.
delete takes one or more ids (space or comma separated) atomically, or
--all [--status ...] [--path ...] [--author ...] [--text ...] to delete every
matching comment in the derived scope; --dry-run previews without deleting,
and --json prints {action, scope, ids, count}. delete --stdin reads JSONL rows
{"id"} (delete the thread) or {"id","seq"} (delete reply message seq >= 2)
from standard input in one transaction: any bad row or missing id rolls the
whole batch back and names the input line; text prints one "deleted ..."
line per row and --json prints an array. --dry-run simulates the rows in
input order without deleting: text prints "<id> would be deleted by <as>" or
"<id> message N would be deleted by <as> (<K> messages)" per row and --json
prints the array of current comment objects (a message row omits that
message).
sessions lists running Claude Code sessions (same discovery as the TUI Y
picker; --match filters by name, directory or session id, space-separated terms
all matching and a !term excluding sessions carrying it; text rows quote a display name or working directory containing
whitespace, --json keeps the raw values; --jsonl prints one compact session
object per line in the same order, empty when none); send delivers the
open-comment export to one of them (--to matches a full session id, a
display name, a session id prefix or a PID), writes .git/diffwalk/comments.md
first and uses the same socket protocol as the TUI; --dry-run resolves the
target and text without writing or connecting;
scopes lists stored scope keys for this repository (discover --scope values);
--jsonl prints one compact scope object per line in the same order and shape
as --json (nothing when none; cannot be combined with --json or --prune);
--sort updated|comments|bookmarks|key orders by latest update (default), comment count, bookmark count
descending or scope key ascending, with --reverse flipping the final order
(both apply to text, --json and --jsonl and are rejected with --prune);
--match QUERY keeps only scopes whose key, kind or mode contains every
space-separated term (case-insensitive); a term written !term excludes
scopes whose fields contain it (a term of only ! characters stays a literal
term); with --prune
it limits the candidates (named keys outside the match are treated as not
found);
--empty narrows the list to scopes with no comments or bookmarks; --prune (with --as NAME)
removes empty scopes, optionally only the scope keys named as arguments, and
--dry-run previews the selection without deleting (a key that still has
comments or bookmarks rejects the whole batch with exit code 2);
summary prints the scope overall counts (total/open/resolved/outdated) and
per-path counts (optionally narrowed by --status/--path/--author/--text like list;
--by-dir [--depth N] aggregates the rows by directory using the stats
--by-dir key rule, replacing the per-path lines with per-directory lines and
adding byDir/depth/dirs to --json; --depth needs --by-dir, --by-dir cannot
combine with --sort updated); --stale counts only outdated comments (counts and
rows mirror --status outdated; combinable with --by-dir [--depth N], filters,
sorting (except --sort author) and paging; --json adds "stale": true; rejected
with --by-author and exits 1 when outdated state is unknown);
summary changes no comments, scopes or marks (only scopes --prune deletes).
Read-only subcommands (list, export, summary, show, scopes without --prune) and
all --dry-run previews (resolve/reopen/delete, add, move, reply, edit, scopes --prune, send) open the
store read-only: a missing database reads as empty and is never created, a
checkpointed database leaves no -wal/-shm sidecar files, and a corrupt store
exits 1 (write commands create the database on first use).
review prints a read-only combined panel of the current range derived from
the work tree: scope/base/head/compare, comment counts, review-mark counts,
the recorded review baseline (baseline: <short>, or (none) when the scope has
no stored baseline; --json and the --jsonl header add an optional baseline
field) and one row per changed file with its reviewed state and (filtered) comment
counts; the filters apply to the comment counts only, the store is opened
read-only and never created, and --scope is rejected. --markdown prints a
Markdown report instead (title + header list, a ## Files checklist and a
## Comments section with the filtered threads; --json cannot be combined with
it), and --markdown --out FILE writes that report atomically to FILE and
prints "exported review to <path>" (--out - streams the report to stdout
without the confirmation line). --check adds an exit-code gate: exit 0
only when every changed file is reviewed and no open or outdated comment
remains (after filters, including threads on files no longer in the change
list; resolved outdated threads still count until deleted or reattached),
otherwise exit 1; text appends "check   : ok" or
"check   : pending (N unreviewed, M open, K outdated[, S stale bookmarks])" after the file rows and
--json adds a "check": {ok, unreviewed, open, outdated, staleBookmarks} object. Stale
bookmarks (path left the change set or anchor left the file's diff, the same
rule as "diffwalk bookmark checks") also fail the gate. review also reports
the scope's bookmarks: text adds a "bookmarks: N (M files, K stale)" summary
line and "bookmarks: N" on each file row, --json/--jsonl header carry
"bookmarks": {total, files, stale} and each file entry carries its "bookmarks"
count, and --markdown adds the summary line and a "N bookmarks" suffix on
files that have any. --sort
path|size|added|deleted|status|low|reviewed|unreviewed|comments|open|outdated|unresolved|bookmarks orders the
file rows (size/added/deleted/comments/open/outdated/unresolved/bookmarks descending,
status ascending, low/reviewed/unreviewed putting matching files first, ties by path; unresolved is open+outdated; the
Comments section keeps its path/line order), --reverse flips the final
order, and --limit N / --offset N page the file rows (text, --json/--jsonl
files and the Markdown ## Files checklist; counts, --check and ## Comments
stay full).
--ignore-whitespace / --no-ignore-whitespace (mutually exclusive) hide files
whose changes are whitespace-only (git -w), or force the full change set,
overriding the DIFFWALK_WHITESPACE default: file rows, marks/files counts,
the Markdown Files checklist and Comments section follow the visible files,
outdated state is still derived from the full change set, --check still counts
unresolved open/outdated comments on hidden files as pending, and --json /
--jsonl header add "ignoreWhitespace": true when active.
Without --scope, list/export/summary/show derive the current scope from the
work tree the same way the TUI does. show accepts one or more comment ids
(space or comma separated); one id prints one comment, several print each in
input order (--json becomes an array; --jsonl prints one compact comment
object per id in input order, a single id as one line, and cannot be combined
with --json).
--status filters list/export/summary/review/delete to open, resolved, outdated or unresolved (open+outdated) comments
(repeatable or comma-separated); --path filters to a file or directory prefix
for plain values, or a gitignore-style glob when the value contains * ? or a
[...] character class (a [ with a closing ]) -- the mark/stats --path syntax:
* / ? / [...] within one segment, ** across segments, case-sensitive, one
whole pattern per flag for globs, repeatable or comma-separated for plain
values, union of values; a literal prefix match wins first and malformed
globs (trailing slash) exit 2; --since/--until filter by creation time
(window, see below); --author filters by root message author
(case-insensitive, repeatable; one name per --author flag so names containing
commas work; with resolve/reopen --all it narrows the batch); --text filters
by thread body (root message or reply, case-insensitive substring, repeatable,
one value per --text flag; include values match with OR, a value written
!term is an exclusion and drops threads whose body contains it, and include
and exclusion values combine with AND; a value of only ! characters stays a
literal term; also narrows resolve/reopen
--all); --since TIME/--until TIME keep only comments created inside that
window (RFC3339 like 2026-12-30T08:00:00Z, a UTC date like 2026-12-30 where
--until means the end of the day, a relative age like 30m/2h/7d/1w, or now);
they combine with the other filters (AND); list/export/summary accept them
directly, resolve/reopen/delete accept them only with --all and reject them
with explicit ids; --count prints only the number of matching comments, and
--count --json prints {total, open, resolved, outdated, outdatedKnown} for the
filtered/paged entries instead. list --sort orders
entries by path (default), line, created, updated, status (open, outdated,
resolved), replies (thread message count descending), author (root author,
case-insensitive, blank as unknown), unresolved (open and
outdated before resolved), open (open first) or outdated (outdated first),
and --reverse flips the final order; open/outdated need a derived scope like
status; list --limit N and --offset N
page the ordered result (offset skips the first N entries, limit keeps at most
N; both apply to text, --json, --jsonl and --count; invalid values exit 2);
summary --sort orders its path lines by path (default), total, open, resolved,
outdated, unresolved (open+outdated) (counts descending), author (smallest root author) or updated (latest comment), and --reverse flips
the final order; --limit N and --offset N page the path lines (with --by-dir
the dir lines, or with --by-author the author lines) while total and the other
counts stay full; --json echoes
limit/offset when given, --jsonl lines do not carry them. --by-author groups by root-message author (empty author: unknown, --by-dir
mutually exclusive, --sort updated rejected). scopes --limit N /
--offset N page the listed scopes (with --empty and sort applied; an empty
page says no scopes on this page); both are rejected with --prune. export keeps the
fixed path-grouped Markdown order. export prints the same
compact Markdown the TUI copies with y; without --status it exports open
comments (not outdated), --include-resolved also includes resolved threads in
the default set and Markdown body (with --status it only affects rendering,
the class filter stays); --exclude-outdated drops outdated comments from the
selection when --status would include them (--include-resolved never includes
outdated comments; cannot be combined with --status outdated, and needs a
derived scope like --status);
with --out FILE it writes the text to that file (--out - streams the same text to stdout without the confirmation line);
--json prints a structured object whose text field matches the Markdown. A
resolved-only export without --include-resolved has a header and no bodies
and says so on standard error. --diff prints the raw unified diff of every
changed file with each comment appended after its anchor line as
"  >> comment <id> [<status>] <author>: <body>" (comments with no matching
hunk line are appended after the file diff; same default set as the
Markdown export; --status/--include-resolved and the other filters apply) and
cannot be combined with --json, --include-patch or --out; an explicit --scope
cannot produce the diff (exit 1). --include-patch appends the unified diff hunk
around each comment's anchor line as a fenced diff code block after its messages
(truncated to 60 lines, with "... (truncated)" when cut; when the anchor is
in no hunk, the file's first up to 3 hunks are shown, followed by
"... (N more hunks)" if any were omitted) and adds a "patch" field to each
--json comment; a comment whose file has no diff in the derived range is
exported without a block, and an explicit --scope warns that the diff context
is unavailable.
--jsonl prints one compact JSON object per line: list emits one comment per
line in the same filtered/sorted order as --json, export emits one selected
comment object per line in the same order and shape as --json's comments array
(empty selection prints nothing), summary emits one path
counts line (path/total/open/resolved/outdated) per path, scopes emits one
scope object per line in the same order and shape as --json, show emits one
comment object per id in input order (a single id is still one line), and
review emits a type "header" line, one type "file" line per changed file and
(with --check) a trailing type "check" line; sessions emits one session
object per line; no matches print nothing beyond the review header. --jsonl
cannot be combined with --json (also for sessions), --markdown nor --count
for list, with --diff or --out for export, with --prune for scopes, and
exits 2.
Every subcommand accepts -h/--help and prints this usage on stdout (exit 0).
`

// commentCLI holds the injectable environment for testing.
type commentCLI struct {
	stdout io.Writer
	stderr io.Writer
	stdin  io.Reader
	dir    string // working directory used to discover the repository
}

func runCommentCLI(args []string) int {
	c := &commentCLI{stdout: os.Stdout, stderr: os.Stderr, stdin: os.Stdin}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageText(commentUsage))
		return 2
	}
	return c.run(args)
}

// ---------------------------------------------------------------------------
// JSON output shapes
// ---------------------------------------------------------------------------

type cliMessage struct {
	Seq       int    `json:"seq"`
	Author    string `json:"author"`
	Source    string `json:"source"`
	Body      string `json:"body"`
	CreatedAt string `json:"createdAt"`
}

type cliComment struct {
	ID              string       `json:"id"`
	Scope           string       `json:"scope"`
	Path            string       `json:"path"`
	Old             int          `json:"old"`
	New             int          `json:"new"`
	Quote           string       `json:"quote"`
	Blob            string       `json:"blob"`
	Resolved        bool         `json:"resolved"`
	ResolvedBy      string       `json:"resolvedBy"`
	ResolvedSource  string       `json:"resolvedSource"`
	ResolvedAt      string       `json:"resolvedAt"`
	Author          string       `json:"author"`
	Source          string       `json:"source"`
	CreatedAt       string       `json:"createdAt"`
	UpdatedAt       string       `json:"updatedAt"`
	Outdated        bool         `json:"outdated"`
	OutdatedUnknown bool         `json:"outdatedUnknown,omitempty"`
	Patch           string       `json:"patch,omitempty"`
	Messages        []cliMessage `json:"messages"`
}

type cliBulkResult struct {
	Action string   `json:"action"`
	Scope  string   `json:"scope"`
	IDs    []string `json:"ids"`
	Count  int      `json:"count"`
	DryRun bool     `json:"dryRun,omitempty"`
}

type cliExportResult struct {
	Repo     string       `json:"repo"`
	Scope    string       `json:"scope"`
	Base     string       `json:"base"`
	Head     string       `json:"head"`
	Compare  string       `json:"compare"`
	Comments []cliComment `json:"comments"`
	IDs      []string     `json:"ids"`
	Count    int          `json:"count"`
	Text     string       `json:"text"`
}

type cliScope struct {
	Key       string `json:"key"`
	Mode      string `json:"mode"`
	Kind      string `json:"kind"`
	Base      string `json:"base"`
	Comments  int    `json:"comments"`
	Bookmarks int    `json:"bookmarks"`
	Marks     int    `json:"marks"`
	UpdatedAt string `json:"updatedAt"`
}

type cliCounts struct {
	Total    int `json:"total"`
	Open     int `json:"open"`
	Resolved int `json:"resolved"`
	Outdated int `json:"outdated"`
}

type cliPathCounts struct {
	Path     string `json:"path"`
	Total    int    `json:"total"`
	Open     int    `json:"open"`
	Resolved int    `json:"resolved"`
	Outdated int    `json:"outdated"`
	// LatestUpdated is the latest UpdatedAt among the status-filtered
	// comments counted for this path; it feeds --sort updated and is not
	// part of the JSON output.
	LatestUpdated time.Time `json:"-"`
	// AuthorKey is the smallest root-author sort key among the row's counted
	// comments; it feeds --sort author and is not part of the JSON output.
	AuthorKey string `json:"-"`
}

type cliDirCounts struct {
	Dir      string `json:"dir"`
	Total    int    `json:"total"`
	Open     int    `json:"open"`
	Resolved int    `json:"resolved"`
	Outdated int    `json:"outdated"`
}

type cliAuthorCounts struct {
	Author   string `json:"author"`
	Total    int    `json:"total"`
	Open     int    `json:"open"`
	Resolved int    `json:"resolved"`
	Outdated int    `json:"outdated"`
}

// summaryAuthorKey is the by-author grouping key for a root author: trimmed,
// blank authors become "unknown"; the first spelling seen for a case variant
// is kept as the display name by the caller's aggregation.
func summaryAuthorKey(author string) string {
	a := strings.TrimSpace(author)
	if a == "" {
		return "unknown"
	}
	return a
}

// cliListCounts is the `comment list --count --json` object: totals of the
// filtered (and paged) entries split by their exclusive three-type state.
// OutdatedKnown is false when the scope cannot derive outdated state (any
// explicit --scope without work-tree derivation), in which case Outdated stays
// 0 and only open / resolved are counted.
type cliListCounts struct {
	Total         int  `json:"total"`
	Open          int  `json:"open"`
	Resolved      int  `json:"resolved"`
	Outdated      int  `json:"outdated"`
	OutdatedKnown bool `json:"outdatedKnown"`
}

type cliSummary struct {
	Repo          string             `json:"repo"`
	Scope         string             `json:"scope"`
	Base          string             `json:"base"`
	Head          string             `json:"head"`
	Compare       string             `json:"compare"`
	OutdatedKnown bool               `json:"outdatedKnown"`
	Counts        cliCounts          `json:"counts"`
	Paths         []cliPathCounts    `json:"paths"`
	ByDir         bool               `json:"byDir,omitempty"`
	Depth         int                `json:"depth,omitempty"`
	Dirs          *[]cliDirCounts    `json:"dirs,omitempty"`
	ByAuthor      bool               `json:"byAuthor,omitempty"`
	Stale         bool               `json:"stale,omitempty"`
	Authors       *[]cliAuthorCounts `json:"authors,omitempty"`
	Limit         *int               `json:"limit,omitempty"`
	Offset        *int               `json:"offset,omitempty"`
}

func timeStr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func timeVal(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func toCLIComment(c comment.Comment, scope string, outdated, outdatedUnknown bool) cliComment {
	out := cliComment{
		ID: c.ID, Scope: scope, Path: c.Path, Old: c.Old, New: c.New, Quote: c.Quote, Blob: c.Blob,
		Resolved: c.Resolved, ResolvedBy: c.ResolvedBy, ResolvedSource: string(c.ResolvedSource),
		ResolvedAt: timeStr(c.ResolvedAt), Author: c.Author, Source: string(c.Source),
		CreatedAt: timeVal(c.CreatedAt), UpdatedAt: timeVal(c.UpdatedAt),
		Outdated: outdated, OutdatedUnknown: outdatedUnknown,
	}
	out.Messages = make([]cliMessage, 0, len(c.Messages))
	for _, m := range c.Messages {
		out.Messages = append(out.Messages, cliMessage{
			Seq: m.Seq, Author: m.Author, Source: string(m.Source), Body: m.Body, CreatedAt: timeVal(m.CreatedAt),
		})
	}
	return out
}

// previewCLIComment builds the would-be comment object for add --dry-run: the
// anchor and root message CreateComment would store, with empty id, empty
// timestamps and resolved false (nothing is persisted).
func previewCLIComment(scope, path string, old, new int, quote, blob, body string, actor store.Actor) cliComment {
	return toCLIComment(comment.Comment{
		Path: path, Old: old, New: new, Quote: quote, Blob: blob,
		Author: actor.Name, Source: actor.Source,
		Messages: []comment.Message{{Seq: 1, Author: actor.Name, Source: actor.Source, Body: body}},
	}, scope, false, false)
}

// ---------------------------------------------------------------------------
// Scope resolution
// ---------------------------------------------------------------------------

type scopeSpec struct {
	repo    *git.Repository
	key     string
	mode    git.CompareMode
	kind    string
	base    string
	baseRev string  // base rev used for the derived identity
	baseRef git.Ref // resolved base ref (display label for export headers)
	head    git.Ref // resolved head ref (zero value = working tree)
	derived bool
}

// deriveScope computes the review scope from the repository's current refs
// using the same rules as the TUI startup path.
func deriveScope(repo *git.Repository, baseFlag, headFlag, compareFlag string) (scopeSpec, error) {
	cfg, cfgErr := config.Load()
	if cfgErr != nil {
		return scopeSpec{}, cfgErr
	}
	if compareFlag == "" {
		compareFlag = envOrConfig("DIFFWALK_COMPARE", cfg.Compare)
	}
	mode, err := git.ParseCompareMode(compareFlag)
	if err != nil {
		return scopeSpec{}, err
	}
	base := baseFlag
	if base == "" {
		base = envOrConfig("DIFFWALK_BASE", cfg.Base)
	}
	if base == "" {
		base = repo.AutoBase()
	}
	if base == "" {
		return scopeSpec{}, fmt.Errorf("cannot determine the base ref; pass --base")
	}
	baseRef, err := resolveRefArg(repo, base)
	if err != nil {
		return scopeSpec{}, fmt.Errorf("--base %q: %w", base, err)
	}
	var head git.Ref
	if headFlag != "" {
		head, err = resolveRefArg(repo, headFlag)
		if err != nil {
			return scopeSpec{}, fmt.Errorf("--head %q: %w", headFlag, err)
		}
	}
	headBranch := repo.HeadBranchName()
	key, mr := store.ReviewIdentity(repo, mode, baseRef, head, headBranch)
	kind := "range"
	if mr {
		kind = "mr"
	}
	baseCommit := store.BaselineCommit(repo, mode, baseRef, head)
	return scopeSpec{repo: repo, key: key, mode: mode, kind: kind, base: baseCommit, baseRev: baseRef.Rev(), baseRef: baseRef, head: head, derived: true}, nil
}

// scopeFromFlag builds a scopeSpec for an explicitly passed --scope key,
// backfilling mode, base commit and kind from the stored scope row when the
// key matches one. Outdated state stays unknown for such explicitly supplied
// scopes because their comparison refs are not known here.
func scopeFromFlag(repo *git.Repository, db *store.DB, sc string) scopeSpec {
	spec := scopeSpec{repo: repo, key: sc, derived: false}
	for _, si := range db.ListScopes() {
		if si.Key == sc {
			spec.mode, _ = git.ParseCompareMode(si.Mode)
			spec.base = si.BaseCommit
			spec.kind = si.Kind
		}
	}
	if strings.HasPrefix(sc, "3dot:") {
		spec.mode = git.CompareThreeDot
	}
	spec.baseRef, spec.head = scopeRefsFromKey(sc, spec.mode)
	return spec
}

// scopeRefsFromKey parses the display refs out of a stored scope key:
// "PREFIX branch...feature" is a branch-pair MR (base branch, head feature),
// "PREFIX baseCommit..headKey" is a range (base pinned commit, head branch or
// pinned short hash; "WT" means the working tree).
func scopeRefsFromKey(key string, mode git.CompareMode) (baseRef, head git.Ref) {
	k := key
	if mode == git.CompareThreeDot || strings.HasPrefix(k, "3dot:") {
		k = strings.TrimPrefix(k, "3dot:")
	}
	if i := strings.Index(k, "..."); i >= 0 {
		return git.Ref{Branch: k[:i]}, git.Ref{Branch: k[i+3:]}
	}
	if i := strings.Index(k, ".."); i >= 0 {
		b, h := k[:i], k[i+2:]
		baseRef = git.Ref{Branch: b}
		if isHexRef(b) {
			baseRef = git.Ref{Commit: b, Short: b[:min(8, len(b))]}
		}
		switch {
		case h == "WT" || h == "":
			head = git.Ref{}
		case isHexRef(h):
			head = git.Ref{Commit: h, Short: h[:min(8, len(h))]}
		default:
			head = git.Ref{Branch: h}
		}
	}
	return baseRef, head
}

func isHexRef(s string) bool {
	if len(s) < 7 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// resolveRefArg turns a CLI ref argument into a git.Ref matching what the
// TUI picker produces: a branch name (or a branch-like ref) becomes a branch
// ref, while a commit hash or other revision becomes a pinned commit ref. The
// argument must resolve to a commit.
func resolveRefArg(repo *git.Repository, arg string) (git.Ref, error) {
	commit, err := repo.Out("rev-parse", "--verify", arg+"^{commit}")
	if err != nil || commit == "" {
		return git.Ref{}, fmt.Errorf("cannot resolve %q to a commit", arg)
	}
	// Only a local or remote-tracking branch name is a branch ref, matching
	// what the TUI picker produces for a branch; commit hashes, tags and other
	// revisions are pinned commits.
	if sym, err := repo.Out("rev-parse", "--symbolic-full-name", arg); err == nil {
		if strings.HasPrefix(sym, "refs/heads/") || strings.HasPrefix(sym, "refs/remotes/") {
			return git.Ref{Branch: arg}.Resolved(repo), nil
		}
	}
	return git.Ref{Commit: commit, Short: shortRev(repo, commit)}.Resolved(repo), nil
}

func shortRev(repo *git.Repository, commit string) string {
	if s, err := repo.Out("rev-parse", "--short", commit); err == nil && s != "" {
		return s
	}
	if len(commit) > 8 {
		return commit[:8]
	}
	return commit
}

// outdatedMap derives outdated state for the comments in scope by comparing
// against the repository's current refs. When the scope was explicitly
// supplied we cannot know which refs it came from, so outdated is left
// unknown for the CLI caller.
func outdatedMap(spec scopeSpec, comments map[string]map[string]comment.Comment) (map[string]map[string]bool, bool) {
	if !spec.derived || spec.repo == nil {
		return nil, false
	}
	files, err := spec.repo.ListChanged(spec.mode, spec.baseRev, spec.head.Rev(), nil)
	if err != nil {
		return nil, false
	}
	head := spec.head
	blobs := comment.AnchorBlobs{Head: map[string]string{}, Base: map[string]string{}}
	headPaths := make([]string, 0, len(files))
	oldPaths := make([]string, 0, len(files))
	for i := range files {
		headPaths = append(headPaths, files[i].Path)
		old := files[i].OldPath
		if old == "" {
			old = files[i].Path
		}
		oldPaths = append(oldPaths, old)
	}
	headFps := spec.repo.Fingerprints(head.Rev(), headPaths)
	bfps := spec.repo.Fingerprints(spec.base, oldPaths)
	for i := range files {
		p := files[i].Path
		blobs.Head[p] = headFps[p]
		old := files[i].OldPath
		if old == "" {
			old = p
		}
		blobs.Base[old] = bfps[old]
	}
	return comment.ComputeOutdated(spec.repo, spec.base, head, files, blobs, comments), true
}

// ---------------------------------------------------------------------------
// Command implementations
// ---------------------------------------------------------------------------

func (c *commentCLI) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageText(commentUsage))
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help":
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	case "list":
		return c.cmdList(rest)
	case "export":
		return c.cmdExport(rest)
	case "sessions":
		return c.cmdSessions(rest)
	case "send":
		return c.cmdSend(rest)
	case "scopes":
		return c.cmdScopes(rest)
	case "summary":
		return c.cmdSummary(rest)
	case "review":
		return c.cmdReview(rest)
	case "show":
		return c.cmdShow(rest)
	case "reply":
		return c.cmdReply(rest)
	case "edit":
		return c.cmdEdit(rest)
	case "add":
		return c.cmdAdd(rest)
	case "move":
		return c.cmdMove(rest)
	case "resolve":
		return c.cmdResolve(rest, true)
	case "reopen":
		return c.cmdResolve(rest, false)
	case "delete":
		return c.cmdDelete(rest)
	default:
		fmt.Fprintf(c.stderr, "diffwalk comment: unknown subcommand %q\n\n%s", sub, usageText(commentUsage))
		return 2
	}
}

// parsedFlags is a tiny flag scanner shared by the comment subcommands.
type parsedFlags struct {
	values map[string]string
	multi  map[string][]string
	bools  map[string]bool
	pos    []string
}

func parseFlags(args []string, valueFlags, boolFlags []string) (parsedFlags, error) {
	return parseFlagsMulti(args, valueFlags, boolFlags, nil)
}

// hasHelpFlag reports whether args carries -h or --help before the "--"
// terminator, the single rule every subcommand uses to print its usage.
func hasHelpFlag(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if a == "-h" || a == "--help" {
			return true
		}
	}
	return false
}

// parseFlagsMulti is parseFlags with a set of repeatable value flags: each
// occurrence (including comma-separated values) is collected into multi.
// The text-like multi flags "author" and "text" are the exceptions: each
// flag is one whole value (author trimmed, text verbatim, no comma split).
func parseFlagsMulti(args []string, valueFlags, boolFlags, multiFlags []string) (parsedFlags, error) {
	isValue := map[string]bool{}
	for _, f := range valueFlags {
		isValue[f] = true
	}
	isMulti := map[string]bool{}
	for _, f := range multiFlags {
		isMulti[f] = true
	}
	isBool := map[string]bool{}
	for _, f := range boolFlags {
		isBool[f] = true
	}
	p := parsedFlags{values: map[string]string{}, multi: map[string][]string{}, bools: map[string]bool{}}
	if hasHelpFlag(args) {
		// -h/--help works anywhere before "--" and wins over other flags
		// (even a missing value or an unknown flag): callers print the group
		// usage and exit 0 instead of running.
		p.bools["help"] = true
		return p, nil
	}
	addMulti := func(key, val string) {
		if key == "author" {
			// Author names (git user names) may contain commas, so each
			// --author flag is one whole name (trimmed, not split); a blank
			// value stays as "" so callers can reject it as missing a value.
			p.multi[key] = append(p.multi[key], strings.TrimSpace(val))
			p.bools["__seen_"+key] = true
			return
		}
		if key == "text" {
			// --text substrings may contain commas or significant leading or
			// trailing spaces, so each flag is one whole value kept verbatim
			// (not split, not trimmed); blankness is checked by the caller.
			p.multi[key] = append(p.multi[key], val)
			p.bools["__seen_"+key] = true
			return
		}
		if key == "path" && isGlobPathFilter(val) {
			// A glob --path is one whole pattern (like mark/stats --path):
			// commas inside a character class such as [a,b].txt must not
			// split it into two broken patterns.
			p.multi[key] = append(p.multi[key], strings.TrimSpace(val))
			p.bools["__seen_"+key] = true
			return
		}
		for _, v := range strings.Split(val, ",") {
			if v = strings.TrimSpace(v); v != "" {
				p.multi[key] = append(p.multi[key], v)
			}
		}
		// Record that the flag was supplied even when every segment was
		// empty, so callers can reject "--status=" instead of treating it
		// as if the flag were absent.
		p.bools["__seen_"+key] = true
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			p.pos = append(p.pos, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "--") || a == "-" {
			p.pos = append(p.pos, a)
			continue
		}
		name := strings.TrimPrefix(a, "--")
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			key, val := name[:eq], name[eq+1:]

			if isMulti[key] {
				addMulti(key, val)
				continue
			}
			if !isValue[key] {
				return p, fmt.Errorf("unknown flag --%s", key)
			}
			if key != "message" && strings.TrimSpace(val) == "" {
				// An explicitly empty value (--scope=, --as= "", ...) is a
				// usage error, not "flag absent": silently falling back to
				// the derived scope or default output would act on the
				// wrong target. --message keeps each command's own empty
				// message error.
				return p, fmt.Errorf("flag --%s needs a value", key)
			}
			p.values[key] = val
			continue
		}
		switch {
		case isBool[name]:
			p.bools[name] = true
		case isMulti[name]:
			if i+1 >= len(args) {
				return p, fmt.Errorf("flag --%s needs a value", name)
			}
			if name != "author" && name != "text" && strings.HasPrefix(args[i+1], "--") {
				// A following option token means the value was omitted; report
				// the missing value instead of consuming the next flag as data.
				return p, fmt.Errorf("flag --%s needs a value", name)
			}
			addMulti(name, args[i+1])
			i++
		case isValue[name]:
			if i+1 >= len(args) {
				return p, fmt.Errorf("flag --%s needs a value", name)
			}
			if name != "message" && strings.TrimSpace(args[i+1]) == "" {
				return p, fmt.Errorf("flag --%s needs a value", name)
			}
			p.values[name] = args[i+1]
			i++
		default:
			return p, fmt.Errorf("unknown flag --%s", name)
		}
	}
	return p, nil
}

// openRepoDB discovers the repository from the working directory and opens
// the database for it. On failure it writes the error and returns false.
func (c *commentCLI) openRepoDB() (*git.Repository, *store.DB, bool) {
	repo, err := discoverIn(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
		return nil, nil, false
	}
	db, err := store.Open(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
		return nil, nil, false
	}
	return repo, db, true
}

// openRepoDBReadOnly discovers the repository and opens the store read-only:
// a missing database yields a nil handle (reads see empty data) and nothing
// is created or written. Read-only subcommands and dry-run previews use it.
func (c *commentCLI) openRepoDBReadOnly() (*git.Repository, *store.DB, bool) {
	repo, err := discoverIn(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
		return nil, nil, false
	}
	db, err := store.OpenReadOnly(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
		return nil, nil, false
	}
	return repo, db, true
}

// discoverIn discovers the git repository at or above dir (empty means the
// process working directory).
func discoverIn(dir string) (*git.Repository, error) {
	if dir == "" {
		return git.Discover()
	}
	old, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	if err := os.Chdir(dir); err != nil {
		return nil, err
	}
	defer os.Chdir(old)
	return git.Discover()
}

// cliStatusTypes validates and normalizes --status values: the mutually
// exclusive three-type vocabulary open, resolved and outdated, plus the
// convenience value unresolved, which expands to open + outdated. Unknown
// values are returned as an error naming the first offender.
func cliStatusTypes(raw []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	add := func(v string) {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, rawV := range raw {
		v := strings.ToLower(strings.TrimSpace(rawV))
		switch v {
		case "open", "resolved", "outdated":
			add(v)
		case "unresolved":
			// unresolved is a convenience expansion of the open and outdated
			// exclusive types (the same pair review --check counts as
			// pending), not a fourth exclusive state.
			add("open")
			add("outdated")
		default:
			return nil, fmt.Errorf("unknown --status %q (use open, resolved, outdated or unresolved)", v)
		}
	}
	return out, nil
}

// commentStatusType returns the three-type classification of one comment:
// outdated (resolved or not), otherwise resolved, otherwise open.
func commentStatusType(resolved, outdated bool) string {
	switch {
	case outdated:
		return "outdated"
	case resolved:
		return "resolved"
	default:
		return "open"
	}
}

// resolveCommentScope opens the store for the discovered repository and
// derives the requested scope and its comments (with the derived outdated map
// when the scope came from the work tree). It writes the error to stderr with
// the subcommand prefix and returns ok=false on failure.
func (c *commentCLI) resolveCommentScope(sub string, pf parsedFlags) (repo *git.Repository, db *store.DB, spec scopeSpec, comments map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known, ok bool) {
	return c.resolveCommentScopeWith(sub, pf, c.openRepoDB)
}

// resolveCommentScopeReadOnly is resolveCommentScope with a read-only store
// open: a missing database reads as empty comments and is never created.
func (c *commentCLI) resolveCommentScopeReadOnly(sub string, pf parsedFlags) (repo *git.Repository, db *store.DB, spec scopeSpec, comments map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known, ok bool) {
	return c.resolveCommentScopeWith(sub, pf, c.openRepoDBReadOnly)
}

func (c *commentCLI) resolveCommentScopeWith(sub string, pf parsedFlags, open func() (*git.Repository, *store.DB, bool)) (repo *git.Repository, db *store.DB, spec scopeSpec, comments map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known, ok bool) {
	repo, db, ok = open()
	if !ok {
		return nil, nil, scopeSpec{}, nil, nil, false, false
	}
	if sc := pf.values["scope"]; sc != "" {
		spec = scopeFromFlag(repo, db, sc)
	} else {
		var err error
		spec, err = deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
		if err != nil {
			db.Close()
			fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
			return nil, nil, scopeSpec{}, nil, nil, false, false
		}
	}
	comments = db.LoadComments(spec.key)
	outdated, known = outdatedMap(spec, comments)
	return repo, db, spec, comments, outdated, known, true
}

// statusKnownError prints the --status unknown-outdated-state error for sub,
// pointing at the real fix: drop --scope (which forces an explicit, non-derived
// scope) or pass --base/--head without it so the scope is derived from the
// work tree.
func (c *commentCLI) statusKnownError(sub string, pf parsedFlags) {
	if pf.values["scope"] != "" {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --status cannot tell outdated state for an explicit --scope; drop --scope (or pass --base/--head instead so the scope is derived)\n", sub)
		return
	}
	fmt.Fprintf(c.stderr, "diffwalk comment %s: --status needs the comment scope to be derived from the current work tree (pass --base/--head so outdated state is known)\n", sub)
}

// staleKnownError prints the --stale unknown-outdated-state error, mirroring
// statusKnownError (--stale counts only outdated comments).
func (c *commentCLI) staleKnownError(sub string, pf parsedFlags) {
	if pf.values["scope"] != "" {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --stale cannot tell outdated state for an explicit --scope; drop --scope (or pass --base/--head instead so the scope is derived)\n", sub)
		return
	}
	fmt.Fprintf(c.stderr, "diffwalk comment %s: --stale needs the comment scope to be derived from the current work tree (pass --base/--head so outdated state is known)\n", sub)
}

// sortStatusKnownError prints the --sort status unknown-outdated-state error:
// the status ranking needs outdated state to order open < outdated < resolved.
// bothKnownError reports that both --status and a state-dependent --sort
// cannot derive outdated state for this scope.
func (c *commentCLI) bothKnownError(sub, sortKey string, pf parsedFlags) {
	if pf.values["scope"] != "" {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --status and --sort %s cannot tell outdated state for an explicit --scope; drop --scope (or pass --base/--head instead so the scope is derived)\n", sub, sortKey)
		return
	}
	fmt.Fprintf(c.stderr, "diffwalk comment %s: --status and --sort %s need the comment scope to be derived from the current work tree (pass --base/--head so outdated state is known)\n", sub, sortKey)
}

func (c *commentCLI) sortStatusKnownError(sub, sortKey string, pf parsedFlags) {
	if pf.values["scope"] != "" {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --sort %s cannot tell outdated state for an explicit --scope; drop --scope (or pass --base/--head instead so the scope is derived)\n", sub, sortKey)
		return
	}
	fmt.Fprintf(c.stderr, "diffwalk comment %s: --sort %s needs the comment scope to be derived from the current work tree (pass --base/--head so outdated state is known)\n", sub, sortKey)
}

// cleanPathFilter normalizes one --path value: surrounding slashes are
// trimmed, repeated slashes collapsed and "./" prefixes removed, so `dir`,
// `dir/`, `dir//` and `./dir` all mean the same directory. A filter that
// cleans to empty (empty, "/", ".") matches nothing.
func cleanPathFilter(f string) string {
	for strings.HasPrefix(f, "./") {
		f = f[2:]
	}
	if f == "." {
		return ""
	}
	out := make([]byte, 0, len(f))
	prevSlash := false
	for i := 0; i < len(f); i++ {
		c := f[i]
		if c == '/' {
			if len(out) == 0 || prevSlash {
				continue
			}
			prevSlash = true
			out = append(out, c)
			continue
		}
		prevSlash = false
		out = append(out, c)
	}
	return strings.TrimSuffix(string(out), "/")
}

// isGlobPathFilter reports whether a --path value is a glob pattern: any
// value carrying * or ? anywhere, or a [...] character class (a [ with a
// closing ] after it). Plain values, including a literal "[" with no closing
// bracket (framework routes like app/[slug]/page.tsx), keep the directory/
// file prefix semantics.
func isGlobPathFilter(f string) bool {
	if strings.ContainsAny(f, "*?") {
		return true
	}
	if i := strings.IndexByte(f, '['); i >= 0 {
		return strings.IndexByte(f[i+1:], ']') >= 0
	}
	return false
}

// globPathFilter normalizes a glob --path value like the file paths it is
// matched against: leading "./" and "/" are dropped so "./pkg/*" and "/pkg/*"
// mean "pkg/*". A trailing slash is kept so validation rejects it like
// mark/stats --path do; an empty result leaves the raw value so validation
// can reject it.
func globPathFilter(f string) string {
	for {
		switch {
		case strings.HasPrefix(f, "./"):
			f = f[2:]
		case strings.HasPrefix(f, "/"):
			f = f[1:]
		default:
			return f
		}
		if f == "" {
			return f
		}
	}
}

// validatePathFilters checks every glob --path value (see isGlobPathFilter)
// against the same gitignore-style syntax mark/stats use, so a malformed
// pattern is a usage error (exit 2) instead of silently matching nothing.
// Plain prefix values are accepted as before.
func (c *commentCLI) validatePathFilters(sub string, pf parsedFlags) bool {
	for _, f := range pf.multi["path"] {
		if !isGlobPathFilter(f) {
			continue
		}
		pat := globPathFilter(f)
		if pat == "" {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: invalid --path pattern %q\n", sub, f)
			return false
		}
		if err := validateMarkGlob(pat); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: invalid --path pattern %q: %v\n", sub, f, err)
			return false
		}
	}
	return true
}

// cliPathMatches reports whether path matches any --path filter: an exact
// file match or a directory prefix for plain values (a filter with a trailing
// slash, or a target path directly under the filter directory), or a
// gitignore-style glob for values with * ? [ (matchMarkGlob, the same
// semantics as mark/stats --path). A filter cleaning to empty never matches.
func cliPathMatches(path string, filters []string) bool {
	if len(filters) == 0 {
		return true
	}
	for _, f := range filters {
		// A literal prefix match always wins first: a real directory named
		// app/[slug] keeps matching even though [slug] is also a valid
		// character class.
		if base := cleanPathFilter(f); base != "" && (path == base || strings.HasPrefix(path, base+"/")) {
			return true
		}
		if isGlobPathFilter(f) {
			if pat := globPathFilter(f); pat != "" && matchMarkGlob(path, pat) {
				return true
			}
		}
	}
	return false
}

// filterCommentsByPath keeps only the comments under the --path filters.
func filterCommentsByPath(comments map[string]map[string]comment.Comment, filters []string) map[string]map[string]comment.Comment {
	if len(filters) == 0 {
		return comments
	}
	out := map[string]map[string]comment.Comment{}
	for path, byID := range comments {
		if cliPathMatches(path, filters) {
			out[path] = byID
		}
	}
	return out
}

// cliAuthorFilters validates the parsed --author flags: when the flag was
// supplied, at least one named author is required (a blank value is the same
// usage error as --path=).
func (c *commentCLI) validateAuthorFilters(sub string, pf parsedFlags) bool {
	if !pf.bools["__seen_author"] {
		return true
	}
	names := 0
	for _, a := range pf.multi["author"] {
		// A value made only of spaces and commas names nobody.
		if strings.Trim(strings.TrimSpace(a), ",") != "" {
			names++
		}
	}
	if names == 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --author needs a value\n", sub)
		return false
	}
	return true
}

// cliAuthorMatches reports whether author matches any --author filter
// (case-insensitive, surrounding space trimmed). Filters hold trimmed names,
// one per --author flag (the parser keeps the whole value, no comma split);
// blank names are rejected before filtering, so an empty list means the flag
// was not supplied.
func cliAuthorMatches(author string, filters []string) bool {
	if len(filters) == 0 {
		return true
	}
	a := strings.TrimSpace(author)
	for _, f := range filters {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		if strings.EqualFold(summaryAuthorKey(a), f) || strings.EqualFold(a, f) {
			return true
		}
	}
	return false
}

// filterCommentsByAuthor keeps only comments whose root message author
// matches one of the --author filters.
func filterCommentsByAuthor(comments map[string]map[string]comment.Comment, filters []string) map[string]map[string]comment.Comment {
	if len(filters) == 0 {
		return comments
	}
	out := map[string]map[string]comment.Comment{}
	for path, byID := range comments {
		for id, cm := range byID {
			if !cliAuthorMatches(cm.RootAuthor(), filters) {
				continue
			}
			if out[path] == nil {
				out[path] = map[string]comment.Comment{}
			}
			out[path][id] = cm
		}
	}
	return out
}

// hasTextFilter reports whether filters holds at least one substring that is
// not entirely whitespace (the same predicate filterCommentsByText uses to
// decide whether filtering actually occurred).
func hasTextFilter(filters []string) bool {
	for _, t := range filters {
		if strings.TrimSpace(t) != "" {
			return true
		}
	}
	return false
}

// validateTextFilters validates the parsed --text flags: when the flag was
// supplied, at least one non-blank substring is required (a blank value is
// the same usage error as --path=).
func (c *commentCLI) validateTextFilters(sub string, pf parsedFlags) bool {
	if !pf.bools["__seen_text"] || hasTextFilter(pf.multi["text"]) {
		return true
	}
	fmt.Fprintf(c.stderr, "diffwalk comment %s: --text needs a value\n", sub)
	return false
}

// cliIsExcludeTerm reports whether a --text/--match value is an exclusion
// term written "!word": a leading "!" followed by at least one rune that is
// neither "!" nor whitespace. A bare "!" or a value made only of "!"
// characters ("!!", "! ") stays a literal include term so the syntax is
// unambiguous, the same rule the TUI filters use. The needle keeps any
// internal or leading space; callers lowercase it for comparison.
func cliIsExcludeTerm(v string) (needle string, ok bool) {
	if len(v) < 2 || v[0] != '!' {
		return "", false
	}
	if strings.TrimSpace(strings.Trim(v[1:], "!")) == "" {
		return "", false
	}
	return v[1:], true
}

// commentTextMatches reports whether c satisfies the --text filters: at
// least one include filter (OR across include terms) must appear in some
// message body (root or reply) as a case-insensitive substring, and no
// exclude filter may appear in any body. An empty include list matches every
// thread as long as it carries no excluded body. Terms are already
// lowercased; blank entries never match.
func commentTextMatches(c comment.Comment, include, exclude []string) bool {
	incHit := len(include) == 0
	for _, m := range c.Messages {
		body := strings.ToLower(m.Body)
		for _, q := range exclude {
			if q != "" && strings.Contains(body, q) {
				return false
			}
		}
		if incHit {
			continue
		}
		for _, q := range include {
			if q != "" && strings.Contains(body, q) {
				incHit = true
				break
			}
		}
	}
	return incHit
}

// filterCommentsByText keeps only comments whose thread body matches the
// --text filters: include values match with OR, exclusion values ("!word")
// must be absent from every message body, and the two groups combine with
// AND. Blank values are ignored; a pure-exclusion filter still filters.
func filterCommentsByText(comments map[string]map[string]comment.Comment, filters []string) map[string]map[string]comment.Comment {
	if len(filters) == 0 {
		return comments
	}
	var include, exclude []string
	for _, f := range filters {
		if strings.TrimSpace(f) == "" {
			continue
		}
		if needle, ok := cliIsExcludeTerm(f); ok {
			exclude = append(exclude, strings.ToLower(needle))
			continue
		}
		include = append(include, strings.ToLower(f))
	}
	if len(include) == 0 && len(exclude) == 0 {
		return comments
	}
	out := map[string]map[string]comment.Comment{}
	for path, byID := range comments {
		for id, cm := range byID {
			if !commentTextMatches(cm, include, exclude) {
				continue
			}
			if out[path] == nil {
				out[path] = map[string]comment.Comment{}
			}
			out[path][id] = cm
		}
	}
	return out
}

// exportSelection returns the comments the export text should include. With
// no status filter it matches the TUI y export: open (unresolved, not
// outdated) comments, plus resolved ones when includeResolved is set. With
// --status it keeps the selected three-type classes; FormatWithOptions still
// skips resolved entries unless includeResolved is set, so resolved-only
// exports without the flag have a header with no bodies.
func exportSelection(comments map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known bool, filter map[string]bool, includeResolved, excludeOutdated bool) map[string]map[string]comment.Comment {
	out := map[string]map[string]comment.Comment{}
	for path, byID := range comments {
		for id, cm := range byID {
			isOutdated := known && outdated[path][id]
			if excludeOutdated && isOutdated {
				continue
			}
			if len(filter) == 0 {
				// Default export is the TUI y set: open comments only (or
				// open + resolved with --include-resolved); outdated is
				// always left out of the default set.
				if isOutdated || (cm.Resolved && !includeResolved) {
					continue
				}
			} else if !filter[commentStatusType(cm.Resolved, isOutdated)] {
				continue
			}
			if out[path] == nil {
				out[path] = map[string]comment.Comment{}
			}
			out[path][id] = cm
		}
	}
	return out
}

func (c *commentCLI) cmdExport(args []string) int {
	pf, err := parseFlagsMulti(args, []string{"scope", "base", "head", "compare", "out", "since", "until"}, []string{"json", "jsonl", "diff", "include-resolved", "include-patch", "exclude-outdated"}, []string{"status", "path", "author", "text"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment export: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["jsonl"] {
		if pf.bools["json"] {
			fmt.Fprintln(c.stderr, "diffwalk comment export: --jsonl cannot be combined with --json")
			return 2
		}
		if pf.bools["diff"] {
			fmt.Fprintln(c.stderr, "diffwalk comment export: --jsonl cannot be combined with --diff")
			return 2
		}
		if _, ok := pf.values["out"]; ok {
			fmt.Fprintln(c.stderr, "diffwalk comment export: --jsonl cannot be combined with --out")
			return 2
		}
	}
	if pf.bools["diff"] {
		if pf.bools["json"] {
			fmt.Fprintln(c.stderr, "diffwalk comment export: --diff cannot be combined with --json")
			return 2
		}
		if pf.bools["include-patch"] {
			fmt.Fprintln(c.stderr, "diffwalk comment export: --diff cannot be combined with --include-patch")
			return 2
		}
		if _, ok := pf.values["out"]; ok {
			fmt.Fprintln(c.stderr, "diffwalk comment export: --diff cannot be combined with --out")
			return 2
		}
	}
	if pf.bools["__seen_status"] && len(pf.multi["status"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment export: --status needs a value (use open, resolved, outdated or unresolved)`)
		return 2
	}
	if pf.bools["__seen_path"] && len(pf.multi["path"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment export: --path needs a value`)
		return 2
	}
	if !c.validateAuthorFilters("export", pf) {
		return 2
	}
	if !c.validatePathFilters("export", pf) {
		return 2
	}
	if !c.validateTextFilters("export", pf) {
		return 2
	}
	timeWin, ok := c.validateTimeFilters("export", pf)
	if !ok {
		return 2
	}
	statusFilter, err := cliStatusTypes(pf.multi["status"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment export: %v\n", err)
		return 2
	}
	excludeOutdated := pf.bools["exclude-outdated"]
	if excludeOutdated {
		// Check the raw flag values: --status unresolved expands to open +
		// outdated and is allowed with --exclude-outdated (it narrows to open).
		for _, raw := range pf.multi["status"] {
			if strings.EqualFold(strings.TrimSpace(raw), "outdated") {
				fmt.Fprintln(c.stderr, "diffwalk comment export: --exclude-outdated cannot be combined with --status outdated")
				return 2
			}
		}
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment export: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	repo, db, spec, comments, outdated, known, ok := c.resolveCommentScopeReadOnly("export", pf)
	if !ok {
		return 1
	}
	defer db.Close()
	if pf.bools["diff"] && !spec.derived {
		fmt.Fprintln(c.stderr, "diffwalk comment export: --diff needs the change set derived from the work tree (drop --scope or pass --base/--head)")
		return 1
	}
	if len(statusFilter) > 0 && !known {
		c.statusKnownError("export", pf)
		return 1
	}
	if excludeOutdated && !known {
		if pf.values["scope"] != "" {
			fmt.Fprintln(c.stderr, "diffwalk comment export: --exclude-outdated cannot tell outdated state for an explicit --scope; drop --scope (or pass --base/--head instead so the scope is derived)")
		} else {
			fmt.Fprintln(c.stderr, "diffwalk comment export: --exclude-outdated needs the comment scope to be derived from the current work tree (pass --base/--head so outdated state is known)")
		}
		return 1
	}
	if len(statusFilter) == 0 && !known {
		fmt.Fprintln(c.stderr, "diffwalk comment export: outdated state is unknown for this scope; exporting unresolved comments without outdated filtering")
	}
	filterSet := map[string]bool{}
	for _, st := range statusFilter {
		filterSet[st] = true
	}
	// Filter by status; FormatWithOptions skips resolved entries unless
	// --include-resolved is set, so a resolved-only Markdown export without
	// the flag has a header and no bodies.
	includeResolved := pf.bools["include-resolved"]
	filtered := filterCommentsByTime(filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(comments, pf.multi["author"]), pf.multi["path"]), pf.multi["text"]), timeWin)
	selected := exportSelection(filtered, outdated, known, filterSet, includeResolved, excludeOutdated)
	if pf.bools["diff"] {
		out, err := renderDiffWithComments(repo, spec, selected, outdated, known, c.stderr)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment export: %v\n", err)
			return 1
		}
		fmt.Fprint(c.stdout, out)
		return 0
	}
	formatOpts := comment.FormatOptions{IncludeResolved: includeResolved}
	var patchProv *filePatchProvider
	if pf.bools["include-patch"] {
		patchProv = newFilePatchProvider(repo, spec)
		if patchProv.unavailable {
			warnPatchUnavailable(c.stderr)
		} else {
			formatOpts.PatchForHunk = patchProv.patchFor
		}
	}
	var patchFor func(path string, c comment.Comment) string
	if patchProv != nil && patchProv.derived() {
		patchFor = patchProv.patchFor
	}
	if pf.bools["jsonl"] {
		// JSONL only emits comment objects: skip rendering the Markdown text.
		ccs, _ := exportCommentObjects(spec, selected, outdated, known, patchFor)
		enc := json.NewEncoder(c.stdout)
		for _, cc := range ccs {
			if err := enc.Encode(cc); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment export: %v\n", err)
				return 1
			}
		}
		return 0
	}
	text, rendered := comment.FormatWithOptionsCount(repo.ProjectName(), spec.key, spec.baseRef, spec.head, spec.mode, selected, formatOpts)
	if !includeResolved && rendered == 0 && len(filterSet) == 1 && filterSet["resolved"] && countCommentsIn(selected) > 0 {
		if pf.bools["json"] {
			fmt.Fprintln(c.stderr, "diffwalk comment export: the Markdown text field skips resolved threads (add --include-resolved to render them)")
		} else {
			fmt.Fprintln(c.stderr, "diffwalk comment export: resolved threads are skipped by the Markdown export (use --json or --include-resolved to see them)")
		}
	}
	outText := text
	if pf.bools["json"] {
		jsonText, err := exportJSON(repo.ProjectName(), spec, selected, outdated, known, text, patchFor)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment export: %v\n", err)
			return 1
		}
		outText = jsonText
	}
	if outPath := pf.values["out"]; outPath != "" {
		if outPath == "-" {
			// --out - streams the export to stdout (same bytes a file would
			// get), without the "exported ..." confirmation line.
			fmt.Fprint(c.stdout, outText)
			return 0
		}
		if err := writeExportFile(outPath, outText); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment export: %v\n", err)
			return 1
		}
		fmt.Fprintf(c.stdout, "exported %d comment(s) to %s\n", countCommentsIn(selected), outPath)
		return 0
	}
	fmt.Fprint(c.stdout, outText)
	return 0
}

// renderDiffWithComments renders the raw unified diff of every changed file
// in the range (path ascending) with each selected comment appended after its
// anchor line as "  >> comment <id> [<status>] <author>: <body>"; comments
// anchor to context lines by (old,new), additions by (0,new) and deletions by
// (old,0), matching the TUI.
func renderDiffWithComments(repo *git.Repository, spec scopeSpec, selected map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known bool, stderr io.Writer) (string, error) {
	files, _, err := changedFilesForSpec("diffwalk comment export", stderr, repo, spec, false)
	if err != nil {
		return "", err
	}
	oldPaths := make(map[string]string, len(files))
	paths := make([]string, 0, len(files))
	for i := range files {
		if files[i].OldPath != "" {
			oldPaths[files[i].Path] = files[i].OldPath
		}
		paths = append(paths, files[i].Path)
	}
	sort.Strings(paths)
	var b strings.Builder
	for _, path := range paths {
		raw, err := repo.FileDiff(spec.mode, spec.baseRef.Rev(), spec.head.Rev(), path, oldPaths[path], false)
		if err != nil {
			return "", fmt.Errorf("%s: %v", path, err)
		}
		if raw == "" {
			continue
		}
		byAnchor := map[string][]comment.Comment{}
		for _, cm := range selected[path] {
			key := comment.AnchorKey(cm.Old, cm.New)
			byAnchor[key] = append(byAnchor[key], cm)
		}
		for k := range byAnchor {
			list := byAnchor[k]
			sort.SliceStable(list, func(i, j int) bool {
				if !list[i].CreatedAt.Equal(list[j].CreatedAt) {
					return list[i].CreatedAt.Before(list[j].CreatedAt)
				}
				return list[i].ID < list[j].ID
			})
			byAnchor[k] = list
		}
		emitted := map[string]bool{}
		emit := func(oldNum, newNum int) {
			key := comment.AnchorKey(oldNum, newNum)
			for _, cm := range byAnchor[key] {
				emitted[cm.ID] = true
				b.WriteString(diffCommentBlock(cm, outdated[path][cm.ID], known))
			}
		}
		oldLine, newLine := 0, 0
		oldLeft, newLeft := 0, 0
		inHunk := false
		rawLines := strings.Split(strings.TrimSuffix(raw, "\n"), "\n")
		for _, rawLn := range rawLines {
			// Write the raw diff line verbatim (a repo with CRLF files keeps
			// its \r inside the diff); parse on the CR-stripped copy.
			b.WriteString(rawLn)
			b.WriteByte('\n')
			ln := strings.TrimSuffix(rawLn, "\r")
			if strings.HasPrefix(ln, "@@") {
				oldStart, oldCount, newStart, newCount := parseHunkStart(ln)
				oldLine, newLine = oldStart, newStart
				oldLeft, newLeft = oldCount, newCount
				inHunk = true
				continue
			}
			if !inHunk || (oldLeft <= 0 && newLeft <= 0) {
				inHunk = false
				continue
			}
			switch {
			case strings.HasPrefix(ln, `\`):
				// "\ No newline at end of file" carries no line numbers.
			case ln == "" || strings.HasPrefix(ln, " "):
				// git omits the leading space of an empty context line when
				// diff.suppressBlankEmpty is set; it still advances both sides.
				if oldLeft > 0 && newLeft > 0 {
					emit(oldLine, newLine)
					oldLine++
					newLine++
					oldLeft--
					newLeft--
				}
			case strings.HasPrefix(ln, "+"):
				emit(0, newLine)
				newLine++
				newLeft--
			case strings.HasPrefix(ln, "-"):
				emit(oldLine, 0)
				oldLine++
				oldLeft--
			}
		}
		// Comments whose anchor line is not in any hunk (out-of-range line,
		// file without diff, shifted anchor) are still exported: append them
		// after the file's diff in creation order.
		var unmatched []comment.Comment
		for _, list := range byAnchor {
			for _, cm := range list {
				if !emitted[cm.ID] {
					unmatched = append(unmatched, cm)
				}
			}
		}
		sort.SliceStable(unmatched, func(i, j int) bool {
			if !unmatched[i].CreatedAt.Equal(unmatched[j].CreatedAt) {
				return unmatched[i].CreatedAt.Before(unmatched[j].CreatedAt)
			}
			return unmatched[i].ID < unmatched[j].ID
		})
		for _, cm := range unmatched {
			b.WriteString(diffCommentBlock(cm, outdated[path][cm.ID], known))
		}
	}
	return b.String(), nil
}

// diffCommentBlock formats one comment block line appended after its anchor
// diff line: "  >> comment <id> [<status>] <author>: <body>" with multi-line
// bodies joined by " ↵ " and outdated noted in the status brackets.
func diffCommentBlock(cm comment.Comment, outdated, known bool) string {
	status := commentStatusType(cm.Resolved, known && outdated)
	if status == "outdated" {
		// Keep the resolved flag visible: outdated wins the exclusive
		// classification, but a resolved-then-outdated thread is still
		// resolved.
		if cm.Resolved {
			status = "resolved (outdated)"
		} else {
			status = "open (outdated)"
		}
	}
	return fmt.Sprintf("  >> comment %s [%s] %s: %s\n", cm.ID, status, nonEmpty(cm.RootAuthor(), "unknown"), singleLineBody(cm.RootText()))
}

// sortedCommentPaths returns the paths that have comments in ascending order.
func sortedCommentPaths(comments map[string]map[string]comment.Comment) []string {
	paths := make([]string, 0, len(comments))
	for p, byID := range comments {
		if len(byID) > 0 {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	return paths
}

// commentEntry is one comment with its path, used for the path/line/created/id
// ordering shared by list and export.
type commentEntry struct {
	path string
	c    comment.Comment
}

// sortCommentEntries orders comments by path, line, creation time and id;
// comment.Format uses the same order for Markdown output.
func sortCommentEntries(items []commentEntry) {
	sortCommentEntriesBy(items, "path", nil, false)
}

// cliSortKeys are the accepted --sort values for list.
var cliSortKeys = []string{"path", "line", "created", "updated", "status", "replies", "author", "unresolved", "open", "outdated"}

// commentAuthorSortKey is the case-insensitive author sort key; blank
// authors sort as "unknown" (the same label --by-author shows).
func commentAuthorSortKey(author string) string {
	a := strings.ToLower(strings.TrimSpace(author))
	if a == "" {
		return "unknown"
	}
	return a
}

// listSortNeedsOutdated reports whether a list --sort key orders comments by
// their outdated state (status, open, outdated).
func listSortNeedsOutdated(sortKey string) bool {
	return sortKey == "status" || sortKey == "open" || sortKey == "outdated"
}

// cliSortKey validates a --sort value against allowed (an empty value is
// already rejected by the flag parser); an empty raw value means the default
// key, allowed[0].
func cliSortKey(raw string, allowed []string) (string, error) {
	if raw == "" {
		return allowed[0], nil
	}
	v := strings.ToLower(strings.TrimSpace(raw))
	for _, k := range allowed {
		if v == k {
			return k, nil
		}
	}
	return "", fmt.Errorf("unknown --sort %q (use %s)", raw, strings.Join(allowed, ", "))
}

// commentStatusRank orders the three exclusive comment types for --sort status:
// open, then outdated, then resolved.
func commentStatusRank(resolved, outdated bool) int {
	switch {
	case outdated:
		return 1
	case resolved:
		return 2
	default:
		return 0
	}
}

// commentPathLess is the default path order (path, line, created time, id)
// shared as the tie-breaker of every other sort key.
func commentPathLess(a, b commentEntry) bool {
	if a.path != b.path {
		return a.path < b.path
	}
	la, lb := comment.Line(a.c), comment.Line(b.c)
	if la != lb {
		return la < lb
	}
	if !a.c.CreatedAt.Equal(b.c.CreatedAt) {
		return a.c.CreatedAt.Before(b.c.CreatedAt)
	}
	return a.c.ID < b.c.ID
}

// sortCommentEntriesBy orders comment entries by key, with the path order as
// tie-breaker everywhere so the result is deterministic. outdated/known feed
// the status key (outdated ranks before resolved; without a known outdated
// map only open and resolved are distinguished).
func sortCommentEntriesBy(items []commentEntry, key string, outdated map[string]map[string]bool, known bool) {
	less := func(i, j int) bool { return commentPathLess(items[i], items[j]) }
	switch key {
	case "line":
		less = func(i, j int) bool {
			li, lj := comment.Line(items[i].c), comment.Line(items[j].c)
			if li != lj {
				return li < lj
			}
			return commentPathLess(items[i], items[j])
		}
	case "created":
		less = func(i, j int) bool {
			ti, tj := items[i].c.CreatedAt, items[j].c.CreatedAt
			if !ti.Equal(tj) {
				return ti.Before(tj)
			}
			return commentPathLess(items[i], items[j])
		}
	case "updated":
		less = func(i, j int) bool {
			ti, tj := items[i].c.UpdatedAt, items[j].c.UpdatedAt
			if !ti.Equal(tj) {
				return ti.Before(tj)
			}
			return commentPathLess(items[i], items[j])
		}
	case "replies":
		less = func(i, j int) bool {
			ni, nj := len(items[i].c.Messages), len(items[j].c.Messages)
			if ni != nj {
				return ni > nj
			}
			return commentPathLess(items[i], items[j])
		}
	case "author":
		less = func(i, j int) bool {
			ai, aj := commentAuthorSortKey(items[i].c.RootAuthor()), commentAuthorSortKey(items[j].c.RootAuthor())
			if ai != aj {
				return ai < aj
			}
			return commentPathLess(items[i], items[j])
		}
	case "status":
		rank := func(it commentEntry) int {
			return commentStatusRank(it.c.Resolved, known && outdated[it.path][it.c.ID])
		}
		less = func(i, j int) bool {
			ri, rj := rank(items[i]), rank(items[j])
			if ri != rj {
				return ri < rj
			}
			return commentPathLess(items[i], items[j])
		}
	case "unresolved", "open", "outdated":
		// Triage honours the TUI overview's sort semantics: unresolved puts
		// open and outdated (not resolved) first; open puts open first;
		// outdated puts outdated first. Ties keep the default path order.
		rank := func(it commentEntry) int {
			out := known && outdated[it.path][it.c.ID]
			match := false
			switch key {
			case "unresolved":
				// Outdated wins over resolved everywhere (commentStatusType /
				// the TUI's unresolvedRank), so a resolved outdated row counts
				// as unresolved.
				match = !it.c.Resolved || out
			case "open":
				match = !it.c.Resolved && !out
			case "outdated":
				match = out
			}
			if match {
				return 0
			}
			return 1
		}
		less = func(i, j int) bool {
			ri, rj := rank(items[i]), rank(items[j])
			if ri != rj {
				return ri < rj
			}
			return commentPathLess(items[i], items[j])
		}
	}
	sort.SliceStable(items, less)
}

// reverseCommentEntries reverses the order in place (--reverse).
func reverseCommentEntries(items []commentEntry) {
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
}

// exportCommentObjects builds the sorted per-comment objects shared by
// export --json (inside its wrapper) and export --jsonl (one per line), plus
// the matching comment ids in the same order.
func exportCommentObjects(spec scopeSpec, selected map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known bool, patchFor func(path string, c comment.Comment) string) ([]cliComment, []string) {
	var items []commentEntry
	for path, byID := range selected {
		for _, cm := range byID {
			items = append(items, commentEntry{path: path, c: cm})
		}
	}
	sortCommentEntries(items)
	comments := make([]cliComment, 0, len(items))
	ids := make([]string, 0, len(items))
	for _, it := range items {
		cm := it.c
		cm.Path = it.path
		cc := toCLIComment(cm, spec.key, known && outdated[it.path][cm.ID], !known)
		if patchFor != nil {
			cc.Patch = patchFor(it.path, cm)
		}
		comments = append(comments, cc)
		ids = append(ids, cm.ID)
	}
	return comments, ids
}

// exportJSON builds the structured export payload (indented JSON with a
// trailing newline). Comments are ordered path, line, created time, id,
// matching comment.Format, and the text field is the Markdown export itself.
func exportJSON(repoName string, spec scopeSpec, selected map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known bool, text string, patchFor func(path string, c comment.Comment) string) (string, error) {
	ccs, ids := exportCommentObjects(spec, selected, outdated, known, patchFor)
	res := cliExportResult{
		Repo: repoName, Scope: spec.key, Base: spec.baseRef.Label(), Head: spec.head.Label(),
		Compare: spec.mode.String(), Comments: ccs, IDs: ids,
		Count: len(ccs), Text: text,
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	if err := enc.Encode(res); err != nil {
		return "", err
	}
	return b.String(), nil
}

// writeExportFile writes text to path atomically: it creates the parent
// directory when needed and replaces the target via a temp file + rename so an
// interrupted write never leaves a truncated export.
func writeExportFile(path, text string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".diffwalk-export-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Chmod(0o644); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// parsePageFlags validates the shared --limit/--offset values. An absent
// --limit means no limit (0), absent --offset means 0. Errors use the
// subcommand prefix ("diffwalk <sub>: ...").
func parsePageFlags(stderr io.Writer, sub string, pf parsedFlags) (limit, offset int, ok bool) {
	if raw, has := pf.values["limit"]; has {
		n, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || n <= 0 {
			fmt.Fprintf(stderr, "diffwalk %s: --limit needs a positive integer\n", sub)
			return 0, 0, false
		}
		limit = n
	}
	if raw, has := pf.values["offset"]; has {
		n, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || n < 0 {
			fmt.Fprintf(stderr, "diffwalk %s: --offset needs a non-negative integer\n", sub)
			return 0, 0, false
		}
		offset = n
	}
	return limit, offset, true
}

// parseCommentListPage validates list's --limit/--offset values.
func (c *commentCLI) parseCommentListPage(pf parsedFlags) (limit, offset int, ok bool) {
	return parsePageFlags(c.stderr, "comment list", pf)
}

// pageRows applies offset/limit to a page of rows (limit 0 means no limit).
// Out-of-range pages return an empty non-nil slice.
func pageRows[T any](rows []T, offset, limit int) []T {
	if offset >= len(rows) {
		return []T{}
	}
	if offset > 0 {
		rows = rows[offset:]
	}
	if limit > 0 && limit < len(rows) {
		rows = rows[:limit]
	}
	return rows
}

// pageCommentEntries applies offset/limit to the ordered list (limit 0 means
// no limit). Out-of-range pages return an empty non-nil slice.
func pageCommentEntries(items []commentEntry, offset, limit int) []commentEntry {
	if offset >= len(items) {
		return []commentEntry{}
	}
	if offset > 0 {
		items = items[offset:]
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items
}

func countCommentsIn(comments map[string]map[string]comment.Comment) int {
	n := 0
	for _, byID := range comments {
		n += len(byID)
	}
	return n
}

func (c *commentCLI) cmdList(args []string) int {
	pf, err := parseFlagsMulti(args, []string{"scope", "base", "head", "compare", "sort", "since", "until", "limit", "offset"}, []string{"json", "jsonl", "count", "reverse"}, []string{"status", "path", "author", "text"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["jsonl"] && (pf.bools["json"] || pf.bools["count"]) {
		fmt.Fprintln(c.stderr, "diffwalk comment list: --jsonl cannot be combined with --json or --count")
		return 2
	}
	if pf.bools["__seen_status"] && len(pf.multi["status"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment list: --status needs a value (use open, resolved, outdated or unresolved)`)
		return 2
	}
	if pf.bools["__seen_path"] && len(pf.multi["path"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment list: --path needs a value`)
		return 2
	}
	if !c.validateAuthorFilters("list", pf) {
		return 2
	}
	if !c.validatePathFilters("list", pf) {
		return 2
	}
	if !c.validateTextFilters("list", pf) {
		return 2
	}
	timeWin, ok := c.validateTimeFilters("list", pf)
	if !ok {
		return 2
	}
	statusFilter, err := cliStatusTypes(pf.multi["status"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
		return 2
	}
	sortKey, err := cliSortKey(pf.values["sort"], cliSortKeys)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
		return 2
	}
	limit, offset, ok := c.parseCommentListPage(pf)
	if !ok {
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment list: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	_, db, spec, comments, outdated, known, ok := c.resolveCommentScopeReadOnly("list", pf)
	if !ok {
		return 1
	}
	defer db.Close()
	if (len(statusFilter) > 0 || listSortNeedsOutdated(sortKey)) && !known {
		switch {
		case listSortNeedsOutdated(sortKey) && len(statusFilter) == 0:
			c.sortStatusKnownError("list", sortKey, pf)
		case listSortNeedsOutdated(sortKey):
			// Both --status and a state-dependent --sort need outdated state:
			// name both so neither has to be dropped and retried.
			c.bothKnownError("list", sortKey, pf)
		default:
			c.statusKnownError("list", pf)
		}
		return 1
	}
	filterSet := map[string]bool{}
	for _, st := range statusFilter {
		filterSet[st] = true
	}

	// Flatten and order by the chosen sort key (path default).
	pathFilters := pf.multi["path"]
	authorFilters := pf.multi["author"]
	textFilters := pf.multi["text"]
	var items []commentEntry
	for path, byID := range filterCommentsByTime(filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(comments, authorFilters), pathFilters), textFilters), timeWin) {
		for _, cm := range byID {
			if len(filterSet) > 0 {
				st := commentStatusType(cm.Resolved, known && outdated[path][cm.ID])
				if !filterSet[st] {
					continue
				}
			}
			items = append(items, commentEntry{path: path, c: cm})
		}
	}
	sortCommentEntriesBy(items, sortKey, outdated, known)
	if pf.bools["reverse"] {
		reverseCommentEntries(items)
	}
	items = pageCommentEntries(items, offset, limit)

	if pf.bools["json"] && !pf.bools["count"] {
		out := make([]cliComment, 0, len(items))
		for _, it := range items {
			out = append(out, toCLIComment(it.c, spec.key, known && outdated[it.path][it.c.ID], !known))
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, it := range items {
			if err := enc.Encode(toCLIComment(it.c, spec.key, known && outdated[it.path][it.c.ID], !known)); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
				return 1
			}
		}
		return 0
	}
	if pf.bools["count"] {
		if pf.bools["json"] {
			// --count --json reports the filtered/paged entries split by their
			// exclusive three-type state; outdated stays 0 (and OutdatedKnown
			// false) when the scope cannot derive it.
			cnt := cliListCounts{Total: len(items), OutdatedKnown: known}
			for _, it := range items {
				switch commentStatusType(it.c.Resolved, known && outdated[it.path][it.c.ID]) {
				case "outdated":
					cnt.Outdated++
				case "resolved":
					cnt.Resolved++
				default:
					cnt.Open++
				}
			}
			enc := json.NewEncoder(c.stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(cnt); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
				return 1
			}
			return 0
		}
		noun := "comments"
		if len(items) == 1 {
			noun = "comment"
		}
		fmt.Fprintf(c.stdout, "%d %s\n", len(items), noun)
		return 0
	}
	fmt.Fprintf(c.stdout, "scope: %s\n", spec.key)
	if len(items) == 0 {
		fmt.Fprintln(c.stdout, "no comments")
		// Only suggest other scopes when the scope itself has nothing; a
		// filtered-out non-empty scope is not helped by re-listing it.
		if len(statusFilter) == 0 && len(pathFilters) == 0 && len(authorFilters) == 0 && !hasTextFilter(textFilters) && !timeWin.active() && len(comments) == 0 {
			var keys []string
			total := 0
			for _, si := range db.ListScopes() {
				if si.Comments == 0 || si.Key == spec.key {
					continue
				}
				total++
				if len(keys) < 3 {
					keys = append(keys, si.Key)
				}
			}
			if len(keys) > 0 {
				// Quote keys containing a comma or space (legal in branch
				// names) so the key list stays unambiguous.
				for i, k := range keys {
					if strings.ContainsAny(k, ", ") {
						keys[i] = strconv.Quote(k)
					}
				}
				line := strings.Join(keys, ", ")
				if total > 3 {
					line += ", …"
				}
				fmt.Fprintf(c.stdout, "stored scopes: %s · run diffwalk comment scopes\n", line)
			}
		}
		return 0
	}
	for _, it := range items {
		cm := it.c
		status := "open"
		switch {
		case cm.Resolved:
			status = "resolved"
			if cm.ResolvedBy != "" {
				status += " by " + cm.ResolvedBy
			}
		}
		if known && outdated[it.path][cm.ID] {
			status += " (outdated)"
		}
		anchor := comment.LocationShort(&cm)
		summary := commentSummarySingle(cm.RootText())
		noun := "messages"
		if len(cm.Messages) == 1 {
			noun = "message"
		}
		fmt.Fprintf(c.stdout, "%s  %s  %s  [%s]  %s: %s (%d %s)\n",
			cm.ID, it.path, anchor, status, nonEmpty(cm.RootAuthor(), "unknown"), summary, len(cm.Messages), noun)
	}
	return 0
}

func commentSummarySingle(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	return strings.Join(lines, " ↵ ")
}

func nonEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// cliSummarySortKeys are the accepted --sort values for summary.
var cliSummarySortKeys = []string{"path", "total", "open", "resolved", "outdated", "unresolved", "author", "updated"}

// sortSummaryPaths orders the summary's per-path counts: path ascending
// (default), total/open/resolved/outdated descending, unresolved
// (open+outdated) descending, author (the row's smallest root-author sort key
// ascending, populated in cmdSummary's AuthorKey) or latest comment update
// descending, with the path ascending as tie-breaker; reverse flips the final
// order (ties included).
func sortSummaryPaths(paths []cliPathCounts, key string, reverse bool) {
	switch key {
	case "total":
		sort.SliceStable(paths, func(i, j int) bool {
			return summaryCountLess(paths[i].Total, paths[j].Total, paths[i].Path, paths[j].Path)
		})
	case "open":
		sort.SliceStable(paths, func(i, j int) bool {
			return summaryCountLess(paths[i].Open, paths[j].Open, paths[i].Path, paths[j].Path)
		})
	case "resolved":
		sort.SliceStable(paths, func(i, j int) bool {
			return summaryCountLess(paths[i].Resolved, paths[j].Resolved, paths[i].Path, paths[j].Path)
		})
	case "outdated":
		sort.SliceStable(paths, func(i, j int) bool {
			return summaryCountLess(paths[i].Outdated, paths[j].Outdated, paths[i].Path, paths[j].Path)
		})
	case "unresolved":
		sort.SliceStable(paths, func(i, j int) bool {
			return summaryCountLess(paths[i].Open+paths[i].Outdated, paths[j].Open+paths[j].Outdated, paths[i].Path, paths[j].Path)
		})
	case "author":
		sort.SliceStable(paths, func(i, j int) bool {
			if paths[i].AuthorKey != paths[j].AuthorKey {
				return paths[i].AuthorKey < paths[j].AuthorKey
			}
			return paths[i].Path < paths[j].Path
		})
	case "updated":
		sort.SliceStable(paths, func(i, j int) bool {
			ti, tj := paths[i].LatestUpdated, paths[j].LatestUpdated
			if !ti.Equal(tj) {
				return ti.After(tj)
			}
			return paths[i].Path < paths[j].Path
		})
	default:
		sort.SliceStable(paths, func(i, j int) bool { return paths[i].Path < paths[j].Path })
	}
	if reverse {
		for i, j := 0, len(paths)-1; i < j; i, j = i+1, j-1 {
			paths[i], paths[j] = paths[j], paths[i]
		}
	}
}

// byDirDepth returns the depth recorded in --json only in --by-dir mode, so
// the default summary JSON shape stays unchanged.
func byDirDepth(byDir bool, depth int) int {
	if !byDir {
		return 0
	}
	return depth
}

// summaryCountLess orders two summary rows by count descending, ties by path
// ascending.
func summaryCountLess(ca, cb int, pathA, pathB string) bool {
	if ca != cb {
		return ca > cb
	}
	return pathA < pathB
}

// cmdSummary prints the evaluated scope's three-type counts and per-path
// counts (optionally narrowed by the same --status/--path/--author/--text
// filters as list) without modifying anything.
func (c *commentCLI) cmdSummary(args []string) int {
	pf, err := parseFlagsMulti(args, []string{"scope", "base", "head", "compare", "sort", "since", "until", "depth", "limit", "offset"}, []string{"json", "jsonl", "reverse", "by-dir", "by-author", "stale"}, []string{"status", "path", "author", "text"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment summary: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	byDir := pf.bools["by-dir"]
	byAuthor := pf.bools["by-author"]
	if byDir && byAuthor {
		fmt.Fprintln(c.stderr, "diffwalk comment summary: --by-dir cannot be combined with --by-author")
		return 2
	}
	staleOnly := pf.bools["stale"]
	if staleOnly && byAuthor {
		fmt.Fprintln(c.stderr, "diffwalk comment summary: --stale cannot be combined with --by-author")
		return 2
	}

	depth := 1
	if raw, ok := pf.values["depth"]; ok {
		if !byDir {
			fmt.Fprintln(c.stderr, "diffwalk comment summary: --depth only applies with --by-dir")
			return 2
		}
		depth, err = parseStatsDepth(raw)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment summary: %v\n", err)
			return 2
		}
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk comment summary: --jsonl cannot be combined with --json")
		return 2
	}
	if pf.bools["__seen_status"] && len(pf.multi["status"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment summary: --status needs a value (use open, resolved, outdated or unresolved)`)
		return 2
	}
	if pf.bools["__seen_path"] && len(pf.multi["path"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment summary: --path needs a value`)
		return 2
	}
	if !c.validateAuthorFilters("summary", pf) {
		return 2
	}
	if !c.validatePathFilters("summary", pf) {
		return 2
	}
	if !c.validateTextFilters("summary", pf) {
		return 2
	}
	timeWin, ok := c.validateTimeFilters("summary", pf)
	if !ok {
		return 2
	}
	statusFilter, err := cliStatusTypes(pf.multi["status"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment summary: %v\n", err)
		return 2
	}
	sortKey, err := cliSortKey(pf.values["sort"], cliSummarySortKeys)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment summary: %v\n", err)
		return 2
	}
	if byDir && sortKey == "updated" {
		fmt.Fprintln(c.stderr, "diffwalk comment summary: --sort updated only applies without --by-dir")
		return 2
	}
	if byAuthor && sortKey == "updated" {
		fmt.Fprintln(c.stderr, "diffwalk comment summary: --sort updated only applies without --by-author")
		return 2
	}
	if staleOnly && sortKey == "author" {
		fmt.Fprintln(c.stderr, "diffwalk comment summary: --sort author only applies without --stale")
		return 2
	}
	limit, offset, pageOK := parsePageFlags(c.stderr, "comment summary", pf)
	if !pageOK {
		return 2
	}
	_, hasLimit := pf.values["limit"]
	_, hasOffset := pf.values["offset"]
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment summary: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	repo, db, spec, comments, outdated, known, ok := c.resolveCommentScopeReadOnly("summary", pf)
	if !ok {
		return 1
	}
	defer db.Close()
	if staleOnly && !known {
		c.staleKnownError("summary", pf)
		return 1
	}
	if len(statusFilter) > 0 && !known {
		c.statusKnownError("summary", pf)
		return 1
	}
	filterSet := map[string]bool{}
	for _, st := range statusFilter {
		filterSet[st] = true
	}
	comments = filterCommentsByTime(filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(comments, pf.multi["author"]), pf.multi["path"]), pf.multi["text"]), timeWin)
	var total comment.Counts
	paths := make([]cliPathCounts, 0, len(comments))
	authorAgg := map[string]*cliPathCounts{}
	for _, path := range sortedCommentPaths(comments) {
		cnt := comment.Counts{}
		var latest time.Time
		authorKey := ""
		for id, cm := range comments[path] {
			st := commentStatusType(cm.Resolved, known && outdated[path][id])
			if len(filterSet) > 0 && !filterSet[st] {
				continue
			}
			if staleOnly && st != "outdated" {
				continue
			}
			if cm.UpdatedAt.After(latest) {
				latest = cm.UpdatedAt
			}
			if ak := commentAuthorSortKey(cm.RootAuthor()); authorKey == "" || ak < authorKey {
				authorKey = ak
			}
			switch st {
			case "outdated":
				cnt.Outdated++
			case "resolved":
				cnt.Resolved++
			default:
				cnt.Open++
			}
			if byAuthor {
				// Group like --author filters compare (trimmed, case-insensitive);
				// blank authors fall under "unknown", which --author unknown
				// also selects.
				author := summaryAuthorKey(cm.RootAuthor())
				key := strings.ToLower(author)
				a := authorAgg[key]
				if a == nil {
					a = &cliPathCounts{Path: author, AuthorKey: key}
					authorAgg[key] = a
				}
				a.Total++
				switch st {
				case "outdated":
					a.Outdated++
				case "resolved":
					a.Resolved++
				default:
					a.Open++
				}
			}
		}
		if cnt.Total() == 0 {
			continue
		}
		total.Open += cnt.Open
		total.Resolved += cnt.Resolved
		total.Outdated += cnt.Outdated
		paths = append(paths, cliPathCounts{
			Path: path, Total: cnt.Total(), Open: cnt.Open, Resolved: cnt.Resolved, Outdated: cnt.Outdated,
			LatestUpdated: latest, AuthorKey: authorKey,
		})
	}
	var authorsPtr *[]cliAuthorCounts
	if byAuthor {
		aggPaths := make([]cliPathCounts, 0, len(authorAgg))
		for _, a := range authorAgg {
			aggPaths = append(aggPaths, *a)
		}
		paths = aggPaths
	}
	var dirsPtr *[]cliDirCounts
	if byDir {
		agg := map[string]*cliPathCounts{}
		for _, pc := range paths {
			key := statsDirKeyDepth(pc.Path, depth)
			a := agg[key]
			if a == nil {
				a = &cliPathCounts{Path: key, AuthorKey: pc.AuthorKey}
				agg[key] = a
			}
			if pc.AuthorKey != "" && (a.AuthorKey == "" || pc.AuthorKey < a.AuthorKey) {
				a.AuthorKey = pc.AuthorKey
			}
			a.Total += pc.Total
			a.Open += pc.Open
			a.Resolved += pc.Resolved
			a.Outdated += pc.Outdated
		}
		aggPaths := make([]cliPathCounts, 0, len(agg))
		for _, a := range agg {
			aggPaths = append(aggPaths, *a)
		}
		paths = aggPaths
	}
	sortSummaryPaths(paths, sortKey, pf.bools["reverse"])
	paths = pageRows(paths, offset, limit)
	if byDir {
		dirs := make([]cliDirCounts, 0, len(paths))
		for _, pc := range paths {
			dirs = append(dirs, cliDirCounts{Dir: pc.Path, Total: pc.Total, Open: pc.Open, Resolved: pc.Resolved, Outdated: pc.Outdated})
		}
		dirsPtr = &dirs
		// paths stays an empty JSON array in by-dir mode; the counts live
		// in dirs.
		paths = []cliPathCounts{}
	}
	if byAuthor {
		authors := make([]cliAuthorCounts, 0, len(paths))
		for _, pc := range paths {
			authors = append(authors, cliAuthorCounts{Author: pc.Path, Total: pc.Total, Open: pc.Open, Resolved: pc.Resolved, Outdated: pc.Outdated})
		}
		authorsPtr = &authors
		// paths stays an empty JSON array in by-author mode; the counts live
		// in authors.
		paths = []cliPathCounts{}
	}
	var limitPtr, offsetPtr *int
	if hasLimit {
		limitPtr = &limit
	}
	if hasOffset {
		offsetPtr = &offset
	}
	if pf.bools["json"] {
		out := cliSummary{
			Repo: repo.ProjectName(), Scope: spec.key,
			Base: spec.baseRef.Label(), Head: spec.head.Label(), Compare: spec.mode.String(),
			OutdatedKnown: known,
			Counts:        cliCounts{Total: total.Total(), Open: total.Open, Resolved: total.Resolved, Outdated: total.Outdated},
			Paths:         paths,
			ByDir:         byDir,
			Depth:         byDirDepth(byDir, depth),
			Dirs:          dirsPtr,
			ByAuthor:      byAuthor,
			Stale:         staleOnly,
			Authors:       authorsPtr,
			Limit:         limitPtr,
			Offset:        offsetPtr,
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment summary: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		if byDir {
			for _, dc := range *dirsPtr {
				if err := enc.Encode(dc); err != nil {
					fmt.Fprintf(c.stderr, "diffwalk comment summary: %v\n", err)
					return 1
				}
			}
			return 0
		}
		if byAuthor {
			for _, ac := range *authorsPtr {
				if err := enc.Encode(ac); err != nil {
					fmt.Fprintf(c.stderr, "diffwalk comment summary: %v\n", err)
					return 1
				}
			}
			return 0
		}
		for _, pc := range paths {
			if err := enc.Encode(pc); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment summary: %v\n", err)
				return 1
			}
		}
		return 0
	}
	fmt.Fprintf(c.stdout, "scope: %s\n", spec.key)
	if known {
		fmt.Fprintf(c.stdout, "total: %d (open %d, resolved %d, outdated %d)\n", total.Total(), total.Open, total.Resolved, total.Outdated)
	} else {
		// Outdated state is unknown, so the reported total is open+resolved.
		fmt.Fprintf(c.stdout, "total: %d (open %d, resolved %d) · outdated unknown\n", total.Open+total.Resolved, total.Open, total.Resolved)
	}
	if staleOnly {
		fmt.Fprintf(c.stdout, "stale: %d outdated\n", total.Outdated)
	}
	if byDir {
		for _, dc := range *dirsPtr {
			fmt.Fprintf(c.stdout, "%s  total %d · open %d · resolved %d · outdated %d\n", dc.Dir, dc.Total, dc.Open, dc.Resolved, dc.Outdated)
		}
		return 0
	}
	if byAuthor {
		for _, ac := range *authorsPtr {
			fmt.Fprintf(c.stdout, "%s  total %d · open %d · resolved %d · outdated %d\n", ac.Author, ac.Total, ac.Open, ac.Resolved, ac.Outdated)
		}
		return 0
	}
	for _, pc := range paths {
		fmt.Fprintf(c.stdout, "%s  total %d · open %d · resolved %d · outdated %d\n", pc.Path, pc.Total, pc.Open, pc.Resolved, pc.Outdated)
	}
	return 0
}

// cliScopeSortKeys are the accepted --sort values for scopes.
var cliScopeSortKeys = []string{"updated", "comments", "bookmarks", "key"}

// scopeIsEmpty reports whether a scope has neither comments nor bookmarks
// (review marks alone do not keep a scope: marks are fingerprint-tied and
// were always considered prunable). --empty and --prune use this so
// bookmarked scopes are never listed as empty or pruned away.
func scopeIsEmpty(si store.ScopeInfo) bool {
	return si.Comments == 0 && si.Bookmarks == 0
}

// scopeContentSummary names what a non-empty scope still holds, for the
// --prune refusal message ("still has 1 comment, 2 bookmarks").
func scopeContentSummary(si store.ScopeInfo) string {
	parts := make([]string, 0, 3)
	if si.Comments > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", si.Comments, pluralize(si.Comments, "comment")))
	}
	if si.Bookmarks > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", si.Bookmarks, pluralize(si.Bookmarks, "bookmark")))
	}
	return strings.Join(parts, ", ")
}

// sortScopes orders the scope list: updated (default) is newest update first
// with the key ascending as tie-breaker, comments is comment count descending
// with the key ascending as tie-breaker, bookmarks is bookmark count
// descending with the key ascending as tie-breaker, and key is scope key
// ascending; reverse flips the final order (ties included).
func sortScopes(scopes []store.ScopeInfo, key string, reverse bool) {
	switch key {
	case "comments":
		sort.SliceStable(scopes, func(i, j int) bool {
			if scopes[i].Comments != scopes[j].Comments {
				return scopes[i].Comments > scopes[j].Comments
			}
			return scopes[i].Key < scopes[j].Key
		})
	case "bookmarks":
		sort.SliceStable(scopes, func(i, j int) bool {
			if scopes[i].Bookmarks != scopes[j].Bookmarks {
				return scopes[i].Bookmarks > scopes[j].Bookmarks
			}
			return scopes[i].Key < scopes[j].Key
		})
	case "key":
		sort.SliceStable(scopes, func(i, j int) bool { return scopes[i].Key < scopes[j].Key })
	default: // updated
		sort.SliceStable(scopes, func(i, j int) bool {
			if !scopes[i].UpdatedAt.Equal(scopes[j].UpdatedAt) {
				return scopes[i].UpdatedAt.After(scopes[j].UpdatedAt)
			}
			return scopes[i].Key < scopes[j].Key
		})
	}
	if reverse {
		for i, j := 0, len(scopes)-1; i < j; i, j = i+1, j-1 {
			scopes[i], scopes[j] = scopes[j], scopes[i]
		}
	}
}

// cliScopePruneResult is the --json shape of `comment scopes --prune`.
type cliScopePruneResult struct {
	Action string   `json:"action"`
	Scope  string   `json:"scope"`
	Scopes []string `json:"scopes"`
	Count  int      `json:"count"`
	DryRun bool     `json:"dryRun,omitempty"`
}

// cmdScopes lists the scope keys stored for the current repository so callers
// can discover valid --scope values. --sort updated (default) orders newest
// update first, comments orders by comment count and key by scope key, with
// --reverse flipping the final order. --json prints the scope array and
// --jsonl one compact scope object per line (same fields and order; --jsonl
// rejects --json and --prune). With --empty it lists only scopes that
// carry no comments; with --prune it removes empty scopes (all of them, or
// just the keys named as arguments) after requiring --as, with --dry-run
// previewing the selection.
// scopeMatchesQuery reports whether the scope satisfies the space-separated
// --match terms: every include term (case-insensitive) must appear in the
// scope's key, kind or mode, and no exclusion term ("!word") may appear.
func scopeMatchesQuery(si store.ScopeInfo, terms []string) bool {
	if len(terms) == 0 {
		return true
	}
	hay := strings.ToLower(si.Key + " " + si.Kind + " " + si.Mode)
	for _, t := range terms {
		if needle, ok := cliIsExcludeTerm(t); ok {
			if strings.Contains(hay, needle) {
				return false
			}
			continue
		}
		if !strings.Contains(hay, t) {
			return false
		}
	}
	return true
}

// filterScopesByQuery keeps the scopes matching every term of the --match
// query (space-separated; empty query keeps all).
func filterScopesByQuery(scopes []store.ScopeInfo, query string) []store.ScopeInfo {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return scopes
	}
	kept := make([]store.ScopeInfo, 0, len(scopes))
	for _, si := range scopes {
		if scopeMatchesQuery(si, terms) {
			kept = append(kept, si)
		}
	}
	return kept
}

func (c *commentCLI) cmdScopes(args []string) int {
	pf, err := parseFlags(args, []string{"as", "sort", "limit", "offset", "match"}, []string{"json", "jsonl", "empty", "prune", "dry-run", "reverse"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment scopes: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["jsonl"] && pf.bools["json"] {
		fmt.Fprintln(c.stderr, "diffwalk comment scopes: --jsonl cannot be combined with --json")
		return 2
	}
	prune := pf.bools["prune"]
	if prune {
		if pf.bools["jsonl"] {
			fmt.Fprintln(c.stderr, "diffwalk comment scopes: --jsonl only applies when listing (not with --prune)")
			return 2
		}
		if _, ok := pf.values["sort"]; ok {
			fmt.Fprintln(c.stderr, "diffwalk comment scopes: --sort only applies when listing (not with --prune)")
			return 2
		}
		if pf.bools["reverse"] {
			fmt.Fprintln(c.stderr, "diffwalk comment scopes: --reverse only applies when listing (not with --prune)")
			return 2
		}
		for _, f := range []string{"limit", "offset"} {
			if _, ok := pf.values[f]; ok {
				fmt.Fprintf(c.stderr, "diffwalk comment scopes: --%s only applies when listing (not with --prune)\n", f)
				return 2
			}
		}
	}
	if !prune {
		if _, ok := pf.values["as"]; ok {
			fmt.Fprintln(c.stderr, "diffwalk comment scopes: --as only applies with --prune")
			return 2
		}
		if pf.bools["dry-run"] {
			fmt.Fprintln(c.stderr, "diffwalk comment scopes: --dry-run only applies with --prune")
			return 2
		}
		if len(pf.pos) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk comment scopes: unexpected argument %q\n", pf.pos[0])
			return 2
		}
	}
	sortKey, err := cliSortKey(pf.values["sort"], cliScopeSortKeys)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment scopes: %v\n", err)
		return 2
	}
	limit, offset, pageOK := parsePageFlags(c.stderr, "comment scopes", pf)
	if !pageOK {
		return 2
	}
	_, hasLimit := pf.values["limit"]
	_, hasOffset := pf.values["offset"]
	var actor store.Actor
	if prune {
		var ok bool
		actor, ok = requireActor(c, pf)
		if !ok {
			return 2
		}
	}
	var db *store.DB
	var ok bool
	if prune && !pf.bools["dry-run"] {
		_, db, ok = c.openRepoDB()
	} else {
		_, db, ok = c.openRepoDBReadOnly()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	scopes := db.ListScopes()
	scopes = filterScopesByQuery(scopes, pf.values["match"])
	if prune {
		return c.pruneScopes(pf, db, scopes, actor)
	}
	if pf.bools["empty"] {
		kept := scopes[:0]
		for _, si := range scopes {
			if scopeIsEmpty(si) {
				kept = append(kept, si)
			}
		}
		scopes = kept
	}
	sortScopes(scopes, sortKey, pf.bools["reverse"])
	allBeforePage := scopes
	paged := hasLimit || hasOffset
	scopes = pageRows(scopes, offset, limit)
	if pf.bools["json"] {
		out := make([]cliScope, 0, len(scopes))
		for _, si := range scopes {
			out = append(out, cliScope{
				Key: si.Key, Mode: si.Mode, Kind: si.Kind, Base: si.BaseCommit,
				Comments: si.Comments, Bookmarks: si.Bookmarks, Marks: si.Marks, UpdatedAt: timeVal(si.UpdatedAt),
			})
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment scopes: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, si := range scopes {
			if err := enc.Encode(cliScope{
				Key: si.Key, Mode: si.Mode, Kind: si.Kind, Base: si.BaseCommit,
				Comments: si.Comments, Bookmarks: si.Bookmarks, Marks: si.Marks, UpdatedAt: timeVal(si.UpdatedAt),
			}); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment scopes: %v\n", err)
				return 1
			}
		}
		return 0
	}
	if len(scopes) == 0 {
		// Paging an existing list past its end is not the same as an empty
		// store: say the page is empty instead of claiming no scopes exist.
		pagedAway := paged && len(allBeforePage) > 0
		switch {
		case pf.bools["empty"] && pagedAway:
			fmt.Fprintln(c.stdout, "no empty scopes on this page")
		case pf.bools["empty"]:
			fmt.Fprintln(c.stdout, "no empty scopes")
		case pagedAway:
			fmt.Fprintln(c.stdout, "no scopes on this page")
		default:
			fmt.Fprintln(c.stdout, "no stored scopes")
		}
		return 0
	}
	for _, si := range scopes {
		kind := nonEmpty(si.Kind, "-")
		mode := nonEmpty(si.Mode, "-")
		base := "-"
		if isHexRef(si.BaseCommit) {
			base = si.BaseCommit[:min(8, len(si.BaseCommit))]
		}
		updated := timeVal(si.UpdatedAt)
		if updated == "" {
			updated = "-"
		}
		noun := "comments"
		if si.Comments == 1 {
			noun = "comment"
		}
		books := ""
		if si.Bookmarks > 0 {
			books = fmt.Sprintf("  %d %s", si.Bookmarks, pluralize(si.Bookmarks, "bookmark"))
		}
		fmt.Fprintf(c.stdout, "%s  [%s]  %s  base %s  %d %s%s  updated %s\n",
			si.Key, kind, mode, base, si.Comments, noun, books, updated)
	}
	return 0
}

// pruneScopes removes empty scopes selected by `scopes --prune`. With
// positional keys only those scopes are considered (a key that still carries
// comments rejects the whole batch before anything is deleted); without keys
// every empty scope is selected.
func (c *commentCLI) pruneScopes(pf parsedFlags, db *store.DB, all []store.ScopeInfo, actor store.Actor) int {
	byKey := make(map[string]store.ScopeInfo, len(all))
	for _, si := range all {
		byKey[si.Key] = si
	}
	var selected []store.ScopeInfo
	if len(pf.pos) > 0 {
		for _, k := range pf.pos {
			if strings.TrimSpace(k) == "" {
				fmt.Fprintln(c.stderr, "diffwalk comment scopes: --prune scope key needs a value")
				return 2
			}
		}
		seen := map[string]bool{}
		for _, k := range pf.pos {
			if seen[k] {
				continue
			}
			seen[k] = true
			si, ok := byKey[k]
			if !ok {
				// Unknown keys are a no-op: nothing to remove.
				continue
			}
			if !scopeIsEmpty(si) {
				fmt.Fprintf(c.stderr, "diffwalk comment scopes: scope %q still has %s; --prune only removes empty scopes (nothing deleted)\n",
					k, scopeContentSummary(si))
				return 2
			}
			selected = append(selected, si)
		}
	} else {
		for _, si := range all {
			if scopeIsEmpty(si) {
				selected = append(selected, si)
			}
		}
	}
	keys := make([]string, 0, len(selected))
	for _, si := range selected {
		keys = append(keys, si.Key)
	}
	dryRun := pf.bools["dry-run"]
	if len(keys) > 0 && !dryRun {
		if _, err := db.DeleteScopes(keys); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment scopes: %v\n", err)
			return 1
		}
		// Report only keys that are actually gone (a concurrent prune may
		// have removed some between ListScopes and DeleteScopes).
		left := map[string]bool{}
		for _, si := range db.ListScopes() {
			left[si.Key] = true
		}
		gone := keys[:0]
		for _, k := range keys {
			if !left[k] {
				gone = append(gone, k)
			}
		}
		keys = gone
	}
	if pf.bools["json"] {
		if keys == nil {
			keys = []string{}
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(cliScopePruneResult{Action: "pruned", Scope: "", Scopes: keys, Count: len(keys), DryRun: dryRun}); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment scopes: %v\n", err)
			return 1
		}
		return 0
	}
	if len(keys) == 0 {
		fmt.Fprintln(c.stdout, "no empty scopes")
		return 0
	}
	for _, k := range keys {
		if dryRun {
			fmt.Fprintf(c.stdout, "%s would be pruned by %s\n", k, actor.Name)
		} else {
			fmt.Fprintf(c.stdout, "%s pruned by %s\n", k, actor.Name)
		}
	}
	return 0
}

func pluralize(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

func (c *commentCLI) cmdShow(args []string) int {
	pf, err := parseFlags(args, []string{"scope", "base", "head", "compare"}, []string{"json", "jsonl"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment show: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["jsonl"] && pf.bools["json"] {
		fmt.Fprintln(c.stderr, "diffwalk comment show: --jsonl cannot be combined with --json")
		return 2
	}
	ids := splitIDArgs(pf.pos)
	if len(ids) == 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment show: need at least one comment id")
		return 2
	}
	repo, db, ok := c.openRepoDBReadOnly()
	if !ok {
		return 1
	}
	defer db.Close()
	// Validate every id up front so a missing one never leaves partial output.
	cms := make([]comment.Comment, 0, len(ids))
	scopes := make([]string, 0, len(ids))
	for _, id := range ids {
		cm, err := db.GetComment(id)
		if err != nil {
			return c.failLookup(err, id)
		}
		commentScope, err := db.CommentScope(cm.ID)
		if err != nil {
			return c.failLookup(err, id)
		}
		cms = append(cms, cm)
		scopes = append(scopes, commentScope)
	}
	var spec scopeSpec
	if sc := pf.values["scope"]; sc != "" {
		spec = scopeFromFlag(repo, db, sc)
	} else {
		spec, err = deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment show: %v\n", err)
			return 1
		}
	}
	// Outdated state is known only for comments in the evaluated scope; load
	// that scope's comments once and reuse the snapshot for every matching
	// id. A comment missing from the snapshot (deleted concurrently or a
	// failed load that returned an empty map) is reported as outdated
	// unknown instead of a definitive false.
	var evalComments map[string]map[string]comment.Comment
	var evalOutdated map[string]map[string]bool
	evalKnown, evalLoaded, evalLoadedOK := false, false, false
	outdatedFor := func(path, id, commentScope string) (bool, bool) {
		if commentScope != spec.key {
			return false, true
		}
		if !evalLoaded {
			if scoped, err := db.LoadCommentsChecked(spec.key); err == nil {
				evalComments = scoped
				evalLoadedOK = true
				evalOutdated, evalKnown = outdatedMap(spec, evalComments)
			}
			evalLoaded = true
		}
		if !evalLoadedOK || !evalKnown {
			return false, true
		}
		if _, ok := evalComments[path][id]; !ok {
			return false, true
		}
		return evalOutdated[path][id], false
	}
	if pf.bools["json"] || pf.bools["jsonl"] {
		out := make([]cliComment, 0, len(cms))
		for i, cm := range cms {
			outdated, outdatedUnknown := outdatedFor(cm.Path, cm.ID, scopes[i])
			out = append(out, toCLIComment(cm, scopes[i], outdated, outdatedUnknown))
		}
		enc := json.NewEncoder(c.stdout)
		if pf.bools["jsonl"] {
			for _, cc := range out {
				if err := enc.Encode(cc); err != nil {
					fmt.Fprintf(c.stderr, "diffwalk comment show: %v\n", err)
					return 1
				}
			}
			return 0
		}
		enc.SetIndent("", "  ")
		var payload any = out
		if len(out) == 1 {
			payload = out[0]
		}
		if err := enc.Encode(payload); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment show: %v\n", err)
			return 1
		}
		return 0
	}
	for i, cm := range cms {
		if i > 0 {
			fmt.Fprintln(c.stdout)
		}
		outdated, _ := outdatedFor(cm.Path, cm.ID, scopes[i])
		status := "open"
		if cm.Resolved {
			status = "resolved"
			if cm.ResolvedBy != "" {
				status += " by " + cm.ResolvedBy + " (" + string(cm.ResolvedSource) + ")"
			}
			if cm.ResolvedAt != nil {
				status += " at " + timeStr(cm.ResolvedAt)
			}
		}
		if outdated {
			status += " (outdated)"
		}
		fmt.Fprintf(c.stdout, "id: %s\n", cm.ID)
		fmt.Fprintf(c.stdout, "scope: %s\n", scopes[i])
		fmt.Fprintf(c.stdout, "path: %s  (%s)\n", cm.Path, comment.LocationShort(&cm))
		fmt.Fprintf(c.stdout, "status: %s\n", status)
		if cm.Quote != "" {
			fmt.Fprintf(c.stdout, "quote: %s\n", cm.Quote)
		}
		fmt.Fprintln(c.stdout, "messages:")
		for _, m := range cm.Messages {
			fmt.Fprintf(c.stdout, "  #%d %s [%s] %s\n", m.Seq, m.Author, m.Source, timeVal(m.CreatedAt))
			for _, ln := range strings.Split(strings.TrimRight(m.Body, "\n"), "\n") {
				fmt.Fprintf(c.stdout, "    %s\n", ln)
			}
		}
	}
	return 0
}

func (c *commentCLI) failLookup(err error, id string) int {
	if errors.Is(err, store.ErrCommentNotFound) {
		fmt.Fprintf(c.stderr, "diffwalk comment: comment %q not found in this repository\n", id)
	} else {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
	}
	return 1
}

// commentStatusLabel is the open/resolved word used in reply/edit previews.
func commentStatusLabel(resolved bool) string {
	if resolved {
		return "resolved"
	}
	return "open"
}

// messageMissingFor builds the same *store.MessageNotFoundError a real edit
// returns when seq is not in the thread's messages.
func messageMissingFor(cm comment.Comment, seq int) *store.MessageNotFoundError {
	maxSeq := 0
	for _, m := range cm.Messages {
		if m.Seq > maxSeq {
			maxSeq = m.Seq
		}
	}
	return &store.MessageNotFoundError{ID: cm.ID, Seq: seq, Count: len(cm.Messages), MaxSeq: maxSeq}
}

// simulateReply returns cm with a reply appended (next seq after the highest
// message) and the --resolve/--reopen state applied, plus the new seq. The
// input comment is copied, so callers can reuse the original.
func simulateReply(cm comment.Comment, body string, actor store.Actor, resolve, reopen bool) (comment.Comment, int) {
	maxSeq := 0
	for _, m := range cm.Messages {
		if m.Seq > maxSeq {
			maxSeq = m.Seq
		}
	}
	seq := maxSeq + 1
	msgs := make([]comment.Message, len(cm.Messages), len(cm.Messages)+1)
	copy(msgs, cm.Messages)
	msgs = append(msgs, comment.Message{Seq: seq, Author: actor.Name, Source: actor.Source, Body: body})
	cm.Messages = msgs
	if resolve {
		// A real resolve stamps the resolution time; the preview carries no
		// timestamps, so zero it rather than keeping a previous resolve's time.
		cm.Resolved = true
		cm.ResolvedBy = actor.Name
		cm.ResolvedSource = actor.Source
		cm.ResolvedAt = nil
		cm.UpdatedAt = time.Time{}
	} else if reopen {
		cm.Resolved = false
		cm.ResolvedBy = ""
		cm.ResolvedSource = ""
		cm.ResolvedAt = nil
		cm.UpdatedAt = time.Time{}
	}
	return cm, seq
}

// cmdEdit replaces a comment message in place: the root message by default
// (seq 1), or reply message --seq N (N >= 2). The id, anchor, other messages
// and resolved state are kept.
func (c *commentCLI) cmdEdit(args []string) int {
	pf, err := parseFlags(args, []string{"as", "message", "seq"}, []string{"json", "stdin", "dry-run"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment edit: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["stdin"] {
		return c.cmdEditBatch(pf)
	}
	if len(pf.pos) != 1 {
		fmt.Fprintf(c.stderr, "diffwalk comment edit: need exactly one comment id\n")
		return 2
	}
	if _, ok := requireActor(c, pf); !ok {
		return 2
	}
	seq := 1
	if raw, has := pf.values["seq"]; has {
		n, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || n < 1 {
			fmt.Fprintf(c.stderr, "diffwalk comment edit: --seq must be a positive message number (got %q)\n", raw)
			return 2
		}
		seq = n
	}
	msg, has := pf.values["message"]
	if !has {
		fmt.Fprintln(c.stderr, "diffwalk comment edit: --message is required")
		return 2
	}
	if msg == "-" {
		b, err := io.ReadAll(c.stdin)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment edit: read stdin: %v\n", err)
			return 1
		}
		msg = string(b)
	}
	body := strings.TrimSpace(msg)
	if body == "" {
		fmt.Fprintln(c.stderr, "diffwalk comment edit: comment message is empty")
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	var ok bool
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	if dryRun {
		// Preview only: the comment and message seq must exist (same errors as
		// a real edit), nothing is written.
		cm, err := db.GetComment(pf.pos[0])
		if err != nil {
			return c.failLookup(err, pf.pos[0])
		}
		replaced := false
		for i := range cm.Messages {
			if cm.Messages[i].Seq == seq {
				cm.Messages[i].Body = body
				replaced = true
				break
			}
		}
		if !replaced {
			msgMissing := messageMissingFor(cm, seq)
			fmt.Fprintf(c.stderr, "diffwalk comment edit: %v\n", msgMissing)
			return 2
		}
		if pf.bools["json"] {
			return c.encodeCLIComment(repo, db, cm, "edit")
		}
		fmt.Fprintf(c.stdout, "%s would be edited (message %d, %s)\n", cm.ID, seq, commentStatusLabel(cm.Resolved))
		return 0
	}
	var cm comment.Comment
	if seq == 1 {
		cm, err = db.UpdateRoot(pf.pos[0], body)
	} else {
		cm, err = db.UpdateMessage(pf.pos[0], seq, body)
	}
	if err != nil {
		var msgMissing *store.MessageNotFoundError
		if errors.As(err, &msgMissing) {
			fmt.Fprintf(c.stderr, "diffwalk comment edit: %v\n", msgMissing)
			return 2
		}
		return c.failLookup(err, pf.pos[0])
	}
	if pf.bools["json"] {
		return c.encodeCLIComment(repo, db, cm, "edit")
	}
	status := "open"
	if cm.Resolved {
		status = "resolved"
	}
	fmt.Fprintf(c.stdout, "edited %s (message %d, %s)\n", cm.ID, seq, status)
	return 0
}

// diffLineAnchor is one line of a raw unified diff with its source anchors.
type diffLineAnchor struct {
	old, new int
	quote    string
}

// parseHunkStart parses an "@@ -a,b +c,d @@" header into the old and new
// starting line numbers and line counts. A missing comma count means one
// line; a starting line of 0 is kept as 0 (a pure insertion or deletion
// range).
func parseHunkStart(header string) (oldStart, oldCount, newStart, newCount int) {
	// header starts with "@@ -"
	rest := strings.TrimPrefix(header, "@@")
	fields := strings.Fields(rest)
	if len(fields) < 2 {
		return 0, 0, 0, 0
	}
	parse := func(s string, sign byte) (int, int) {
		s = strings.TrimPrefix(s, string(sign))
		count := 1
		if i := strings.IndexByte(s, ','); i >= 0 {
			if n, err := strconv.Atoi(s[i+1:]); err == nil {
				count = n
			}
			s = s[:i]
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return 0, 0
		}
		return n, count
	}
	os, oc := parse(fields[0], '-')
	ns, nc := parse(fields[1], '+')
	return os, oc, ns, nc
}

// parseUnifiedDiffAnchors maps every commentable line of a raw unified diff
// to its old/new anchors and full source text (prefix removed, trailing "\r"
// stripped, tabs and trailing spaces kept). It matches the UI's raw-diff
// anchor rules: context lines carry both sides, additions only new, deletions
// only old (a modified line is two rows: its "-" row anchors the old side and
// its "+" row anchors the new side).
//
// Hunk header counts bound each hunk so a following file block's "---"/"+++"
// headers are not read as source lines.
func parseUnifiedDiffAnchors(raw string) []diffLineAnchor {
	if raw == "" {
		return nil
	}
	var out []diffLineAnchor
	oldLine, newLine := 0, 0
	oldLeft, newLeft := 0, 0
	oldCount, newCount := 0, 0
	inHunk := false
	for _, ln := range strings.Split(raw, "\n") {
		ln = strings.TrimSuffix(ln, "\r")
		if strings.HasPrefix(ln, "@@") {
			oldLine, oldCount, newLine, newCount = parseHunkStart(ln)
			oldLeft, newLeft = oldCount, newCount
			inHunk = true
			continue
		}
		// Stop at the hunk's counts: a later file block's "---"/"+++"
		// headers would otherwise look like deleted/added lines.
		if !inHunk || (oldLeft <= 0 && newLeft <= 0) {
			inHunk = false
			continue
		}
		if strings.HasPrefix(ln, `\`) {
			continue
		}
		if ln == "" {
			// git omits the leading space of an empty context line when
			// diff.suppressBlankEmpty is set; it still consumes both sides.
			if oldLeft > 0 && newLeft > 0 {
				out = append(out, diffLineAnchor{old: oldLine, new: newLine})
				oldLine++
				newLine++
				oldLeft--
				newLeft--
			}
			continue
		}
		switch ln[0] {
		case '+':
			out = append(out, diffLineAnchor{new: newLine, quote: ln[1:]})
			newLine++
			newLeft--
		case '-':
			out = append(out, diffLineAnchor{old: oldLine, quote: ln[1:]})
			oldLine++
			oldLeft--
		case ' ':
			out = append(out, diffLineAnchor{old: oldLine, new: newLine, quote: ln[1:]})
			oldLine++
			newLine++
			oldLeft--
			newLeft--
		}
	}
	return out
}

// lineTarget is the resolved anchor of one diff line: the changed file, its
// old/new source anchors, the full line text and the anchor-side blob hash.
type lineTarget struct {
	old   int
	new   int
	quote string
	blob  string
}

// resolveLineTarget resolves a --path/--new/--old selection against the
// current range's change set and raw diff. Errors are written to c.stderr
// with the subcommand prefix; ok is false on failure.
func (c *commentCLI) resolveLineTarget(sub string, repo *git.Repository, spec scopeSpec, path string, hasNew bool, lineNum int) (lineTarget, bool) {
	files, err := repo.ListChanged(spec.mode, spec.baseRev, spec.head.Rev(), nil)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
		return lineTarget{}, false
	}
	var target *diff.FileEntry
	for i := range files {
		if files[i].Path == path {
			target = &files[i]
			break
		}
	}
	if target == nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: path %q is not in the change set\n", sub, path)
		return lineTarget{}, false
	}
	raw, err := repo.FileDiff(spec.mode, spec.baseRev, spec.head.Rev(), path, target.OldPath, false)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
		return lineTarget{}, false
	}
	anchors := parseUnifiedDiffAnchors(raw)
	var hit lineTarget
	found := false
	for _, a := range anchors {
		if hasNew {
			if a.new == lineNum {
				hit = lineTarget{old: a.old, new: a.new, quote: a.quote}
				found = true
				break
			}
		} else if a.old == lineNum {
			hit = lineTarget{old: a.old, new: a.new, quote: a.quote}
			found = true
			break
		}
	}
	if !found {
		side := "new"
		if !hasNew {
			side = "old"
		}
		fmt.Fprintf(c.stderr, "diffwalk comment %s: line %s:%d is not in this file's diff\n", sub, side, lineNum)
		return lineTarget{}, false
	}
	blobPath, blobRev := path, spec.head.Rev()
	if hit.new <= 0 {
		blobRev = spec.base
		blobPath = target.OldPath
		if blobPath == "" {
			blobPath = path
		}
	}
	hit.blob = repo.Fingerprints(blobRev, []string{blobPath})[blobPath]
	return hit, true
}

// commentBatchLine is one JSONL row of `comment add --stdin`. Line is the
// 1-based input line number for error messages (filled by parseCommentBatch).
type commentBatchLine struct {
	Line       int    `json:"-"`
	Path       string `json:"path"`
	New        *int   `json:"new,omitempty"`
	Old        *int   `json:"old,omitempty"`
	Message    string `json:"message,omitempty"`
	HasMessage bool   `json:"-"`
}

// UnmarshalJSON decodes a batch row and records whether the message key was
// present, so an explicit blank "message": "  " is an error instead of
// silently falling back to the --message default.
func (l *commentBatchLine) UnmarshalJSON(data []byte) error {
	type plain commentBatchLine
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	if _, ok := raw["message"]; ok {
		p.HasMessage = true
	}
	*l = commentBatchLine(p)
	return nil
}

// commentBatchItem is one validated row: the resolved diff anchor plus the
// comment body to create.
type commentBatchItem struct {
	line int
	path string
	hit  lineTarget
	body string
}

// batchAnchors caches the change list and per-file diff anchors for one
// `comment add --stdin` batch so a batch does not re-read the change list or
// re-run the file diff for every row.
type batchAnchors struct {
	repo    *git.Repository
	spec    scopeSpec
	files   []diff.FileEntry
	anchors map[string][]diffLineAnchor
	blobs   map[string]string
}

// resolveBatchLineTarget resolves a batch row's line to its diff anchor using
// the cached change list and per-file diff, with the same error messages as
// resolveLineTarget.
func (c *commentCLI) resolveBatchLineTarget(sub, prefix string, b *batchAnchors, path string, hasNew bool, lineNum int) (lineTarget, bool) {
	var target *diff.FileEntry
	for i := range b.files {
		if b.files[i].Path == path {
			target = &b.files[i]
			break
		}
	}
	if target == nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %spath %q is not in the change set\n", sub, prefix, path)
		return lineTarget{}, false
	}
	anchors, cached := b.anchors[path]
	if !cached {
		raw, err := b.repo.FileDiff(b.spec.mode, b.spec.baseRev, b.spec.head.Rev(), path, target.OldPath, false)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: %s%v\n", sub, prefix, err)
			return lineTarget{}, false
		}
		anchors = parseUnifiedDiffAnchors(raw)
		b.anchors[path] = anchors
	}
	var hit lineTarget
	found := false
	for _, a := range anchors {
		if hasNew {
			if a.new == lineNum {
				hit = lineTarget{old: a.old, new: a.new, quote: a.quote}
				found = true
				break
			}
		} else if a.old == lineNum {
			hit = lineTarget{old: a.old, new: a.new, quote: a.quote}
			found = true
			break
		}
	}
	if !found {
		side := "new"
		if !hasNew {
			side = "old"
		}
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %sline %s:%d is not in this file's diff\n", sub, prefix, side, lineNum)
		return lineTarget{}, false
	}
	blobPath, blobRev := path, b.spec.head.Rev()
	if hit.new <= 0 {
		blobRev = b.spec.base
		blobPath = target.OldPath
		if blobPath == "" {
			blobPath = path
		}
	}
	blobKey := blobRev + "\x00" + blobPath
	blob, ok := b.blobs[blobKey]
	if !ok {
		blob = b.repo.Fingerprints(blobRev, []string{blobPath})[blobPath]
		b.blobs[blobKey] = blob
	}
	hit.blob = blob
	return hit, true
}

// decodeJSONLine decodes exactly one JSON value from raw and rejects any
// trailing content after it. A plain Decoder.Decode would silently ignore a
// second concatenated object or trailing junk on the same line, dropping a
// batch row without an error.
func decodeJSONLine(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("unexpected trailing content")
	}
	return nil
}

// parseCommentBatch decodes JSONL rows, skipping blank lines, and validates
// each row's fields (path, new|old, message). It returns the parsed rows and
// a human-readable error naming the 1-based input line.
func parseCommentBatch(data, defaultMsg string) ([]commentBatchLine, error) {
	lines := strings.Split(data, "\n")
	out := make([]commentBatchLine, 0, len(lines))
	for i, raw := range lines {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		var row commentBatchLine
		if err := decodeJSONLine([]byte(raw), &row); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON: %v", i+1, err)
		}
		row.Line = i + 1
		if strings.TrimSpace(row.Path) == "" {
			return nil, fmt.Errorf("line %d: path is required", i+1)
		}
		if (row.New == nil) == (row.Old == nil) {
			return nil, fmt.Errorf("line %d: need exactly one of new or old", i+1)
		}
		if row.New != nil && *row.New <= 0 {
			return nil, fmt.Errorf("line %d: new needs a positive line number", i+1)
		}
		if row.Old != nil && *row.Old <= 0 {
			return nil, fmt.Errorf("line %d: old needs a positive line number", i+1)
		}
		if row.HasMessage && strings.TrimSpace(row.Message) == "" {
			return nil, fmt.Errorf("line %d: message is empty", i+1)
		}
		if strings.TrimSpace(row.Message) == "" {
			row.Message = defaultMsg
		}
		if strings.TrimSpace(row.Message) == "" {
			return nil, fmt.Errorf("line %d: message is required (in the row or --message)", i+1)
		}
		out = append(out, row)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no comments on standard input")
	}
	return out, nil
}

// cmdAddBatch creates one comment per JSONL row from standard input. Every
// row is validated before anything is written; a conflict in any row aborts
// the whole batch, and a failed write rolls back the rows already created.
func (c *commentCLI) cmdAddBatch(pf parsedFlags) int {
	if msg, has := pf.values["message"]; has && msg == "-" {
		fmt.Fprintln(c.stderr, "diffwalk comment add: --stdin cannot be combined with --message -")
		return 2
	}
	if _, hasNew := pf.values["new"]; hasNew {
		fmt.Fprintln(c.stderr, "diffwalk comment add: --stdin cannot be combined with --new or --old")
		return 2
	}
	if _, hasOld := pf.values["old"]; hasOld {
		fmt.Fprintln(c.stderr, "diffwalk comment add: --stdin cannot be combined with --new or --old")
		return 2
	}
	if _, hasPath := pf.values["path"]; hasPath {
		fmt.Fprintln(c.stderr, "diffwalk comment add: --stdin cannot be combined with --path")
		return 2
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	if c.rejectExplicitScope("add", pf) {
		return 1
	}
	if c.stdin == nil {
		fmt.Fprintln(c.stderr, "diffwalk comment add: --stdin needs a standard input stream")
		return 2
	}
	data, err := io.ReadAll(c.stdin)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: read stdin: %v\n", err)
		return 1
	}
	rows, err := parseCommentBatch(string(data), pf.values["message"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
		return 1
	}
	existing, err := db.LoadCommentsChecked(spec.key)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
		return 1
	}
	// The change list, per-file diff anchors and blob hashes are computed once
	// for the whole batch instead of once per row.
	files, err := repo.ListChanged(spec.mode, spec.baseRev, spec.head.Rev(), nil)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
		return 1
	}
	batch := &batchAnchors{repo: repo, spec: spec, files: files, anchors: map[string][]diffLineAnchor{}, blobs: map[string]string{}}
	items := make([]commentBatchItem, 0, len(rows))
	// seen keys every row by its resolved physical anchor (comment.AnchorKey
	// uses the new side when present, else the old side, so a new-side and an
	// old-side row on the same context line collide on the same key).
	seen := map[string]int{}
	for _, row := range rows {
		hasNew := row.New != nil
		lineNum := 0
		if hasNew {
			lineNum = *row.New
		} else {
			lineNum = *row.Old
		}
		hit, ok := c.resolveBatchLineTarget("add", "", batch, row.Path, hasNew, lineNum)
		if !ok {
			return 1
		}
		key := row.Path + "\x00" + comment.AnchorKey(hit.old, hit.new)
		if prev, dup := seen[key]; dup {
			fmt.Fprintf(c.stderr, "diffwalk comment add: line %d: duplicate anchor %s %s (already on line %d)\n", row.Line, row.Path, comment.LocationShort(&comment.Comment{Old: hit.old, New: hit.new}), prev)
			return 2
		}
		seen[key] = row.Line
		if cid, outdated, resolved, loc, conflict := anchorConflict(spec, existing, row.Path, hit.old, hit.new); conflict {
			fmt.Fprintf(c.stderr, "diffwalk comment add: line %d: ", row.Line)
			c.reportAnchorConflict("add", fmt.Sprintf("; use reply %s --as ... (or edit/resolve)", cid), cid, outdated, resolved, loc)
			return 1
		}
		items = append(items, commentBatchItem{line: row.Line, path: row.Path, hit: hit, body: strings.TrimSpace(row.Message)})
	}
	if dryRun {
		// Preview only: every row validated above; report one would-add line
		// per row in input order without creating anything.
		if pf.bools["json"] {
			out := make([]cliComment, 0, len(items))
			for _, it := range items {
				out = append(out, previewCLIComment(spec.key, it.path, it.hit.old, it.hit.new, it.hit.quote, it.hit.blob, it.body, actor))
			}
			enc := json.NewEncoder(c.stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(out); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
				return 1
			}
			return 0
		}
		for _, it := range items {
			fmt.Fprintf(c.stdout, "would add (%s %s, open)\n", it.path, comment.LocationShort(&comment.Comment{Old: it.hit.old, New: it.hit.new}))
		}
		return 0
	}
	created := make([]comment.Comment, 0, len(items))
	for _, it := range items {
		cm, err := db.CreateComment(store.NewComment{
			Scope: spec.key, Mode: spec.mode.String(), Kind: spec.kind, Base: spec.base,
			Path: it.path, Old: it.hit.old, New: it.hit.new, Quote: it.hit.quote, Blob: it.hit.blob, Body: it.body,
		}, actor)
		if err != nil {
			ids := make([]string, 0, len(created))
			for _, c0 := range created {
				ids = append(ids, c0.ID)
			}
			if len(ids) > 0 {
				if _, _, rerr := db.DeleteCommentsMany(ids); rerr != nil {
					fmt.Fprintf(c.stderr, "diffwalk comment add: rollback failed for %s: %v\n", strings.Join(ids, ", "), rerr)
				}
			}
			fmt.Fprintf(c.stderr, "diffwalk comment add: line %d: %v\n", it.line, err)
			return 1
		}
		created = append(created, cm)
	}
	if pf.bools["json"] {
		out := make([]cliComment, 0, len(created))
		for _, cm := range created {
			out = append(out, toCLIComment(cm, spec.key, false, false))
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
			return 1
		}
		return 0
	}
	for _, cm := range created {
		fmt.Fprintf(c.stdout, "added %s (%s %s, open)\n", cm.ID, cm.Path, comment.LocationShort(&cm))
	}
	return 0
}

// anchorToken takes the shared --path/--new/--old flags and returns the
// path, whether --new was chosen and the positive line number. Usage errors
// are written with the subcommand prefix and reported as ok=false.
func (c *commentCLI) anchorToken(sub string, pf parsedFlags) (path string, hasNew bool, lineNum int, ok bool) {
	path = pf.values["path"]
	if path == "" {
		fmt.Fprintln(c.stderr, "diffwalk comment "+sub+": --path is required")
		return "", false, 0, false
	}
	newStr, hasNewV := pf.values["new"]
	oldStr, hasOldV := pf.values["old"]
	if hasNewV && hasOldV {
		fmt.Fprintln(c.stderr, "diffwalk comment "+sub+": --new and --old are mutually exclusive")
		return "", false, 0, false
	}
	if !hasNewV && !hasOldV {
		fmt.Fprintln(c.stderr, "diffwalk comment "+sub+": need --new N or --old N")
		return "", false, 0, false
	}
	if hasNewV {
		n, err := strconv.Atoi(strings.TrimSpace(newStr))
		if err != nil || n <= 0 {
			fmt.Fprintln(c.stderr, "diffwalk comment "+sub+": --new needs a positive line number")
			return "", false, 0, false
		}
		return path, true, n, true
	}
	n, err := strconv.Atoi(strings.TrimSpace(oldStr))
	if err != nil || n <= 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment "+sub+": --old needs a positive line number")
		return "", false, 0, false
	}
	return path, false, n, true
}

// rejectExplicitScope reports the add/move refusal of an explicit --scope
// key (their line targets come from the work tree's diff).
func (c *commentCLI) rejectExplicitScope(sub string, pf parsedFlags) bool {
	if _, ok := pf.values["scope"]; !ok {
		return false
	}
	fmt.Fprintln(c.stderr, "diffwalk comment "+sub+": cannot tell the change set for an explicit --scope; drop --scope (or pass --base/--head instead)")
	return true
}

// anchorConflict finds another comment on path anchored to (old, new),
// excluding ids in exclude; it returns the conflicting comment's id, whether
// it is outdated and whether it is resolved, plus a location label. conflict
// is false when no other comment occupies the anchor.
func anchorConflict(spec scopeSpec, existing map[string]map[string]comment.Comment, path string, old, new int, exclude ...string) (id string, outdated, resolved bool, loc string, conflict bool) {
	key := comment.AnchorKey(old, new)
	outdatedMapV, known := outdatedMap(spec, existing)
	loc = comment.LocationShort(&comment.Comment{Old: old, New: new})
	for _, ex := range existing[path] {
		if comment.AnchorKey(ex.Old, ex.New) != key {
			continue
		}
		skip := false
		for _, x := range exclude {
			if ex.ID == x {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		return ex.ID, known && outdatedMapV[path][ex.ID], ex.Resolved, loc, true
	}
	return "", false, false, loc, false
}

// reportAnchorConflict writes the shared add/move anchor-conflict message:
// an active comment suggests reply, an outdated one suggests removing it
// first (resolve only when unresolved, delete for resolved outdated).
func (c *commentCLI) reportAnchorConflict(sub, action string, id string, outdated, resolved bool, loc string) {
	switch {
	case outdated && resolved:
		fmt.Fprintf(c.stderr, "diffwalk comment %s: line %s has a resolved outdated comment %s; delete it (comment delete %s, or the TUI m mode) first\n", sub, loc, id, id)
	case outdated:
		fmt.Fprintf(c.stderr, "diffwalk comment %s: line %s has an outdated comment %s; resolve or delete it (comment resolve/delete %s, or the TUI m mode) first\n", sub, loc, id, id)
	default:
		fmt.Fprintf(c.stderr, "diffwalk comment %s: line %s already has comment %s%s\n", sub, loc, id, action)
	}
}

// cmdMove reattaches an existing comment in the derived range to a target
// diff line, keeping its id, messages and resolved state.
func (c *commentCLI) cmdMove(args []string) int {
	const sub = "move"
	pf, err := parseFlags(args, []string{"path", "new", "old", "as", "scope", "base", "head", "compare"}, []string{"json", "stdin", "dry-run"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["stdin"] {
		return c.cmdMoveBatch(pf)
	}
	if len(pf.pos) != 1 {
		fmt.Fprintln(c.stderr, "diffwalk comment move: need exactly one comment id")
		return 2
	}
	id := pf.pos[0]
	path, hasNew, lineNum, ok := c.anchorToken(sub, pf)
	if !ok {
		return 2
	}
	if _, ok := requireActor(c, pf); !ok {
		return 2
	}
	if c.rejectExplicitScope(sub, pf) {
		return 1
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
		return 1
	}
	cm, err := db.GetComment(id)
	if err != nil {
		return c.failLookup(err, id)
	}
	commentScope, err := db.CommentScope(cm.ID)
	if err != nil {
		return c.failLookup(err, id)
	}
	if commentScope != spec.key {
		fmt.Fprintf(c.stderr, "diffwalk comment move: comment %s belongs to scope %s, not the current scope %s\n", id, commentScope, spec.key)
		return 1
	}
	hit, ok := c.resolveLineTarget(sub, repo, spec, path, hasNew, lineNum)
	if !ok {
		return 1
	}
	existing, err := db.LoadCommentsChecked(spec.key)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
		return 1
	}
	if cid, outdated, resolved, loc, conflict := anchorConflict(spec, existing, path, hit.old, hit.new, id); conflict {
		c.reportAnchorConflict("move", "", cid, outdated, resolved, loc)
		return 1
	}
	if dryRun {
		// Preview only: all validation passed; output the current comment
		// (anchor still at its old place, outdated state as show --json
		// reports it) without writing.
		if pf.bools["json"] {
			return c.encodeCLIComment(repo, db, cm, sub)
		}
		fmt.Fprintf(c.stdout, "would move %s (%s %s)\n", cm.ID, cm.Path, comment.LocationShort(&cm))
		return 0
	}
	updated, err := db.UpdateAnchor(id, path, hit.old, hit.new, hit.quote, hit.blob)
	if err != nil {
		return c.failLookup(err, id)
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(toCLIComment(updated, spec.key, false, false)); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(c.stdout, "moved %s (%s %s)\n", updated.ID, updated.Path, comment.LocationShort(&updated))
	return 0
}

// commentMoveLine is one JSONL row of `comment move --stdin`. Line is the
// 1-based input line number for error messages (filled by
// parseCommentMoveBatch).
type commentMoveLine struct {
	Line int    `json:"-"`
	ID   string `json:"id"`
	Path string `json:"path"`
	New  *int   `json:"new,omitempty"`
	Old  *int   `json:"old,omitempty"`
}

// parseCommentMoveBatch decodes JSONL rows, skipping blank lines, and
// validates each row's fields (id, path, new|old) and batch-wide duplicate
// ids. Errors name the 1-based input line.
func parseCommentMoveBatch(data string) ([]commentMoveLine, error) {
	lines := strings.Split(data, "\n")
	out := make([]commentMoveLine, 0, len(lines))
	seenID := map[string]int{}
	for i, raw := range lines {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		var row commentMoveLine
		if err := decodeJSONLine([]byte(raw), &row); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON: %v", i+1, err)
		}
		row.Line = i + 1
		if strings.TrimSpace(row.ID) == "" {
			return nil, fmt.Errorf("line %d: id is required", i+1)
		}
		row.ID = strings.TrimSpace(row.ID)
		if prev, dup := seenID[row.ID]; dup {
			return nil, fmt.Errorf("line %d: duplicate id %s (already on line %d)", i+1, row.ID, prev)
		}
		seenID[row.ID] = i + 1
		if strings.TrimSpace(row.Path) == "" {
			return nil, fmt.Errorf("line %d: path is required", i+1)
		}
		if (row.New == nil) == (row.Old == nil) {
			return nil, fmt.Errorf("line %d: need exactly one of new or old", i+1)
		}
		if row.New != nil && *row.New <= 0 {
			return nil, fmt.Errorf("line %d: new needs a positive line number", i+1)
		}
		if row.Old != nil && *row.Old <= 0 {
			return nil, fmt.Errorf("line %d: old needs a positive line number", i+1)
		}
		out = append(out, row)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no moves on standard input")
	}
	return out, nil
}

// cmdMoveBatch reattaches one comment per JSONL row from standard input.
// Every row is validated before anything is written and the updates are
// applied in one storage transaction, so any error leaves no partial moves.
func (c *commentCLI) cmdMoveBatch(pf parsedFlags) int {
	const sub = "move"
	if len(pf.pos) > 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment move: --stdin does not take comment ids")
		return 2
	}
	for _, f := range []string{"path", "new", "old", "scope"} {
		if _, has := pf.values[f]; has {
			fmt.Fprintf(c.stderr, "diffwalk comment move: --stdin cannot be combined with --%s\n", f)
			return 2
		}
	}
	if _, ok := requireActor(c, pf); !ok {
		return 2
	}
	if c.stdin == nil {
		fmt.Fprintln(c.stderr, "diffwalk comment move: --stdin needs a standard input stream")
		return 2
	}
	data, err := io.ReadAll(c.stdin)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment move: read stdin: %v\n", err)
		return 1
	}
	rows, err := parseCommentMoveBatch(string(data))
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	var ok bool
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
		return 1
	}
	existing, err := db.LoadCommentsChecked(spec.key)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
		return 1
	}
	files, err := repo.ListChanged(spec.mode, spec.baseRev, spec.head.Rev(), nil)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
		return 1
	}
	batch := &batchAnchors{repo: repo, spec: spec, files: files, anchors: map[string][]diffLineAnchor{}, blobs: map[string]string{}}
	updates := make([]store.AnchorUpdate, 0, len(rows))
	preview := make([]comment.Comment, 0, len(rows))
	// seen keys every batch target by its physical anchor (path + AnchorKey);
	// two rows moving to the same anchor conflict with each other.
	seen := map[string]int{}
	for _, row := range rows {
		prefix := fmt.Sprintf("line %d: ", row.Line)
		cm, err := db.GetComment(row.ID)
		if err != nil {
			if errors.Is(err, store.ErrCommentNotFound) {
				fmt.Fprintf(c.stderr, "diffwalk comment move: %scomment %q not found in this repository\n", prefix, row.ID)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment move: %s%v\n", prefix, err)
			}
			return 1
		}
		commentScope, err := db.CommentScope(cm.ID)
		if err != nil {
			return c.failLookup(err, row.ID)
		}
		if commentScope != spec.key {
			fmt.Fprintf(c.stderr, "diffwalk comment move: %scomment %s belongs to scope %s, not the current scope %s\n", prefix, row.ID, commentScope, spec.key)
			return 1
		}
		hasNew := row.New != nil
		lineNum := 0
		if hasNew {
			lineNum = *row.New
		} else {
			lineNum = *row.Old
		}
		hit, ok := c.resolveBatchLineTarget(sub, prefix, batch, row.Path, hasNew, lineNum)
		if !ok {
			return 1
		}
		key := row.Path + "\x00" + comment.AnchorKey(hit.old, hit.new)
		if prev, dup := seen[key]; dup {
			fmt.Fprintf(c.stderr, "diffwalk comment move: %sduplicate anchor %s %s (already targeted on line %d)\n", prefix, row.Path, comment.LocationShort(&comment.Comment{Old: hit.old, New: hit.new}), prev)
			return 2
		}
		seen[key] = row.Line
		if cid, outdated, resolved, loc, conflict := anchorConflict(spec, existing, row.Path, hit.old, hit.new, row.ID); conflict {
			fmt.Fprintf(c.stderr, "diffwalk comment move: %s", prefix)
			c.reportAnchorConflict("move", "", cid, outdated, resolved, loc)
			return 1
		}
		updates = append(updates, store.AnchorUpdate{ID: row.ID, Path: row.Path, Old: hit.old, New: hit.new, Quote: hit.quote, Blob: hit.blob})
		preview = append(preview, cm)
	}
	if dryRun {
		// Preview only: every row validated above; report the comments in
		// input order (anchors still at their old place, outdated state as
		// show --json reports it) without writing.
		if pf.bools["json"] {
			return c.encodeCLIComments(repo, db, preview, sub)
		}
		for _, cm := range preview {
			fmt.Fprintf(c.stdout, "would move %s (%s %s)\n", cm.ID, cm.Path, comment.LocationShort(&cm))
		}
		return 0
	}
	lineOf := make(map[string]int, len(updates))
	for i, u := range updates {
		lineOf[u.ID] = rows[i].Line
	}
	updated, err := db.UpdateAnchors(updates)
	if err != nil {
		var missing *store.MissingCommentError
		if errors.As(err, &missing) {
			if ln, ok := lineOf[missing.ID]; ok {
				fmt.Fprintf(c.stderr, "diffwalk comment move: line %d: comment %q not found in this repository; batch rolled back, no anchors moved\n", ln, missing.ID)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment move: comment %q not found in this repository; batch rolled back, no anchors moved\n", missing.ID)
			}
		} else {
			fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
		}
		return 1
	}
	if pf.bools["json"] {
		out := make([]cliComment, 0, len(updated))
		for _, cm := range updated {
			out = append(out, toCLIComment(cm, spec.key, false, false))
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment move: %v\n", err)
			return 1
		}
		return 0
	}
	for _, cm := range updated {
		fmt.Fprintf(c.stdout, "moved %s (%s %s)\n", cm.ID, cm.Path, comment.LocationShort(&cm))
	}
	return 0
}

// cmdAdd creates a new inline comment thread on a line of the current range's
// diff. The range must be derived from the work tree (outdated/blob/lines are
// all computed from it), the path must be in the change set and the line must
// appear in the file's raw unified diff.
func (c *commentCLI) cmdAdd(args []string) int {
	pf, err := parseFlags(args, []string{"path", "new", "old", "as", "message", "scope", "base", "head", "compare"}, []string{"json", "stdin", "dry-run"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment add: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	if pf.bools["stdin"] {
		return c.cmdAddBatch(pf)
	}
	path, hasNew, lineNum, ok := c.anchorToken("add", pf)
	if !ok {
		return 2
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	// Checked before stdin is read so an explicit-scope invocation does not
	// block waiting for input it will never use.
	if c.rejectExplicitScope("add", pf) {
		return 1
	}
	msg, has := pf.values["message"]
	if !has {
		fmt.Fprintln(c.stderr, "diffwalk comment add: --message is required")
		return 2
	}
	if msg == "-" {
		b, err := io.ReadAll(c.stdin)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment add: read stdin: %v\n", err)
			return 1
		}
		msg = string(b)
	}
	body := strings.TrimSpace(msg)
	if body == "" {
		fmt.Fprintln(c.stderr, "diffwalk comment add: comment message is empty")
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
		return 1
	}
	hit, ok := c.resolveLineTarget("add", repo, spec, path, hasNew, lineNum)
	if !ok {
		return 1
	}
	existing, err := db.LoadCommentsChecked(spec.key)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
		return 1
	}
	if cid, outdated, resolved, loc, conflict := anchorConflict(spec, existing, path, hit.old, hit.new); conflict {
		c.reportAnchorConflict("add", fmt.Sprintf("; use reply %s --as ... (or edit/resolve)", cid), cid, outdated, resolved, loc)
		return 1
	}
	if dryRun {
		// Preview only: all validation passed; output the would-be comment
		// (no id, nothing written).
		if pf.bools["json"] {
			enc := json.NewEncoder(c.stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(previewCLIComment(spec.key, path, hit.old, hit.new, hit.quote, hit.blob, body, actor)); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
				return 1
			}
			return 0
		}
		fmt.Fprintf(c.stdout, "would add (%s %s, open)\n", path, comment.LocationShort(&comment.Comment{Old: hit.old, New: hit.new}))
		return 0
	}
	created, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: spec.mode.String(), Kind: spec.kind, Base: spec.base,
		Path: path, Old: hit.old, New: hit.new, Quote: hit.quote, Blob: hit.blob, Body: body,
	}, actor)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
		return 1
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(toCLIComment(created, spec.key, false, false)); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment add: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(c.stdout, "added %s (%s %s, open)\n", created.ID, created.Path, comment.LocationShort(&created))
	return 0
}

func (c *commentCLI) cmdReply(args []string) int {
	pf, err := parseFlags(args, []string{"as", "message"}, []string{"resolve", "reopen", "json", "stdin", "dry-run"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment reply: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["stdin"] {
		return c.cmdReplyBatch(pf)
	}
	if len(pf.pos) != 1 {
		fmt.Fprintf(c.stderr, "diffwalk comment reply: need exactly one comment id\n")
		return 2
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	if pf.bools["resolve"] && pf.bools["reopen"] {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: --resolve and --reopen are mutually exclusive")
		return 2
	}
	msg, has := pf.values["message"]
	if !has {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: --message is required")
		return 2
	}
	if msg == "-" {
		b, err := io.ReadAll(c.stdin)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment reply: read stdin: %v\n", err)
			return 1
		}
		msg = string(b)
	}
	body := strings.TrimSpace(msg)
	if body == "" {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: reply message is empty")
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	if dryRun {
		// Preview only: the comment must exist; append the simulated reply and
		// apply --resolve/--reopen to the preview without writing.
		base, err := db.GetComment(pf.pos[0])
		if err != nil {
			return c.failLookup(err, pf.pos[0])
		}
		sim, seq := simulateReply(base, body, actor, pf.bools["resolve"], pf.bools["reopen"])
		if pf.bools["json"] {
			return c.encodeCLIComment(repo, db, sim, "reply")
		}
		fmt.Fprintf(c.stdout, "%s would reply (message %d, %s)\n", sim.ID, seq, commentStatusLabel(sim.Resolved))
		return 0
	}
	cm, err := db.AddReply(pf.pos[0], body, actor, pf.bools["resolve"], pf.bools["reopen"])
	if err != nil {
		return c.failLookup(err, pf.pos[0])
	}
	if pf.bools["json"] {
		return c.encodeCLIComment(repo, db, cm, "reply")
	}
	status := "open"
	if cm.Resolved {
		status = "resolved"
	}
	seq := len(cm.Messages)
	if len(cm.Messages) > 0 {
		seq = cm.Messages[len(cm.Messages)-1].Seq
	}
	fmt.Fprintf(c.stdout, "replied to %s (message %d, %s)\n", cm.ID, seq, status)
	return 0
}

// commentEditLine is one JSONL row of `comment edit --stdin`. Line is the
// 1-based input line number; Seq defaults to 1 when omitted in the row.
type commentEditLine struct {
	Line    int    `json:"-"`
	ID      string `json:"id"`
	Seq     *int   `json:"seq,omitempty"`
	Message string `json:"message"`
}

// parseCommentEditBatch decodes JSONL rows, skipping blank lines, and
// validates each row (id, non-empty message, positive seq, no duplicate
// (id, seq)). Errors name the input line.
func parseCommentEditBatch(data string) ([]commentEditLine, error) {
	lines := strings.Split(data, "\n")
	out := make([]commentEditLine, 0, len(lines))
	seen := map[string]int{}
	for i, raw := range lines {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		var decoded struct {
			ID      string          `json:"id"`
			Seq     json.RawMessage `json:"seq"`
			Message string          `json:"message"`
		}
		if err := decodeJSONLine([]byte(raw), &decoded); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON: %v", i+1, err)
		}
		row := commentEditLine{Line: i + 1, ID: decoded.ID, Message: decoded.Message}
		row.ID = strings.TrimSpace(row.ID)
		if row.ID == "" {
			return nil, fmt.Errorf("line %d: id is required", i+1)
		}
		seq := 1
		if len(decoded.Seq) > 0 {
			// An explicit null is not the same as an omitted seq: it would
			// silently target the root message, so reject it.
			if string(decoded.Seq) == "null" {
				return nil, fmt.Errorf("line %d: seq needs a positive message number", i+1)
			}
			var n int
			if err := json.Unmarshal(decoded.Seq, &n); err != nil || n < 1 {
				return nil, fmt.Errorf("line %d: seq needs a positive message number", i+1)
			}
			seq = n
		}
		row.Seq = &seq
		row.Message = strings.TrimSpace(row.Message)
		if row.Message == "" {
			return nil, fmt.Errorf("line %d: message is required", i+1)
		}
		key := row.ID + "\x00" + strconv.Itoa(seq)
		if prev, dup := seen[key]; dup {
			return nil, fmt.Errorf("line %d: duplicate edit for %s message %d (already on line %d)", i+1, row.ID, seq, prev)
		}
		seen[key] = i + 1
		out = append(out, row)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no edits on standard input")
	}
	return out, nil
}

// cmdEditBatch replaces one message per JSONL row from standard input in a
// single storage transaction, so any error leaves no partial edits.
func (c *commentCLI) cmdEditBatch(pf parsedFlags) int {
	const sub = "edit"
	if len(pf.pos) > 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment edit: --stdin does not take comment ids")
		return 2
	}
	for _, f := range []string{"message", "seq"} {
		if _, has := pf.values[f]; has {
			fmt.Fprintf(c.stderr, "diffwalk comment edit: --stdin cannot be combined with --%s\n", f)
			return 2
		}
	}
	if _, ok := requireActor(c, pf); !ok {
		return 2
	}
	if c.stdin == nil {
		fmt.Fprintln(c.stderr, "diffwalk comment edit: --stdin needs a standard input stream")
		return 2
	}
	data, err := io.ReadAll(c.stdin)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment edit: read stdin: %v\n", err)
		return 1
	}
	rows, err := parseCommentEditBatch(string(data))
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment edit: %v\n", err)
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	var ok bool
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	if dryRun {
		// Preview only: every row's comment and message seq must exist
		// (same errors as a real batch), nothing is written.
		state := map[string]comment.Comment{}
		preview := make([]comment.Comment, 0, len(rows))
		for _, row := range rows {
			cm, seen := state[row.ID]
			if !seen {
				var err error
				cm, err = db.GetComment(row.ID)
				if err != nil {
					if errors.Is(err, store.ErrCommentNotFound) {
						fmt.Fprintf(c.stderr, "diffwalk comment edit: line %d: comment %q not found in this repository; nothing edited\n", row.Line, row.ID)
					} else {
						fmt.Fprintf(c.stderr, "diffwalk comment edit: line %d: %v\n", row.Line, err)
					}
					return 1
				}
			}
			// Copy the message slice: state rows and earlier preview entries
			// must keep the bodies as they were after their own row.
			cm.Messages = append([]comment.Message(nil), cm.Messages...)
			replaced := false
			for i := range cm.Messages {
				if cm.Messages[i].Seq == *row.Seq {
					cm.Messages[i].Body = row.Message
					replaced = true
					break
				}
			}
			if !replaced {
				msgMissing := messageMissingFor(cm, *row.Seq)
				fmt.Fprintf(c.stderr, "diffwalk comment edit: line %d: %v; nothing edited\n", row.Line, msgMissing)
				return 1
			}
			state[row.ID] = cm
			preview = append(preview, cm)
		}
		if pf.bools["json"] {
			return c.encodeCLIComments(repo, db, preview, sub)
		}
		for i, cm := range preview {
			fmt.Fprintf(c.stdout, "%s would be edited (message %d, %s)\n", cm.ID, *rows[i].Seq, commentStatusLabel(cm.Resolved))
		}
		return 0
	}
	edits := make([]store.MessageEdit, 0, len(rows))
	for _, row := range rows {
		edits = append(edits, store.MessageEdit{ID: row.ID, Seq: *row.Seq, Body: row.Message})
	}
	updated, err := db.EditMessages(edits)
	if err != nil {
		var missing *store.MissingCommentError
		var msgMissing *store.MessageNotFoundError
		switch {
		case errors.As(err, &missing):
			line := 0
			for _, row := range rows {
				if row.ID == missing.ID {
					line = row.Line
					break
				}
			}
			if line > 0 {
				fmt.Fprintf(c.stderr, "diffwalk comment edit: line %d: comment %q not found in this repository; batch rolled back, no edits applied\n", line, missing.ID)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment edit: comment %q not found in this repository; batch rolled back, no edits applied\n", missing.ID)
			}
		case errors.As(err, &msgMissing):
			line := 0
			for _, row := range rows {
				if row.ID == msgMissing.ID && *row.Seq == msgMissing.Seq {
					line = row.Line
					break
				}
			}
			if line > 0 {
				fmt.Fprintf(c.stderr, "diffwalk comment edit: line %d: %v; batch rolled back, no edits applied\n", line, msgMissing)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment edit: %v; batch rolled back, no edits applied\n", msgMissing)
			}
		default:
			fmt.Fprintf(c.stderr, "diffwalk comment edit: %v\n", err)
		}
		return 1
	}
	if pf.bools["json"] {
		return c.encodeCLIComments(repo, db, updated, sub)
	}
	for i, cm := range updated {
		status := "open"
		if cm.Resolved {
			status = "resolved"
		}
		fmt.Fprintf(c.stdout, "edited %s (message %d, %s)\n", cm.ID, *rows[i].Seq, status)
	}
	return 0
}

// commentReplyLine is one JSONL row of `comment reply --stdin`. Line is the
// 1-based input line number for error messages.
type commentReplyLine struct {
	Line    int    `json:"-"`
	ID      string `json:"id"`
	Message string `json:"message"`
}

// parseCommentReplyBatch decodes JSONL rows, skipping blank lines, and
// validates each row (id and non-empty message). Errors name the input line.
func parseCommentReplyBatch(data string) ([]commentReplyLine, error) {
	lines := strings.Split(data, "\n")
	out := make([]commentReplyLine, 0, len(lines))
	for i, raw := range lines {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		var row commentReplyLine
		if err := decodeJSONLine([]byte(raw), &row); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON: %v", i+1, err)
		}
		row.Line = i + 1
		row.ID = strings.TrimSpace(row.ID)
		if row.ID == "" {
			return nil, fmt.Errorf("line %d: id is required", i+1)
		}
		row.Message = strings.TrimSpace(row.Message)
		if row.Message == "" {
			return nil, fmt.Errorf("line %d: message is required", i+1)
		}
		out = append(out, row)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no replies on standard input")
	}
	return out, nil
}

// cmdReplyBatch appends one reply per JSONL row from standard input in a
// single storage transaction, so any error leaves no partial replies.
func (c *commentCLI) cmdReplyBatch(pf parsedFlags) int {
	const sub = "reply"
	if len(pf.pos) > 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: --stdin does not take comment ids")
		return 2
	}
	if _, has := pf.values["message"]; has {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: --stdin cannot be combined with --message")
		return 2
	}
	if pf.bools["resolve"] && pf.bools["reopen"] {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: --resolve and --reopen are mutually exclusive")
		return 2
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	if c.stdin == nil {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: --stdin needs a standard input stream")
		return 2
	}
	data, err := io.ReadAll(c.stdin)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment reply: read stdin: %v\n", err)
		return 1
	}
	rows, err := parseCommentReplyBatch(string(data))
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment reply: %v\n", err)
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	if dryRun {
		// Preview only: every row's comment must exist; simulate replies in
		// input order (rows on the same id get ascending seqs) and write nothing.
		state := map[string]comment.Comment{}
		preview := make([]comment.Comment, 0, len(rows))
		seqs := make([]int, 0, len(rows))
		for _, row := range rows {
			base, seen := state[row.ID]
			if !seen {
				var err error
				base, err = db.GetComment(row.ID)
				if err != nil {
					if errors.Is(err, store.ErrCommentNotFound) {
						fmt.Fprintf(c.stderr, "diffwalk comment reply: line %d: comment %q not found in this repository; nothing replied\n", row.Line, row.ID)
					} else {
						fmt.Fprintf(c.stderr, "diffwalk comment reply: line %d: %v\n", row.Line, err)
					}
					return 1
				}
			}
			sim, seq := simulateReply(base, row.Message, actor, pf.bools["resolve"], pf.bools["reopen"])
			state[row.ID] = sim
			preview = append(preview, sim)
			seqs = append(seqs, seq)
		}
		if pf.bools["json"] {
			return c.encodeCLIComments(repo, db, preview, sub)
		}
		for i, cm := range preview {
			fmt.Fprintf(c.stdout, "%s would reply (message %d, %s)\n", cm.ID, seqs[i], commentStatusLabel(cm.Resolved))
		}
		return 0
	}
	inputs := make([]store.ReplyInput, 0, len(rows))
	for _, row := range rows {
		inputs = append(inputs, store.ReplyInput{ID: row.ID, Body: row.Message, Resolve: pf.bools["resolve"], Reopen: pf.bools["reopen"]})
	}
	updated, err := db.AddReplies(inputs, actor)
	if err != nil {
		var missing *store.MissingCommentError
		if errors.As(err, &missing) {
			line := 0
			for _, row := range rows {
				if row.ID == missing.ID {
					line = row.Line
					break
				}
			}
			if line > 0 {
				fmt.Fprintf(c.stderr, "diffwalk comment reply: line %d: comment %q not found in this repository; batch rolled back, no replies added\n", line, missing.ID)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment reply: comment %q not found in this repository; batch rolled back, no replies added\n", missing.ID)
			}
			return 1
		}
		fmt.Fprintf(c.stderr, "diffwalk comment reply: %v\n", err)
		return 1
	}
	if pf.bools["json"] {
		return c.encodeCLIComments(repo, db, updated, sub)
	}
	for _, cm := range updated {
		status := "open"
		if cm.Resolved {
			status = "resolved"
		}
		seq := 0
		if n := len(cm.Messages); n > 0 {
			seq = cm.Messages[n-1].Seq
		}
		fmt.Fprintf(c.stdout, "replied to %s (message %d, %s)\n", cm.ID, seq, status)
	}
	return 0
}

// encodeCLIComments writes an array of comment objects as indented JSON to
// stdout for the batch --json modes (reply --stdin and edit --stdin), using
// the same cliComment shape as encodeCLIComment. The current scope is derived once; comments whose scope
// differs from the derived one or that are missing from the checked snapshot
// get outdated=false and outdatedUnknown=true, matching encodeCLIComment.
func (c *commentCLI) encodeCLIComments(repo *git.Repository, db *store.DB, cms []comment.Comment, sub string) int {
	return c.encodeCLICommentsScoped(repo, db, cms, nil, sub)
}

// encodeCLICommentsScoped is encodeCLIComments with the scope keys supplied by
// the caller (nil means look each comment's scope up in the database). The
// delete --stdin batch needs this because a deleted thread no longer has a
// row to look up after the transaction commits.
func (c *commentCLI) encodeCLICommentsScoped(repo *git.Repository, db *store.DB, cms []comment.Comment, scopes []string, sub string) int {
	spec, derr := deriveScope(repo, "", "", "")
	var snap map[string]map[string]comment.Comment
	known := false
	var outdatedByPath map[string]map[string]bool
	if derr == nil {
		if s, serr := db.LoadCommentsChecked(spec.key); serr == nil {
			snap = s
			if od, ok := outdatedMap(spec, snap); ok {
				outdatedByPath = od
				known = true
			}
		}
	}
	out := make([]cliComment, 0, len(cms))
	if scopes != nil && len(scopes) != len(cms) {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: internal error: %d scope keys for %d comments\n", sub, len(scopes), len(cms))
		return 1
	}
	for i, cm := range cms {
		scope := ""
		if scopes != nil {
			scope = scopes[i]
		} else {
			var err error
			scope, err = db.CommentScope(cm.ID)
			if err != nil {
				return c.failLookup(err, cm.ID)
			}
		}
		outdated, unknown := false, true
		if known && scope == spec.key {
			if _, ok := snap[cm.Path][cm.ID]; ok {
				outdated = outdatedByPath[cm.Path][cm.ID]
				unknown = false
			}
		}
		out = append(out, toCLIComment(cm, scope, outdated, unknown))
	}
	enc := json.NewEncoder(c.stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
		return 1
	}
	return 0
}

// encodeCLIComment writes one comment object as indented JSON to stdout,
// the shared shape used by add/move/edit/reply --json. The scope is looked up
// by id and the outdated state is derived from the current work tree exactly
// like show --json: when the scope cannot be derived (or the comment is not
// in the derived scope's snapshot), outdated is false and
// outdatedUnknown is true.
func (c *commentCLI) encodeCLIComment(repo *git.Repository, db *store.DB, cm comment.Comment, sub string) int {
	scope, err := db.CommentScope(cm.ID)
	if err != nil {
		return c.failLookup(err, cm.ID)
	}
	outdated, unknown := false, false
	spec, derr := deriveScope(repo, "", "", "")
	if derr != nil {
		unknown = true
	} else if spec.key != scope {
		unknown = true
	} else if snap, err := db.LoadCommentsChecked(spec.key); err != nil {
		unknown = true
	} else if od, known := outdatedMap(spec, snap); !known {
		unknown = true
	} else if _, ok := snap[cm.Path][cm.ID]; !ok {
		unknown = true
	} else {
		outdated = od[cm.Path][cm.ID]
	}
	enc := json.NewEncoder(c.stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(toCLIComment(cm, scope, outdated, unknown)); err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
		return 1
	}
	return 0
}

// splitIDArgs expands positional id arguments and comma-separated ids into a
// deduplicated id list preserving first-seen order.
func splitIDArgs(args []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, a := range args {
		for _, part := range strings.Split(a, ",") {
			id := strings.TrimSpace(part)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (c *commentCLI) cmdResolve(args []string, resolved bool) int {
	sub := "resolve"
	action := "resolved"
	if !resolved {
		sub = "reopen"
		action = "reopened"
	}
	pf, err := parseFlagsMulti(args, []string{"as", "scope", "base", "head", "compare", "since", "until"}, []string{"all", "json", "dry-run", "stdin"}, []string{"path", "author", "text"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["stdin"] {
		return c.cmdResolveBatch(sub, resolved, pf)
	}
	ids := splitIDArgs(pf.pos)
	// Validate flag combinations before value checks so a caller who forgot
	// --all is told so instead of getting a value/unexpected-id error.
	if !pf.bools["all"] {
		for _, f := range []string{"scope", "base", "head", "compare"} {
			if _, ok := pf.values[f]; ok {
				fmt.Fprintf(c.stderr, "diffwalk comment %s: --%s only applies with --all\n", sub, f)
				return 2
			}
		}
		if pf.bools["__seen_path"] {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --path only applies with --all\n", sub)
			return 2
		}
		if pf.bools["__seen_author"] {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --author only applies with --all\n", sub)
			return 2
		}
		if pf.bools["__seen_text"] {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --text only applies with --all\n", sub)
			return 2
		}
		for _, f := range []string{"since", "until"} {
			if _, ok := pf.values[f]; ok {
				fmt.Fprintf(c.stderr, "diffwalk comment %s: --%s only applies with --all\n", sub, f)
				return 2
			}
		}
	}
	if pf.bools["__seen_path"] && len(pf.multi["path"]) == 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --path needs a value\n", sub)
		return 2
	}
	if !c.validateAuthorFilters(sub, pf) {
		return 2
	}
	if !c.validatePathFilters(sub, pf) {
		return 2
	}
	if !c.validateTextFilters(sub, pf) {
		return 2
	}
	timeWin, ok := c.validateTimeFilters(sub, pf)
	if !ok {
		return 2
	}
	if pf.bools["all"] && len(ids) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --all and explicit comment ids are mutually exclusive\n", sub)
		return 2
	}
	if !pf.bools["all"] && len(ids) == 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: need at least one comment id (or --all)\n", sub)
		return 2
	}
	actor, actorOK := requireActor(c, pf)
	if !actorOK {
		return 2
	}
	if pf.bools["all"] {
		return c.cmdResolveAll(sub, action, pf, resolved, actor, timeWin)
	}
	dryRun := pf.bools["dry-run"]
	var db *store.DB
	if dryRun {
		_, db, ok = c.openRepoDBReadOnly()
	} else {
		_, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	var cms []comment.Comment
	if dryRun {
		// Preview only: verify every id exists (one missing id fails the
		// whole preview, like the atomic batch) without writing anything.
		cms = make([]comment.Comment, 0, len(ids))
		for _, id := range ids {
			cm, err := db.GetComment(id)
			if err != nil {
				return c.failLookup(err, id)
			}
			cms = append(cms, cm)
		}
	} else {
		var err error
		cms, err = db.SetResolvedMany(ids, resolved, actor)
		if err != nil {
			var missing *store.MissingCommentError
			if errors.As(err, &missing) {
				fmt.Fprintf(c.stderr, "diffwalk comment %s: comment %q not found in this repository (a missing id rolls back the whole batch)\n", sub, missing.ID)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
			}
			return 1
		}
	}
	if pf.bools["json"] {
		commented := make([]string, 0, len(cms))
		commonScope := ""
		for _, cm := range cms {
			commented = append(commented, cm.ID)
		}
		if len(cms) > 0 {
			if sc, err := db.CommentScope(cms[0].ID); err == nil {
				commonScope = sc
				for _, cm := range cms[1:] {
					if other, err := db.CommentScope(cm.ID); err != nil || other != sc {
						commonScope = ""
						break
					}
				}
			}
		}
		return c.writeBulkJSONMode(action, commonScope, commented, dryRun)
	}
	for _, cm := range cms {
		fmt.Fprintf(c.stdout, "%s %s by %s\n", cm.ID, bulkVerb(action, dryRun), actor.Name)
	}
	return 0
}

// bulkVerb returns the output verb for a bulk action: the past-tense result
// for a real write or the future preview wording for --dry-run.
func bulkVerb(action string, dryRun bool) string {
	if dryRun {
		return "would be " + action
	}
	return action
}

// commentResolveLine is one JSONL row of `comment resolve/reopen --stdin`.
// Line is the 1-based input line number; a nil Resolve applies the
// subcommand's action.
type commentResolveLine struct {
	Line    int    `json:"-"`
	ID      string `json:"id"`
	Resolve *bool  `json:"resolve,omitempty"`
}

// decodeStrictObject decodes exactly one JSON object from raw into v,
// rejecting unknown fields, duplicate keys and trailing content (a plain json
// unmarshal would silently keep the last duplicate). Keys must match a
// struct JSON tag exactly (case-sensitively): Go's decoder matches field
// names case-insensitively, so {"ID":"c1"} would otherwise be accepted.
func decodeStrictObject(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("unexpected trailing content")
	}
	// Second pass: check the raw top-level keys against the struct's exact
	// JSON tag names and spot duplicates; decoding into a map would collapse
	// duplicates first.
	dec2 := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec2.Token()
	if err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return fmt.Errorf("not a JSON object")
	}
	allowed := jsonFieldNames(v)
	seen := map[string]bool{}
	for dec2.More() {
		kt, err := dec2.Token()
		if err != nil {
			return err
		}
		key, ok := kt.(string)
		if !ok {
			return fmt.Errorf("invalid object key")
		}
		if allowed != nil {
			if !allowed[key] {
				return fmt.Errorf("unknown field %q", key)
			}
		} else if key != strings.ToLower(key) {
			return fmt.Errorf("unknown field %q", key)
		}
		if seen[key] {
			return fmt.Errorf("duplicate key %q", key)
		}
		seen[key] = true
		var skip json.RawMessage
		if err := dec2.Decode(&skip); err != nil {
			return err
		}
	}
	if _, err := dec2.Token(); err != nil {
		return err
	}
	return nil
}

// jsonFieldNames returns the exact JSON tag names of a struct pointer (nil
// when v is not a struct pointer), so decodeStrictObject can reject keys that
// only matched a field case-insensitively (Go's decoder matches case-wise).
func jsonFieldNames(v any) map[string]bool {
	t := reflect.TypeOf(v)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	names := map[string]bool{}
	var add func(t reflect.Type)
	add = func(t reflect.Type) {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			tag := strings.Split(f.Tag.Get("json"), ",")[0]
			if tag == "-" {
				continue
			}
			if f.Anonymous && tag == "" {
				ft := f.Type
				for ft.Kind() == reflect.Pointer {
					ft = ft.Elem()
				}
				if ft.Kind() == reflect.Struct {
					add(ft)
					continue
				}
			}
			if tag == "" {
				tag = f.Name
			}
			names[tag] = true
		}
	}
	add(t)
	return names
}

// parseCommentResolveBatch decodes JSONL rows, skipping blank lines, and
// validates each row (id required, resolve a boolean when present, unique
// ids, no unknown fields). Errors name the input line.
func parseCommentResolveBatch(data string) ([]commentResolveLine, error) {
	lines := strings.Split(data, "\n")
	out := make([]commentResolveLine, 0, len(lines))
	seen := map[string]int{}
	for i, raw := range lines {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		var decoded struct {
			ID      string          `json:"id"`
			Resolve json.RawMessage `json:"resolve"`
		}
		if err := decodeStrictObject([]byte(raw), &decoded); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON: %v", i+1, err)
		}
		row := commentResolveLine{Line: i + 1, ID: strings.TrimSpace(decoded.ID)}
		if row.ID == "" {
			return nil, fmt.Errorf("line %d: id is required", i+1)
		}
		if len(decoded.Resolve) > 0 {
			if string(decoded.Resolve) == "null" {
				return nil, fmt.Errorf("line %d: resolve needs true or false", i+1)
			}
			var b bool
			if err := json.Unmarshal(decoded.Resolve, &b); err != nil {
				return nil, fmt.Errorf("line %d: resolve needs true or false", i+1)
			}
			row.Resolve = &b
		}
		if prev, dup := seen[row.ID]; dup {
			return nil, fmt.Errorf("line %d: duplicate action for %s (already on line %d)", i+1, row.ID, prev)
		}
		seen[row.ID] = i + 1
		out = append(out, row)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no actions on standard input")
	}
	return out, nil
}

// cmdResolveBatch applies resolve/reopen --stdin rows in one transaction, so
// a bad row or a missing comment leaves every comment unchanged.
func (c *commentCLI) cmdResolveBatch(sub string, resolved bool, pf parsedFlags) int {
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --stdin does not take comment ids\n", sub)
		return 2
	}
	if pf.bools["all"] {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --stdin cannot be combined with --all\n", sub)
		return 2
	}
	for _, f := range []string{"scope", "base", "head", "compare", "since", "until"} {
		if _, ok := pf.values[f]; ok {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --%s only applies with --all\n", sub, f)
			return 2
		}
	}
	for _, f := range []string{"path", "author", "text"} {
		if pf.bools["__seen_"+f] {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --%s only applies with --all\n", sub, f)
			return 2
		}
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	if c.stdin == nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: --stdin needs a standard input stream\n", sub)
		return 2
	}
	data, err := io.ReadAll(c.stdin)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: read stdin: %v\n", sub, err)
		return 1
	}
	rows, err := parseCommentResolveBatch(string(data))
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	inputs := make([]store.ResolveInput, 0, len(rows))
	verbs := make([]string, 0, len(rows))
	for _, row := range rows {
		want := resolved
		if row.Resolve != nil {
			want = *row.Resolve
		}
		inputs = append(inputs, store.ResolveInput{ID: row.ID, Resolved: want})
		if want {
			verbs = append(verbs, "resolved")
		} else {
			verbs = append(verbs, "reopened")
		}
	}
	if dryRun {
		// Preview only: every row is validated (all ids must exist) without
		// changing any comment's resolved state.
		updated := make([]comment.Comment, 0, len(rows))
		scopes := make([]string, 0, len(rows))
		for _, row := range rows {
			cm, err := db.GetComment(row.ID)
			if err != nil {
				if errors.Is(err, store.ErrCommentNotFound) {
					fmt.Fprintf(c.stderr, "diffwalk comment %s: line %d: comment %q not found in this repository; nothing changed\n", sub, row.Line, row.ID)
				} else {
					fmt.Fprintf(c.stderr, "diffwalk comment %s: line %d: %v\n", sub, row.Line, err)
				}
				return 1
			}
			scope, err := db.CommentScope(cm.ID)
			if err != nil {
				if errors.Is(err, store.ErrCommentNotFound) {
					fmt.Fprintf(c.stderr, "diffwalk comment %s: line %d: comment %q not found in this repository; nothing changed\n", sub, row.Line, row.ID)
				} else {
					fmt.Fprintf(c.stderr, "diffwalk comment %s: line %d: %v\n", sub, row.Line, err)
				}
				return 1
			}
			updated = append(updated, cm)
			scopes = append(scopes, scope)
		}
		if pf.bools["json"] {
			return c.encodeCLICommentsScoped(repo, db, updated, scopes, sub)
		}
		for i, cm := range updated {
			fmt.Fprintf(c.stdout, "%s %s by %s\n", cm.ID, bulkVerb(verbs[i], true), actor.Name)
		}
		return 0
	}
	updated, scopes, err := db.SetResolvedEach(inputs, actor)
	if err != nil {
		var missing *store.MissingCommentError
		if errors.As(err, &missing) {
			line := 0
			for _, row := range rows {
				if row.ID == missing.ID {
					line = row.Line
					break
				}
			}
			if line > 0 {
				fmt.Fprintf(c.stderr, "diffwalk comment %s: line %d: comment %q not found in this repository; batch rolled back, nothing changed\n", sub, line, missing.ID)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment %s: comment %q not found in this repository; batch rolled back, nothing changed\n", sub, missing.ID)
			}
			return 1
		}
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
		return 1
	}
	if pf.bools["json"] {
		return c.encodeCLICommentsScoped(repo, db, updated, scopes, sub)
	}
	for i, cm := range updated {
		fmt.Fprintf(c.stdout, "%s %s by %s\n", cm.ID, verbs[i], actor.Name)
	}
	return 0
}

// cmdResolveAll resolves (or reopens) every open (or resolved) comment in the
// evaluated scope, skipping outdated comments. It requires a derivable scope
// so outdated state is known, matching list/export --status.
func (c *commentCLI) cmdResolveAll(sub, action string, pf parsedFlags, resolved bool, actor store.Actor, timeWin timeWindow) int {
	var db *store.DB
	var spec scopeSpec
	var comments map[string]map[string]comment.Comment
	var outdated map[string]map[string]bool
	var known, ok bool
	if pf.bools["dry-run"] {
		_, db, spec, comments, outdated, known, ok = c.resolveCommentScopeReadOnly(sub, pf)
	} else {
		_, db, spec, comments, outdated, known, ok = c.resolveCommentScope(sub, pf)
	}
	if !ok {
		return 1
	}
	defer db.Close()
	if !known {
		if pf.values["scope"] != "" {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --all cannot tell outdated state for an explicit --scope; drop --scope or pass --base/--head instead\n", sub)
		} else {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --all needs the comment scope to be derived from the current work tree (pass --base/--head so outdated state is known)\n", sub)
		}
		return 1
	}
	comments = filterCommentsByTime(filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(comments, pf.multi["author"]), pf.multi["path"]), pf.multi["text"]), timeWin)
	var ids []string
	for path, byID := range comments {
		for id, cm := range byID {
			if outdated[path][id] {
				continue
			}
			// Act only on comments whose current state differs from the
			// target: resolve targets open comments, reopen targets resolved.
			if cm.Resolved == resolved {
				continue
			}
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	dryRun := pf.bools["dry-run"]
	if len(ids) == 0 {
		empty := "no open comments"
		if !resolved {
			empty = "no resolved comments"
		}
		if pf.bools["json"] {
			return c.writeBulkJSONMode(action, spec.key, ids, dryRun)
		}
		fmt.Fprintln(c.stdout, empty)
		return 0
	}
	done := ids
	if !dryRun {
		cms, err := db.SetResolvedMany(ids, resolved, actor)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
			return 1
		}
		done = make([]string, 0, len(cms))
		for _, cm := range cms {
			done = append(done, cm.ID)
		}
	}
	if pf.bools["json"] {
		return c.writeBulkJSONMode(action, spec.key, done, dryRun)
	}
	for _, id := range done {
		fmt.Fprintf(c.stdout, "%s %s by %s\n", id, bulkVerb(action, dryRun), actor.Name)
	}
	return 0
}

// writeBulkJSONMode is writeBulkJSON with the optional dry-run flag (omitted
// from JSON when false, so normal-mode output is unchanged).
func (c *commentCLI) writeBulkJSONMode(action, scope string, ids []string, dryRun bool) int {
	if ids == nil {
		ids = []string{}
	}
	enc := json.NewEncoder(c.stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(cliBulkResult{Action: action, Scope: scope, IDs: ids, Count: len(ids), DryRun: dryRun}); err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
		return 1
	}
	return 0
}

// cmdDelete removes one or more comment threads atomically, or every
// matching comment in the evaluated scope with --all; --dry-run previews the
// selection without touching the database.
func (c *commentCLI) cmdDelete(args []string) int {
	sub := "delete"
	action := "deleted"
	pf, err := parseFlagsMulti(args, []string{"as", "seq", "scope", "base", "head", "compare", "since", "until"}, []string{"all", "json", "dry-run", "stdin"}, []string{"status", "path", "author", "text"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(commentUsage))
		return 0
	}
	if pf.bools["stdin"] {
		return c.cmdDeleteBatch(pf)
	}
	if rawSeq, hasSeq := pf.values["seq"]; hasSeq {
		for _, f := range []string{"since", "until"} {
			if _, ok := pf.values[f]; ok {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: --%s only applies with --all\n", f)
				return 2
			}
		}
		return c.cmdDeleteMessage(pf, rawSeq)
	}
	ids := splitIDArgs(pf.pos)
	if !pf.bools["all"] {
		for _, f := range []string{"scope", "base", "head", "compare"} {
			if _, ok := pf.values[f]; ok {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: --%s only applies with --all\n", f)
				return 2
			}
		}
		for _, f := range []string{"status", "path", "author", "text"} {
			if pf.bools["__seen_"+f] {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: --%s only applies with --all\n", f)
				return 2
			}
		}
		for _, f := range []string{"since", "until"} {
			if _, ok := pf.values[f]; ok {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: --%s only applies with --all\n", f)
				return 2
			}
		}
	}
	if pf.bools["__seen_status"] && len(pf.multi["status"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment delete: --status needs a value (use open, resolved, outdated or unresolved)`)
		return 2
	}
	if pf.bools["__seen_path"] && len(pf.multi["path"]) == 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: --path needs a value")
		return 2
	}
	if !c.validateAuthorFilters(sub, pf) {
		return 2
	}
	if !c.validatePathFilters(sub, pf) {
		return 2
	}
	if !c.validateTextFilters(sub, pf) {
		return 2
	}
	timeWin, timeOK := c.validateTimeFilters(sub, pf)
	if !timeOK {
		return 2
	}
	statusFilter, err := cliStatusTypes(pf.multi["status"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", err)
		return 2
	}
	if pf.bools["all"] && len(ids) > 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: --all and explicit comment ids are mutually exclusive")
		return 2
	}
	if !pf.bools["all"] && len(ids) == 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: need at least one comment id (or --all)")
		return 2
	}
	actor, actorOK := requireActor(c, pf)
	if !actorOK {
		return 2
	}
	if pf.bools["all"] {
		return c.cmdDeleteAll(pf, statusFilter, actor, timeWin)
	}
	dryRun := pf.bools["dry-run"]
	var db *store.DB
	var ok bool
	if dryRun {
		_, db, ok = c.openRepoDBReadOnly()
	} else {
		_, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	var cms []comment.Comment
	commonScope := ""
	if dryRun {
		cms = make([]comment.Comment, 0, len(ids))
		scopes := make([]string, 0, len(ids))
		for _, id := range ids {
			cm, err := db.GetComment(id)
			if err != nil {
				return c.failLookup(err, id)
			}
			cms = append(cms, cm)
			if sc, err := db.CommentScope(cm.ID); err == nil {
				scopes = append(scopes, sc)
			} else {
				scopes = append(scopes, "")
			}
		}
		commonScope = commonScopeOf(scopes)
	} else {
		var scopes []string
		cms, scopes, err = db.DeleteCommentsMany(ids)
		if err != nil {
			var missing *store.MissingCommentError
			if errors.As(err, &missing) {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: comment %q not found in this repository (a missing id rolls back the whole batch)\n", missing.ID)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", err)
			}
			return 1
		}
		commonScope = commonScopeOf(scopes)
	}
	if pf.bools["json"] {
		outIDs := make([]string, 0, len(cms))
		for _, cm := range cms {
			outIDs = append(outIDs, cm.ID)
		}
		return c.writeBulkJSONMode(action, commonScope, outIDs, dryRun)
	}
	for _, cm := range cms {
		if dryRun {
			fmt.Fprintf(c.stdout, "%s %s by %s\n", cm.ID, bulkVerb(action, dryRun), actor.Name)
		} else {
			fmt.Fprintf(c.stdout, "%s %s\n", cm.ID, action)
		}
	}
	return 0
}

// cmdDeleteMessage handles delete <id> --seq N: it removes one reply message
// from the thread, keeping the root message, other replies and the resolved
// state. It shares the explicit-id flag restrictions of the thread delete
// mode and rejects the batch-only flags.
func (c *commentCLI) cmdDeleteMessage(pf parsedFlags, rawSeq string) int {
	ids := splitIDArgs(pf.pos)
	if pf.bools["all"] {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: --seq cannot be combined with --all")
		return 2
	}
	for _, f := range []string{"scope", "base", "head", "compare"} {
		if _, ok := pf.values[f]; ok {
			fmt.Fprintf(c.stderr, "diffwalk comment delete: --%s only applies with --all\n", f)
			return 2
		}
	}
	for _, f := range []string{"status", "path", "author", "text"} {
		if pf.bools["__seen_"+f] {
			fmt.Fprintf(c.stderr, "diffwalk comment delete: --%s only applies with --all\n", f)
			return 2
		}
	}
	if len(pf.pos) != 1 || len(ids) != 1 {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: --seq needs exactly one comment id")
		return 2
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	n, err := strconv.Atoi(strings.TrimSpace(rawSeq))
	if err != nil || n < 1 {
		fmt.Fprintf(c.stderr, "diffwalk comment delete: --seq must be a positive message number (got %q)\n", rawSeq)
		return 2
	}
	if n == 1 {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: cannot delete the root message (delete the whole comment instead)")
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	if dryRun {
		// Preview only: the comment and message seq must exist (same errors as
		// a real delete), nothing is removed.
		cm, err := db.GetComment(ids[0])
		if err != nil {
			return c.failLookup(err, ids[0])
		}
		found := false
		remaining := make([]comment.Message, 0, len(cm.Messages))
		for _, m := range cm.Messages {
			if m.Seq == n {
				found = true
				continue
			}
			remaining = append(remaining, m)
		}
		if !found {
			count, maxSeq := len(cm.Messages), 0
			for _, m := range cm.Messages {
				if m.Seq > maxSeq {
					maxSeq = m.Seq
				}
			}
			msgMissing := &store.MessageNotFoundError{ID: ids[0], Seq: n, Count: count, MaxSeq: maxSeq}
			fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", msgMissing)
			return 2
		}
		if pf.bools["json"] {
			preview := cm
			preview.Messages = remaining
			return c.encodeCLIComment(repo, db, preview, "delete")
		}
		fmt.Fprintf(c.stdout, "%s message %d would be deleted by %s (%d messages)\n", ids[0], n, actor.Name, len(remaining))
		return 0
	}
	cm, err := db.DeleteMessage(ids[0], n)
	if err != nil {
		var rootErr *store.RootMessageDeleteError
		var msgMissing *store.MessageNotFoundError
		switch {
		case errors.As(err, &rootErr):
			fmt.Fprintf(c.stderr, "diffwalk comment delete: cannot delete the root message (delete the whole comment instead)\n")
			return 2
		case errors.As(err, &msgMissing):
			fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", msgMissing)
			return 2
		}
		return c.failLookup(err, ids[0])
	}
	if pf.bools["json"] {
		return c.encodeCLIComment(repo, db, cm, "delete")
	}
	fmt.Fprintf(c.stdout, "deleted %s message %d (%d messages)\n", cm.ID, n, len(cm.Messages))
	return 0
}

// commentDeleteLine is one JSONL row of `comment delete --stdin`. Line is the
// 1-based input line number; a nil Seq deletes the whole thread.
type commentDeleteLine struct {
	Line int    `json:"-"`
	ID   string `json:"id"`
	Seq  *int   `json:"seq,omitempty"`
}

// parseCommentDeleteBatch decodes JSONL rows, skipping blank lines, and
// validates each row (id required; seq, when present, an integer >= 2; no
// duplicate (id, seq) rows). Errors name the input line.
func parseCommentDeleteBatch(data string) ([]commentDeleteLine, error) {
	lines := strings.Split(data, "\n")
	out := make([]commentDeleteLine, 0, len(lines))
	seen := map[string]int{}
	for i, raw := range lines {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		var decoded struct {
			ID  string          `json:"id"`
			Seq json.RawMessage `json:"seq"`
		}
		// Delete is destructive: reject unknown fields so a typo like
		// {"id":"c1","sq":2} cannot silently delete the whole thread.
		if err := decodeStrictObject([]byte(raw), &decoded); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON: %v", i+1, err)
		}
		row := commentDeleteLine{Line: i + 1, ID: strings.TrimSpace(decoded.ID)}
		if row.ID == "" {
			return nil, fmt.Errorf("line %d: id is required", i+1)
		}
		seq := 0
		if len(decoded.Seq) > 0 {
			if string(decoded.Seq) == "null" {
				return nil, fmt.Errorf("line %d: seq needs a message number >= 2", i+1)
			}
			var n int
			if err := json.Unmarshal(decoded.Seq, &n); err != nil || n < 2 {
				return nil, fmt.Errorf("line %d: seq needs a message number >= 2", i+1)
			}
			seq = n
		}
		row.Seq = &seq
		key := row.ID + "\x00" + strconv.Itoa(seq)
		if prev, dup := seen[key]; dup {
			if seq == 0 {
				return nil, fmt.Errorf("line %d: duplicate delete for %s (already on line %d)", i+1, row.ID, prev)
			}
			return nil, fmt.Errorf("line %d: duplicate delete for %s message %d (already on line %d)", i+1, row.ID, seq, prev)
		}
		seen[key] = i + 1
		out = append(out, row)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no deletes on standard input")
	}
	return out, nil
}

// cmdDeleteBatch applies comment delete --stdin rows in one transaction, so a
// bad row or a missing comment leaves nothing deleted.
func (c *commentCLI) cmdDeleteBatch(pf parsedFlags) int {
	const sub = "delete"
	if len(pf.pos) > 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: --stdin does not take comment ids")
		return 2
	}
	if pf.bools["all"] {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: --stdin cannot be combined with --all")
		return 2
	}
	if _, has := pf.values["seq"]; has {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: --stdin cannot be combined with --seq")
		return 2
	}
	for _, f := range []string{"scope", "base", "head", "compare", "since", "until"} {
		if _, ok := pf.values[f]; ok {
			fmt.Fprintf(c.stderr, "diffwalk comment delete: --%s only applies with --all\n", f)
			return 2
		}
	}
	for _, f := range []string{"status", "path", "author", "text"} {
		if pf.bools["__seen_"+f] {
			fmt.Fprintf(c.stderr, "diffwalk comment delete: --%s only applies with --all\n", f)
			return 2
		}
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	if c.stdin == nil {
		fmt.Fprintln(c.stderr, "diffwalk comment delete: --stdin needs a standard input stream")
		return 2
	}
	data, err := io.ReadAll(c.stdin)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment delete: read stdin: %v\n", err)
		return 1
	}
	rows, err := parseCommentDeleteBatch(string(data))
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", err)
		return 2
	}
	dryRun := pf.bools["dry-run"]
	var repo *git.Repository
	var db *store.DB
	if dryRun {
		repo, db, ok = c.openRepoDBReadOnly()
	} else {
		repo, db, ok = c.openRepoDB()
	}
	if !ok {
		return 1
	}
	defer db.Close()
	if dryRun {
		// Preview only: simulate the batch in input order without writing.
		// A comment deleted earlier in the batch is gone for later rows;
		// message deletions accumulate their remaining count per thread.
		// Duplicate (id, seq) rows are rejected by the parser; a thread delete
		// followed by a message row on the same thread fails as not found.
		type threadState struct {
			cm    comment.Comment
			seqs  map[int]bool // remaining message seqs
			scope string
			gone  bool
		}
		state := map[string]*threadState{}
		preview := make([]comment.Comment, 0, len(rows))
		scopes := make([]string, 0, len(rows))
		for _, row := range rows {
			st, seen := state[row.ID]
			if !seen {
				cm, err := db.GetComment(row.ID)
				if err != nil {
					if errors.Is(err, store.ErrCommentNotFound) {
						fmt.Fprintf(c.stderr, "diffwalk comment delete: line %d: comment %q not found in this repository; nothing deleted\n", row.Line, row.ID)
					} else {
						fmt.Fprintf(c.stderr, "diffwalk comment delete: line %d: %v\n", row.Line, err)
					}
					return 1
				}
				scope, err := db.CommentScope(cm.ID)
				if err != nil {
					fmt.Fprintf(c.stderr, "diffwalk comment delete: line %d: %v\n", row.Line, err)
					return 1
				}
				seqs := make(map[int]bool, len(cm.Messages))
				for _, m := range cm.Messages {
					seqs[m.Seq] = true
				}
				st = &threadState{cm: cm, seqs: seqs, scope: scope}
				state[row.ID] = st
			}
			if st.gone {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: line %d: comment %q not found in this repository; nothing deleted\n", row.Line, row.ID)
				return 1
			}
			if *row.Seq == 0 {
				st.gone = true
				preview = append(preview, st.cm)
				scopes = append(scopes, st.scope)
				continue
			}
			if !st.seqs[*row.Seq] {
				count, maxSeq := len(st.seqs), 0
				for sq := range st.seqs {
					if sq > maxSeq {
						maxSeq = sq
					}
				}
				msgMissing := &store.MessageNotFoundError{ID: row.ID, Seq: *row.Seq, Count: count, MaxSeq: maxSeq}
				fmt.Fprintf(c.stderr, "diffwalk comment delete: line %d: %v; nothing deleted\n", row.Line, msgMissing)
				return 1
			}
			delete(st.seqs, *row.Seq)
			updated := st.cm
			remaining := make([]comment.Message, 0, len(st.cm.Messages))
			for _, m := range st.cm.Messages {
				if st.seqs[m.Seq] {
					remaining = append(remaining, m)
				}
			}
			updated.Messages = remaining
			st.cm.Messages = remaining
			preview = append(preview, updated)
			scopes = append(scopes, st.scope)
		}
		if pf.bools["json"] {
			// Match the real batch encoder: a thread-delete row has no row left
			// in the snapshot afterwards, so its outdated state is unknown.
			spec, derr := deriveScope(repo, "", "", "")
			var snap map[string]map[string]comment.Comment
			var outdatedByPath map[string]map[string]bool
			known := false
			if derr == nil {
				if sn, serr := db.LoadCommentsChecked(spec.key); serr == nil {
					snap = sn
					if od, ok := outdatedMap(spec, snap); ok {
						outdatedByPath = od
						known = true
					}
				}
			}
			out := make([]cliComment, 0, len(preview))
			for i, cm := range preview {
				outdated, unknown := false, true
				if known {
					if *rows[i].Seq == 0 {
						unknown = true
					} else if _, ok := snap[cm.Path][cm.ID]; ok {
						outdated = outdatedByPath[cm.Path][cm.ID]
						unknown = false
					}
				}
				out = append(out, toCLIComment(cm, scopes[i], outdated, unknown))
			}
			enc := json.NewEncoder(c.stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(out); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", err)
				return 1
			}
			return 0
		}
		for i, cm := range preview {
			if *rows[i].Seq == 0 {
				fmt.Fprintf(c.stdout, "%s would be deleted by %s\n", cm.ID, actor.Name)
			} else {
				fmt.Fprintf(c.stdout, "%s message %d would be deleted by %s (%d messages)\n", cm.ID, *rows[i].Seq, actor.Name, len(cm.Messages))
			}
		}
		return 0
	}
	dels := make([]store.MessageDelete, 0, len(rows))
	for _, row := range rows {
		dels = append(dels, store.MessageDelete{ID: row.ID, Seq: *row.Seq})
	}
	updated, scopes, err := db.DeleteMessages(dels)
	if err != nil {
		var missing *store.MissingCommentError
		var rootErr *store.RootMessageDeleteError
		var msgMissing *store.MessageNotFoundError
		lineOf := func(match func(row commentDeleteLine) bool) int {
			for _, row := range rows {
				if match(row) {
					return row.Line
				}
			}
			return 0
		}
		switch {
		case errors.As(err, &missing):
			// The failing row is the first row for the missing id, unless that
			// row deleted the whole thread (Seq 0) and a later row for the same
			// id came after it; duplicate (id, seq) rows are rejected by the
			// parser, so at most one Seq 0 row exists per id.
			line := 0
			firstSeq0 := false
			for _, row := range rows {
				if row.ID != missing.ID {
					continue
				}
				if line == 0 {
					line = row.Line
					firstSeq0 = *row.Seq == 0
					continue
				}
				if firstSeq0 {
					line = row.Line
				}
				break
			}
			if line > 0 {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: line %d: comment %q not found in this repository; batch rolled back, nothing deleted\n", line, missing.ID)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: comment %q not found in this repository; batch rolled back, nothing deleted\n", missing.ID)
			}
		case errors.As(err, &rootErr):
			line := lineOf(func(row commentDeleteLine) bool { return row.ID == rootErr.ID && *row.Seq > 0 && *row.Seq <= 1 })
			if line > 0 {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: line %d: cannot delete the root message (delete the whole comment instead); batch rolled back, nothing deleted\n", line)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: cannot delete the root message (delete the whole comment instead); batch rolled back, nothing deleted\n")
			}
		case errors.As(err, &msgMissing):
			line := lineOf(func(row commentDeleteLine) bool { return row.ID == msgMissing.ID && *row.Seq == msgMissing.Seq })
			if line > 0 {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: line %d: %v; batch rolled back, nothing deleted\n", line, msgMissing)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment delete: %v; batch rolled back, nothing deleted\n", msgMissing)
			}
		default:
			fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", err)
		}
		return 1
	}
	if pf.bools["json"] {
		return c.encodeCLICommentsScoped(repo, db, updated, scopes, sub)
	}
	for i, cm := range updated {
		if *rows[i].Seq == 0 {
			fmt.Fprintf(c.stdout, "%s deleted\n", cm.ID)
		} else {
			fmt.Fprintf(c.stdout, "deleted %s message %d (%d messages)\n", cm.ID, *rows[i].Seq, len(cm.Messages))
		}
	}
	return 0
}

// commonScopeOf returns the shared scope when every non-empty entry equals
// the first one, otherwise "".
func commonScopeOf(scopes []string) string {
	common := ""
	for _, sc := range scopes {
		if sc == "" {
			continue
		}
		if common == "" {
			common = sc
			continue
		}
		if sc != common {
			return ""
		}
	}
	return common
}

// cmdDeleteAll deletes every comment matching the evaluated scope and the
// --status/--path/--author/--text filters, or previews that selection with
// --dry-run.
func (c *commentCLI) cmdDeleteAll(pf parsedFlags, statusFilter []string, actor store.Actor, timeWin timeWindow) int {
	var db *store.DB
	var spec scopeSpec
	var comments map[string]map[string]comment.Comment
	var outdated map[string]map[string]bool
	var known, ok bool
	if pf.bools["dry-run"] {
		_, db, spec, comments, outdated, known, ok = c.resolveCommentScopeReadOnly("delete", pf)
	} else {
		_, db, spec, comments, outdated, known, ok = c.resolveCommentScope("delete", pf)
	}
	if !ok {
		return 1
	}
	defer db.Close()
	if !known {
		if pf.values["scope"] != "" {
			fmt.Fprintln(c.stderr, "diffwalk comment delete: --all cannot tell outdated state for an explicit --scope; drop --scope or pass --base/--head instead")
		} else {
			fmt.Fprintln(c.stderr, "diffwalk comment delete: --all needs the comment scope to be derived from the current work tree (pass --base/--head so outdated state is known)")
		}
		return 1
	}
	filterSet := map[string]bool{}
	for _, st := range statusFilter {
		filterSet[st] = true
	}
	comments = filterCommentsByTime(filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(comments, pf.multi["author"]), pf.multi["path"]), pf.multi["text"]), timeWin)
	var ids []string
	for path, byID := range comments {
		for id, cm := range byID {
			if len(filterSet) > 0 {
				st := commentStatusType(cm.Resolved, known && outdated[path][id])
				if !filterSet[st] {
					continue
				}
			}
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	dryRun := pf.bools["dry-run"]
	done := ids
	if len(ids) == 0 {
		if pf.bools["json"] {
			return c.writeBulkJSONMode("deleted", spec.key, ids, dryRun)
		}
		fmt.Fprintln(c.stdout, "no comments")
		return 0
	}
	if !dryRun {
		cms, _, err := db.DeleteCommentsMany(ids)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", err)
			return 1
		}
		done = make([]string, 0, len(cms))
		for _, cm := range cms {
			done = append(done, cm.ID)
		}
	}
	if pf.bools["json"] {
		return c.writeBulkJSONMode("deleted", spec.key, done, dryRun)
	}
	for _, id := range done {
		if dryRun {
			fmt.Fprintf(c.stdout, "%s %s by %s\n", id, bulkVerb("deleted", true), actor.Name)
		} else {
			fmt.Fprintf(c.stdout, "%s deleted\n", id)
		}
	}
	return 0
}

// requireActor parses the mandatory --as identity for CLI writes. The source
// recorded for CLI writes is always claude.
func requireActor(c *commentCLI, pf parsedFlags) (store.Actor, bool) {
	name := strings.TrimSpace(pf.values["as"])
	if name == "" {
		fmt.Fprintln(c.stderr, "diffwalk comment: --as <name> is required (for example --as Claude)")
		return store.Actor{}, false
	}
	return store.Actor{Name: name, Source: comment.SourceClaude}, true
}

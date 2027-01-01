package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// statusIDs runs `list --json` with the given extra args and counts the
// returned comments by their real three-type status.
func statusIDs(t *testing.T, r cliRepo, args ...string) map[string]int {
	t.Helper()
	code, out, errs := r.run(t, "", append([]string{"list", "--json"}, args...)...)
	if code != 0 {
		t.Fatalf("list %v: code=%d errs=%q", args, code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("list json: %v", err)
	}
	counts := map[string]int{}
	for _, it := range items {
		status := "open"
		if it.Resolved {
			status = "resolved"
		}
		if it.Outdated {
			status = "outdated"
		}
		counts[status]++
	}
	return counts
}

func TestCommentStatusUnresolvedFilter(t *testing.T) {
	r := summarySortRepo(t)
	// Fixture: a.txt 2 open, b.txt 3 resolved (includes a message-2 reply? no:
	// b.txt 3 comments all resolved), c.txt 2 open + 1 outdated -> open 4,
	// resolved 3, outdated 1.
	all := statusIDs(t, r)
	if all["open"] != 4 || all["resolved"] != 3 || all["outdated"] != 1 {
		t.Fatalf("fixture counts = %v", all)
	}
	// unresolved = open + outdated (5 comments).
	un := statusIDs(t, r, "--status", "unresolved")
	if un["open"] != 4 || un["outdated"] != 1 || un["resolved"] != 0 || un["open"]+un["outdated"] != 5 {
		t.Fatalf("unresolved = %v", un)
	}
	// Case-insensitive and trimmed.
	if got := statusIDs(t, r, "--status", " Unresolved "); got["open"] != 4 || got["outdated"] != 1 || got["resolved"] != 0 {
		t.Fatalf("case-insensitive unresolved = %v", got)
	}
	// Combining unresolved with resolved covers all three states.
	combo := statusIDs(t, r, "--status", "unresolved", "--status", "resolved")
	if combo["open"] != 4 || combo["resolved"] != 3 || combo["outdated"] != 1 {
		t.Fatalf("unresolved+resolved = %v", combo)
	}
	// Comma-separated form.
	if got := statusIDs(t, r, "--status", "unresolved,resolved"); got["resolved"] != 3 || got["open"] != 4 {
		t.Fatalf("comma form = %v", got)
	}

	// summary --status unresolved: counts only open + outdated.
	code, out, errs := r.run(t, "", "summary", "--json", "--status", "unresolved")
	if code != 0 {
		t.Fatalf("summary unresolved: code=%d errs=%q", code, errs)
	}
	var sum cliSummary
	if err := json.Unmarshal([]byte(out), &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Counts.Total != 5 || sum.Counts.Open != 4 || sum.Counts.Outdated != 1 || sum.Counts.Resolved != 0 {
		t.Fatalf("summary unresolved counts = %+v", sum.Counts)
	}
	// Path rows follow: a.txt 2 open, c.txt 2 open + 1 outdated; b.txt gone.
	if len(sum.Paths) != 2 || sum.Paths[0].Path != "a.txt" || sum.Paths[1].Path != "c.txt" {
		t.Fatalf("summary unresolved paths = %+v", sum.Paths)
	}

	// review --status unresolved: per-file counts exclude resolved; check
	// open/outdated split stays real-state based.
	code, out, errs = r.run(t, "", "review", "--json", "--status", "unresolved")
	if code != 0 {
		t.Fatalf("review unresolved: code=%d errs=%q", code, errs)
	}
	var rev reviewResult
	if err := json.Unmarshal([]byte(out), &rev); err != nil {
		t.Fatal(err)
	}
	if rev.Comments.Total != 5 || rev.Comments.Open != 4 || rev.Comments.Outdated != 1 || rev.Comments.Resolved != 0 {
		t.Fatalf("review unresolved comments = %+v", rev.Comments)
	}
	// review --check --status unresolved still reports open=4, outdated=1.
	code, out, _ = r.run(t, "", "review", "--json", "--check", "--status", "unresolved")
	if code != 1 {
		t.Fatalf("review check unresolved exit = %d, want 1", code)
	}
	if err := json.Unmarshal([]byte(out), &rev); err != nil || rev.Check == nil || rev.Check.Open != 4 || rev.Check.Outdated != 1 || rev.Check.OK {
		t.Fatalf("review check = %+v (%v)", rev.Check, err)
	}

	// export --status unresolved exports open + outdated Markdown, not resolved.
	code, out, errs = r.run(t, "", "export", "--status", "unresolved")
	if code != 0 || !strings.Contains(out, "a1") || !strings.Contains(out, "c3") || strings.Contains(out, "b1") {
		t.Fatalf("export unresolved: code=%d stderr=%q out=%q", code, errs, out)
	}
}

func TestCommentStatusUnresolvedErrorsAndCompletion(t *testing.T) {
	r := summarySortRepo(t)
	// Unknown value lists unresolved in the accepted set.
	code, _, errs := r.run(t, "", "list", "--status", "bogus")
	if code != 2 || !strings.Contains(errs, "use open, resolved, outdated or unresolved") {
		t.Fatalf("unknown status: code=%d stderr=%q", code, errs)
	}
	// Empty value wording for every subcommand that accepts --status.
	for _, sub := range [][]string{
		{"list"}, {"export"}, {"summary"}, {"review"}, {"delete", "--all", "--as", "Claude"}, {"send", "--to", "x"},
	} {
		args := append(append([]string{}, sub...), "--status=")
		code, _, errs := r.run(t, "", args...)
		if code != 2 || !strings.Contains(errs, "--status needs a value (use open, resolved, outdated or unresolved)") {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	// send still accepts only open: unresolved is rejected under its own name.
	code, _, errs = r.run(t, "", "send", "--to", "x", "--status", "unresolved")
	if code != 2 || !strings.Contains(errs, "--status unresolved is not supported: only open comments can be sent") {
		t.Fatalf("send unresolved: code=%d stderr=%q", code, errs)
	}
	// delete --all --status unresolved removes open + outdated, keeps resolved.
	code, out, errs := r.run(t, "", "delete", "--all", "--status", "unresolved", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("delete dry-run unresolved: code=%d stderr=%q", code, errs)
	}
	var bulk cliBulkResult
	if err := json.Unmarshal([]byte(out), &bulk); err != nil || bulk.Count != 5 || !bulk.DryRun {
		t.Fatalf("delete dry-run result = %+v (%v)", bulk, err)
	}
	// Completion scripts offer unresolved for --status.
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s completion: code=%d stderr=%q", shell, code, errs)
		}
		if !strings.Contains(out, "unresolved") {
			t.Fatalf("%s completion missing unresolved status value", shell)
		}
		if shell == "zsh" && !strings.Contains(out, "--status) compadd -- open resolved outdated unresolved ; return ;;") {
			t.Fatalf("%s completion missing --status value hint", shell)
		}
		if shell == "fish" && !strings.Contains(out, "-l 'status' -x -a 'open resolved outdated unresolved'") {
			t.Fatalf("%s completion missing --status unresolved hint", shell)
		}
	}
}

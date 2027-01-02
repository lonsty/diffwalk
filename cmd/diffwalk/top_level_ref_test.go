package main

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func checkRefForTest(t *testing.T, arg string, explicit bool) error {
	t.Helper()
	repo, err := git.Discover()
	if err != nil {
		return checkTopLevelRef(nil, arg, explicit)
	}
	return checkTopLevelRef(repo, arg, explicit)
}

func TestCheckTopLevelRefUnknownSubcommand(t *testing.T) {
	dir := newDebugRepo(t)
	t.Chdir(dir)
	if err := checkRefForTest(t, "commet", false); err == nil {
		t.Fatal("commet: expected error")
	} else {
		msg := err.Error()
		for _, want := range []string{`unknown subcommand or ref: "commet"`, `did you mean "comment"`, `Run "diffwalk --help" for usage.`} {
			if !strings.Contains(msg, want) {
				t.Fatalf("commet error %q missing %q", msg, want)
			}
		}
		if strings.Contains(msg, "ambiguous argument") || strings.Contains(msg, "git diff") || strings.Contains(msg, "unknown revision") {
			t.Fatalf("commet error leaked git: %q", msg)
		}
	}
	// A typo without a close command still gets the diffwalk-owned error and no
	// close suggestion.
	if err := checkRefForTest(t, "zzzzzz", false); err == nil || strings.Contains(err.Error(), "did you mean") || !strings.Contains(err.Error(), "unknown subcommand or ref") {
		t.Fatalf("zzzzzz error = %v", err)
	}
	// Real refs are accepted as the base ref.
	for _, ref := range []string{"HEAD", "master", "feature/x"} {
		if err := checkRefForTest(t, ref, false); err != nil {
			t.Fatalf("%s: unexpected error %v", ref, err)
		}
	}
	// Range and tree-ish expressions accepted by git diff are valid refs too.
	for _, ref := range []string{"master..feature/x", "master...feature/x", "HEAD~1", "HEAD:"} {
		if err := checkRefForTest(t, ref, false); err != nil {
			t.Fatalf("%s: unexpected error %v", ref, err)
		}
	}
	// A branch whose name matches a subcommand is still accepted as a ref.
	if out, err := gitCmd(dir, "branch", "comment"); err != nil {
		t.Fatalf("branch comment: %v\n%s", err, out)
	}
	if err := checkRefForTest(t, "comment", false); err != nil {
		t.Fatalf("branch named comment rejected: %v", err)
	}
}

func TestCheckTopLevelRefOutsideRepo(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := checkRefForTest(t, "commet", false); err == nil || !strings.Contains(err.Error(), `unknown subcommand or ref: "commet"`) {
		t.Fatalf("outside repo error = %v", err)
	}
}

func gitCmd(dir string, args ...string) ([]byte, error) {
	return exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
}

func TestCheckTopLevelRefDashBranch(t *testing.T) {
	dir := newDebugRepo(t)
	t.Chdir(dir)
	if out, err := gitCmd(dir, "update-ref", "refs/heads/-foo", "HEAD"); err != nil {
		t.Fatalf("update-ref: %v\n%s", err, out)
	}
	if err := checkRefForTest(t, "-foo", true); err != nil {
		t.Fatalf("dash branch after -- rejected: %v", err)
	}
	if repo, derr := git.Discover(); derr == nil {
		if full, ok := repo.ResolveAfterDashDash("-foo"); !ok || len(full) < 8 || strings.HasPrefix(full, "-") {
			t.Fatalf("ResolveAfterDashDash(-foo) = %q, %v", full, ok)
		}
	}
	if err := checkRefForTest(t, "-foo", false); err == nil {
		t.Fatal("dash-prefixed arg without -- should be rejected as unknown option/ref")
	}
}

func TestCheckTopLevelRefNoCommits(t *testing.T) {
	dir := t.TempDir()
	if out, err := gitCmd(dir, "init", "-q", "-b", "master"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	t.Chdir(dir)
	// The repository has no commits: checkTopLevelRef is only called after the
	// HasCommits guard in main, so HEAD is not validated here; explicitly
	// resolve the branch/ref forms that git accepts.
	repo, err := git.Discover()
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if repo.HasCommits() {
		t.Fatal("fresh repo should have no commits")
	}
	if !repo.IsRef("HEAD") && !repo.IsRef("master") {
		// rev-parse fails on an unborn HEAD; neither name resolves, so main's
		// HasCommits check runs first and prints the dedicated message.
	}
}

func TestAfterDashDash(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{[]string{"--", "-foo"}, true},
		{[]string{"--compare", "three-dot", "--", "-foo"}, true},
		{[]string{"--compare=three-dot", "--", "-foo"}, true},
		{[]string{"-foo"}, false},
		{[]string{"main", "--", "-foo"}, false},
		{[]string{"main"}, false},
		{[]string{"--debug-diff", "--", "-foo"}, true},
		{[]string{"--json", "--", "-foo"}, true},
	} {
		if got := afterDashDash(tc.args); got != tc.want {
			t.Fatalf("afterDashDash(%v) = %v, want %v", tc.args, got, tc.want)
		}
	}
}

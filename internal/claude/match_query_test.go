package claude

import "testing"

func TestMatchQueryMultiTerm(t *testing.T) {
	s := Session{PID: 1, SessionID: "9f8e7d6c-2", Name: "gamma", CWD: "/Work/Repo/alpha"}
	cases := []struct {
		q    string
		want bool
	}{
		// Single terms keep the old behaviour.
		{"", true}, {"   ", true}, {"9f8e", true}, {"GAMMA", true}, {"work/repo", true}, {"alpha", true},
		// Multiple terms are AND-ed; each may hit a different field.
		{"gamma work", true}, {"work gamma", true}, {"9f8e alpha", true}, {"gamma 9f8e repo", true},
		// A term that hits nothing fails the whole query.
		{"gamma nowhere", false}, {"gamma 9f8e zzz", false},
		// Terms must all match; dropped characters from the old single query
		// ("gamma work" as one substring) no longer count as a single term.
		{"gamma work alpha", true},
	}
	for _, tc := range cases {
		if got := s.MatchQuery(tc.q); got != tc.want {
			t.Fatalf("MatchQuery(%q) = %v, want %v", tc.q, got, tc.want)
		}
	}
	// The ~ short-home form also participates in each term.
	h := Session{PID: 2, SessionID: "abc", Name: "delta", CWD: ShortHome("/Work/Repo")}
	if h.CWD == "" {
		t.Skip("home unavailable for short form")
	}
	if !h.MatchQuery("delta repo") {
		t.Fatal("terms across name and cwd should match")
	}
}

// TestMatchQueryExclusionTerms guards "!word" excludes and a term made only of
// "!" characters stays a literal include term (matching the TUI filters).
func TestMatchQueryExclusionTerms(t *testing.T) {
	s := Session{PID: 1, SessionID: "9f8e7d6c-2", Name: "gamma", CWD: "/Work/Repo/alpha"}
	cases := []struct {
		q    string
		want bool
	}{
		{"gamma !alpha", false},
		{"gamma !zzz", true},
		{"!nowhere", true},
		{"!!", false}, // literal "!!" is not in any field
		{"!", false},
	}
	for _, tc := range cases {
		if got := s.MatchQuery(tc.q); got != tc.want {
			t.Fatalf("MatchQuery(%q) = %v, want %v", tc.q, got, tc.want)
		}
	}
	// A session whose path contains a literal "!" still matches "!!" as a
	// literal term and is not excluded by it.
	bang := Session{PID: 2, SessionID: "abc", Name: "wow!!", CWD: "/Work/Repo"}
	if !bang.MatchQuery("!!") {
		t.Fatal("literal !! should match a session containing !!, not exclude it")
	}
	if bang.MatchQuery("!wow") {
		t.Fatal("!wow should exclude name wow!!")
	}
}

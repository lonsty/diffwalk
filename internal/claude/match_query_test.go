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

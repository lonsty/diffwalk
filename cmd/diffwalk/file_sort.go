package main

import (
	"fmt"
	"sort"
	"strings"
)

// fileSortKeys are the accepted --sort values for the file lists of mark list
// and comment review. markListSortKeys leaves out comments, which only
// comment review can count.
var fileSortKeys = []string{"path", "size", "added", "deleted", "status", "low", "reviewed", "unreviewed", "comments", "open", "outdated", "unresolved", "bookmarks"}

var markListSortKeys = []string{"path", "size", "added", "deleted", "status", "low", "reviewed", "unreviewed"}

// fileSortRow is the sortable view of one changed file.
type fileSortRow struct {
	path      string
	status    string
	added     int
	deleted   int
	low       int // 1 for low-attention
	reviewed  int // 1 when reviewed
	comments  int // comment count (comment review only)
	open      int // open comments (comment review only)
	outdated  int // outdated comments (comment review only)
	bookmarks int // bookmarks of the file (comment review only)
}

// parseFileSort validates a --sort value against allowed; an empty value means
// the default path order.
func parseFileSort(sub, raw string, allowed []string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "" {
		return "path", nil
	}
	for _, k := range allowed {
		if v == k {
			return k, nil
		}
	}
	return "", fmt.Errorf("unknown --sort %q (use %s)", raw, strings.Join(allowed, ", "))
}

// fileStatusRank orders status letters A, D, M, R, then unknown/untracked
// last, so '?' (0x3F) does not sort before 'A' as raw byte comparison would.
func fileStatusRank(s string) int {
	switch s {
	case "A":
		return 0
	case "D":
		return 1
	case "M":
		return 2
	case "R":
		return 3
	}
	return 4
}

// sortFileRows orders rows in place by key, ties broken by path ascending;
// reverse flips the final order (ties included).
func sortFileRows(rows []fileSortRow, key string, reverse bool) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		switch key {
		case "size":
			sa, sb := a.added+a.deleted, b.added+b.deleted
			if sa != sb {
				return sa > sb
			}
		case "added":
			if a.added != b.added {
				return a.added > b.added
			}
		case "deleted":
			if a.deleted != b.deleted {
				return a.deleted > b.deleted
			}
		case "status":
			ra, rb := fileStatusRank(a.status), fileStatusRank(b.status)
			if ra != rb {
				return ra < rb
			}
		case "low":
			if a.low != b.low {
				return a.low > b.low
			}
		case "reviewed":
			if a.reviewed != b.reviewed {
				return a.reviewed > b.reviewed
			}
		case "unreviewed":
			if a.reviewed != b.reviewed {
				return a.reviewed < b.reviewed
			}
		case "comments":
			if a.comments != b.comments {
				return a.comments > b.comments
			}
		case "open":
			if a.open != b.open {
				return a.open > b.open
			}
		case "outdated":
			if a.outdated != b.outdated {
				return a.outdated > b.outdated
			}
		case "unresolved":
			ua, ub := a.open+a.outdated, b.open+b.outdated
			if ua != ub {
				return ua > ub
			}
		case "bookmarks":
			if a.bookmarks != b.bookmarks {
				return a.bookmarks > b.bookmarks
			}
		}
		return a.path < b.path
	})
	if reverse {
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}
	}
}

// b2i turns a bool into 0/1 for the sort row comparisons.
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

package main

import (
	"fmt"
	"sort"
	"strings"
)

// fileSortKeys are the accepted --sort values for the file lists of mark list
// and comment review.
var fileSortKeys = []string{"path", "size", "added", "deleted", "status"}

// fileSortRow is the sortable view of one changed file.
type fileSortRow struct {
	path    string
	status  string
	added   int
	deleted int
}

// parseFileSort validates a --sort value; an empty value means the default
// path order.
func parseFileSort(sub, raw string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "" {
		return "path", nil
	}
	for _, k := range fileSortKeys {
		if v == k {
			return k, nil
		}
	}
	return "", fmt.Errorf("unknown --sort %q (use %s)", raw, strings.Join(fileSortKeys, ", "))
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
		}
		return a.path < b.path
	})
	if reverse {
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}
	}
}

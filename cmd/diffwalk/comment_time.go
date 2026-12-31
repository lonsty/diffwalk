package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
)

// parseTimeFilter parses a --since/--until value:
//   - RFC3339 / RFC3339Nano (for example "2026-12-30T08:00:00Z" or with an
//     explicit offset such as "+08:00"),
//   - a date "YYYY-MM-DD" in UTC; with isUntil a date means the end of that
//     UTC day (23:59:59.999999999), otherwise the start of the day,
//   - "now",
//   - a relative age such as "30m", "2h", "7d" or "1w" (d = 24h, w = 7*24h),
//     anchored at now (the value is in the past).
//
// Times returned without an explicit offset (dates) are UTC.
func parseTimeFilter(raw string, isUntil bool, now time.Time) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, fmt.Errorf("needs a value")
	}
	if s == "now" {
		return now.UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		if t.IsZero() {
			return time.Time{}, fmt.Errorf("time %q is the zero instant; use a real timestamp", raw)
		}
		return t, nil
	}
	if len(s) == len("2006-01-02") {
		if d, err := time.ParseInLocation("2006-01-02", s, time.UTC); err == nil {
			if isUntil {
				return d.Add(24*time.Hour - time.Nanosecond), nil
			}
			return d, nil
		}
	}
	if dur, err := parseRelativeAge(s); err == nil {
		return now.Add(-dur).UTC(), nil
	} else if err != errNotRelativeAge {
		return time.Time{}, fmt.Errorf("invalid relative age %q: %v", raw, err)
	}
	return time.Time{}, fmt.Errorf("invalid time %q (use RFC3339 like 2026-12-30T08:00:00Z, a date like 2026-12-30, a relative age like 30m/2h/7d/1w, or now)", raw)
}

var errNotRelativeAge = fmt.Errorf("not a relative age")

// parseRelativeAge parses "<number><unit>" where unit is s, m, h, d or w,
// rejecting values that would overflow time.Duration.
func parseRelativeAge(s string) (time.Duration, error) {
	if len(s) < 2 {
		return 0, errNotRelativeAge
	}
	unit := s[len(s)-1]
	n, err := strconv.ParseInt(s[:len(s)-1], 10, 64)
	if err != nil || n < 0 {
		return 0, errNotRelativeAge
	}
	var perUnit time.Duration
	switch unit {
	case 's':
		perUnit = time.Second
	case 'm':
		perUnit = time.Minute
	case 'h':
		perUnit = time.Hour
	case 'd':
		perUnit = 24 * time.Hour
	case 'w':
		perUnit = 7 * 24 * time.Hour
	default:
		return 0, errNotRelativeAge
	}
	if n > int64(math.MaxInt64)/int64(perUnit) {
		return 0, fmt.Errorf("value is too large")
	}
	return time.Duration(n) * perUnit, nil
}

// timeWindow is the parsed --since/--until pair. Explicit has flags keep a
// zero instant (rejected at parse time, but kept as a defensive measure)
// from being treated as "unbounded".
type timeWindow struct {
	since time.Time
	until time.Time
	hasS  bool
	hasU  bool
}

func (w timeWindow) active() bool { return w.hasS || w.hasU }

// filterCommentsByTime keeps only comment threads whose creation time falls
// inside [since, until] (each bound is optional when zero).
func filterCommentsByTime(comments map[string]map[string]comment.Comment, w timeWindow) map[string]map[string]comment.Comment {
	if !w.active() {
		return comments
	}
	out := map[string]map[string]comment.Comment{}
	for path, byID := range comments {
		for id, cm := range byID {
			if w.hasS && cm.CreatedAt.Before(w.since) {
				continue
			}
			if w.hasU && cm.CreatedAt.After(w.until) {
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

// validateTimeFilters parses --since/--until for sub, writing a usage error
// and returning ok=false when a value is blank or unparseable. The parse of
// relative ages is anchored at the current time.
func (c *commentCLI) validateTimeFilters(sub string, pf parsedFlags) (timeWindow, bool) {
	var w timeWindow
	now := c.now()
	if raw, ok := pf.values["since"]; ok {
		t, err := parseTimeFilter(raw, false, now)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --since %v\n", sub, err)
			return timeWindow{}, false
		}
		w.since = t
		w.hasS = true
	}
	if raw, ok := pf.values["until"]; ok {
		t, err := parseTimeFilter(raw, true, now)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment %s: --until %v\n", sub, err)
			return timeWindow{}, false
		}
		w.until = t
		w.hasU = true
	}
	return w, true
}

// now returns the clock used for relative time filters (overridable in tests
// through the timeNow variable).
func (c *commentCLI) now() time.Time {
	if timeNow != nil {
		return timeNow()
	}
	return time.Now()
}

// timeNow is the injectable clock for relative --since/--until parsing.
var timeNow = time.Now

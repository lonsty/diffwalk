package ui

import (
	"reflect"
	"testing"
)

func TestOutdatedCardCacheMatchesUncached(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	c := Comment{ID: "c1", Old: 1, New: 1, Quote: "one", Resolved: false,
		Messages: []Message{{Seq: 1, Author: "alice", Body: "a body line"}}}
	m.comments = map[string]map[string]Comment{
		"a.txt": {"c1": c},
	}
	m.outdatedComments = map[string]map[string]bool{"a.txt": {"c1": true}}
	m.reattachID = "c1"

	// Cached model (shares initialized cardWrapCache) and an uncached one.
	cached := m
	cached.cardWrapCache = &cardWrapCache{}
	uncached := m
	uncached.cardWrapCache = nil

	for _, width := range []int{100, 60} {
		got := cached.reattachInfoCardLines(width)
		want := uncached.reattachInfoCardLines(width)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("width %d: cached card differs from uncached", width)
		}
		// Repeat call reuses the cache and matches.
		if again := cached.reattachInfoCardLines(width); !reflect.DeepEqual(again, want) {
			t.Fatalf("width %d: repeated cached card differs", width)
		}
		if h1, h2 := cached.reattachInfoCardHeight(), uncached.reattachInfoCardHeight(); h1 != h2 {
			t.Fatalf("height %d vs %d", h1, h2)
		}
	}

	// Resolved toggle changes output and invalidates.
	resolved := cached
	resolved.comments = map[string]map[string]Comment{"a.txt": {"c1": c}}
	rc := c
	rc.Resolved = true
	resolved.comments["a.txt"]["c1"] = rc
	got := resolved.reattachInfoCardLines(100)
	uncRes := uncached
	uncRes.comments = resolved.comments
	want := uncRes.reattachInfoCardLines(100)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("resolved toggle card differs")
	}

	// Content change invalidates.
	changed := cached
	changed.comments = map[string]map[string]Comment{"a.txt": {"c1": c}}
	cc := c
	cc.Messages = []Message{{Seq: 1, Author: "alice", Body: "a much longer changed body"}}
	changed.comments["a.txt"]["c1"] = cc
	got = changed.reattachInfoCardLines(100)
	uncCh := uncached
	uncCh.comments = changed.comments
	want = uncCh.reattachInfoCardLines(100)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("content change card differs")
	}

	// Icons toggle invalidates.
	noIcons := cached
	noIcons.opts.Icons = !cached.opts.Icons
	got = noIcons.reattachInfoCardLines(100)
	uncNI := uncached
	uncNI.opts.Icons = noIcons.opts.Icons
	want = uncNI.reattachInfoCardLines(100)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("icons toggle card differs")
	}
}

func TestPreAttachCardCacheMatchesUncached(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", Old: 1, New: 1, Quote: "one",
			Messages: []Message{{Seq: 1, Author: "alice", Body: "body"}}}},
	}
	m.outdatedComments = map[string]map[string]bool{"a.txt": {"c1": true}}
	m.hasPreAttach = true
	m.reattachID = "c1"
	cached := m
	cached.cardWrapCache = &cardWrapCache{}
	uncached := m
	uncached.cardWrapCache = nil
	if got, want := cached.preAttachCardLines(100), uncached.preAttachCardLines(100); !reflect.DeepEqual(got, want) {
		t.Fatalf("pre-attach cached card differs from uncached")
	}
	// reattach variant and card variant must not collide.
	if got, want := cached.reattachInfoCardLines(100), uncached.reattachInfoCardLines(100); !reflect.DeepEqual(got, want) {
		t.Fatalf("reattach card after pre-attach differs")
	}
}

func TestOutdatedCardCacheInvalidatesOnAnchorLineChange(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.width, m.height = 100, 30
	m.comments = map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", Old: 1, New: 1, Quote: "one",
			Messages: []Message{{Seq: 1, Author: "alice", Body: "body"}}}},
	}
	m.outdatedComments = map[string]map[string]bool{"a.txt": {"c1": true}}
	m.reattachID = "c1"
	cached := m
	cached.cardWrapCache = &cardWrapCache{}
	_ = cached.reattachInfoCardLines(100) // warm cache with was new 1

	moved := cached
	moved.comments = map[string]map[string]Comment{
		"a.txt": {"c1": {ID: "c1", Old: 0, New: 2, Quote: "one",
			Messages: []Message{{Seq: 1, Author: "alice", Body: "body"}}}},
	}
	got := moved.reattachInfoCardLines(100)
	unc := m
	unc.cardWrapCache = nil
	unc.comments = moved.comments
	want := unc.reattachInfoCardLines(100)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("anchor line change reused stale card:\n got=%q\nwant=%q", got, want)
	}
}

package ui

import (
	"reflect"
	"testing"
)

// TestModelFeatureStateGrouped guards the feature-unit layout: comment and
// outdated-mode state belongs to the embedded commentState/outdatedState
// units instead of being declared flat on model. New state should go into
// its feature unit, not grow the top-level model.
func TestModelFeatureStateGrouped(t *testing.T) {
	mt := reflect.TypeOf(model{})
	commentUnit := reflect.TypeOf(commentState{})
	outdatedUnit := reflect.TypeOf(outdatedState{})
	direct := map[string]bool{}
	for i := 0; i < mt.NumField(); i++ {
		direct[mt.Field(i).Name] = true
	}

	for _, name := range []string{
		"comments", "outdatedComments", "foldedComments", "nextCommentID",
		"clipOut", "commentsDir", "exported",
	} {
		if direct[name] {
			t.Fatalf("model must not declare %q directly; it belongs to commentState", name)
		}
		if _, ok := commentUnit.FieldByName(name); !ok {
			t.Fatalf("commentState missing field %q", name)
		}
	}
	for _, name := range []string{"reattachID", "hasPreAttach", "preAttachOld", "preAttachNew"} {
		if direct[name] {
			t.Fatalf("model must not declare %q directly; it belongs to outdatedState", name)
		}
		if _, ok := outdatedUnit.FieldByName(name); !ok {
			t.Fatalf("outdatedState missing field %q", name)
		}
	}
	// The editor remains an independent value type, not flattened into model.
	if f, ok := mt.FieldByName("editor"); !ok || f.Type != reflect.TypeOf(commentEditor{}) {
		t.Fatal("model should hold an independent commentEditor value")
	}
}

// TestModelDiffStateGrouped guards that diff and search state live in the
// embedded diffState/searchState units instead of growing the top-level
// model.
func TestModelDiffStateGrouped(t *testing.T) {
	mt := reflect.TypeOf(model{})
	direct := map[string]bool{}
	for i := 0; i < mt.NumField(); i++ {
		direct[mt.Field(i).Name] = true
	}
	diffUnit := reflect.TypeOf(diffState{})
	for _, name := range []string{
		"diffPath", "diffOldPath", "diffFile", "diffRaw", "diffLines", "diffPlain",
		"diffMeta", "diffLineText", "diffHunks", "diffOff", "diffCur", "diffDisplay",
		"diffCodePos", "diffFull", "diffLoading", "diffOpened", "diffGen", "clickCode",
	} {
		if direct[name] {
			t.Fatalf("model must not declare %q directly; it belongs to diffState", name)
		}
		if _, ok := diffUnit.FieldByName(name); !ok {
			t.Fatalf("diffState missing field %q", name)
		}
	}
	searchUnit := reflect.TypeOf(searchState{})
	for _, name := range []string{"searchMode", "searchQuery", "searchHits", "searchIdx"} {
		if direct[name] {
			t.Fatalf("model must not declare %q directly; it belongs to searchState", name)
		}
		if _, ok := searchUnit.FieldByName(name); !ok {
			t.Fatalf("searchState missing field %q", name)
		}
	}
}

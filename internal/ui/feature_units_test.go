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

// TestModelIsThinShell guards the final layout: the top-level model keeps
// only infrastructure, independent component values and the embedded feature
// state units. New state belongs in a feature unit, not on the shell.
func TestModelIsThinShell(t *testing.T) {
	mt := reflect.TypeOf(model{})
	allowed := map[string]bool{
		// infrastructure
		"repo": true, "opts": true, "theme": true, "store": true,
		// embedded feature state units
		"changeListState": true, "headerState": true, "frameState": true,
		"inputState": true, "diffState": true, "searchState": true,
		"commentState": true, "outdatedState": true,
		// independent component values / repo picker mode
		"editor": true, "picker": true, "rps": true, "claudePage": true,
		"prevPage": true, "startDir": true, "fromPicker": true, "quit": true,
	}
	for i := 0; i < mt.NumField(); i++ {
		name := mt.Field(i).Name
		if !allowed[name] {
			t.Fatalf("model declares %q directly; move it into a feature state unit", name)
		}
	}
	// The grouped units own the rest.
	type unitField struct {
		typ   reflect.Type
		names []string
	}
	units := []unitField{
		{reflect.TypeOf(changeListState{}), []string{"source", "target", "compare", "fingerprints", "rangeScope", "head", "status", "statusOK", "quick", "lastN", "files", "maxChange", "tree", "rows", "cursor", "offset", "showAll", "ignore", "ignoreErr", "listErr", "reloadGen", "reloading", "fetching", "fetchErr", "fetchGen"}},
		{reflect.TypeOf(headerState{}), []string{"hdr", "headerEditKey", "quickN", "quickNSelected"}},
		{reflect.TypeOf(frameState{}), []string{"width", "height", "cur", "notice", "noticeGen", "dispatch", "pendingConfirm", "showHelp", "helpOff", "helpTotal"}},
		{reflect.TypeOf(inputState{}), []string{"clickRow", "clickCol", "lastClick", "hoverRow", "hoverCol", "hoverChip", "hoverQuick", "quickClickKey", "quickClickAt"}},
	}
	for _, u := range units {
		for _, name := range u.names {
			if _, ok := u.typ.FieldByName(name); !ok {
				t.Fatalf("%s missing field %q", u.typ.Name(), name)
			}
		}
	}
}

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

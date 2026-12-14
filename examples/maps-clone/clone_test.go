package mapsclone

import (
	"maps"
	"slices"
	"testing"
)

func TestCloneCopiesEntriesNotReferents(t *testing.T) {
	src := map[string][]int{"room": {23}, "other": {24}}
	dst := maps.Clone(src)
	dst["room"][0] = 25
	if src["room"][0] != 25 {
		t.Fatal("shallow copy should share the existing slice data")
	}

	delete(dst, "other")
	dst["room"] = slices.Clone(dst["room"])
	dst["room"][0] = 26
	if src["room"][0] != 25 || len(src) != 2 {
		t.Fatal("changing isolated slice data or copying map entries affected source")
	}
}

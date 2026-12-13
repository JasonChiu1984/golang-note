package main

import "testing"

func TestAppendUsesCapacityAfterAddingAllElements(t *testing.T) {
	a := []int{1, 2, 3, 4, 5}
	b := a[1:4] // len=3, cap=4
	reused := append(b, 90)
	if a[4] != 90 || &reused[0] != &b[0] {
		t.Fatal("one extra element fits in the shared backing array")
	}
	grown := append(b, 91, 92)
	if a[4] != 90 || &grown[0] == &b[0] || len(grown) != 5 {
		t.Fatal("two extra elements exceed capacity and must not overwrite the original")
	}

	capped := a[1:3:3]
	capped[0] = 99
	if a[1] != 99 {
		t.Fatal("limiting capacity does not copy existing elements")
	}
	same := append(capped, []int{}...)
	if &same[0] != &a[1] {
		t.Fatal("appending zero elements does not require spare capacity")
	}
	separate := append(capped, 42)
	if &separate[0] == &a[1] || a[3] != 4 {
		t.Fatal("adding to a full capacity-limited slice must not overwrite the original")
	}
}

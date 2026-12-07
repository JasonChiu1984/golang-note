package main

import (
	"slices"
	"testing"
)

func TestLoopCaptureDeclaredAndAssigned(t *testing.T) {
	values := []int{10, 20, 30}
	var declared, assigned, withArgument []func() int
	bind := func(v int) func() int { return func() int { return v } }
	for _, v := range values {
		declared = append(declared, func() int { return v })
	}
	var v int
	for _, v = range values {
		assigned = append(assigned, func() int { return v })
		withArgument = append(withArgument, bind(v))
	}

	// Invoke after the loops. This isolates variable binding from scheduling.
	for _, tc := range []struct {
		name string
		read []func() int
		want []int
	}{
		{"declared in range clause", declared, []int{10, 20, 30}},
		{"outer variable assigned", assigned, []int{30, 30, 30}},
		{"current value passed as argument", withArgument, []int{10, 20, 30}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := make([]int, 0, len(tc.read))
			for _, read := range tc.read {
				got = append(got, read())
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("read %v, want %v", got, tc.want)
			}
		})
	}
}

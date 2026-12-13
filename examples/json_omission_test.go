package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestJSONOmitEmptyDistinguishesEmptyFromZero(t *testing.T) {
	type state struct{ Ready bool }
	zero := 0
	var typedNil *int
	data, err := json.Marshal(struct {
		Zero         int            `json:"zero,omitempty"`
		EmptyText    string         `json:"empty_text,omitempty"`
		EmptySlice   []int          `json:"empty_slice,omitempty"`
		EmptyMap     map[string]int `json:"empty_map,omitempty"`
		EmptyArray   [0]int         `json:"empty_array,omitempty"`
		NilInterface any            `json:"nil_interface,omitempty"`
		NilPointer   *int           `json:"nil_pointer,omitempty"`
		ZeroStruct   state          `json:"zero_struct,omitempty"`
		ZeroArray    [2]int         `json:"zero_array,omitempty"`
		ZeroTime     time.Time      `json:"zero_time,omitempty"`
		Pointer      *int           `json:"pointer,omitempty"`
		TypedNil     any            `json:"typed_nil,omitempty"`
	}{EmptySlice: []int{}, EmptyMap: map[string]int{}, Pointer: &zero, TypedNil: typedNil})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"zero_struct":{"Ready":false},"zero_array":[0,0],"zero_time":"0001-01-01T00:00:00Z","pointer":0,"typed_nil":null}`
	if string(data) != want {
		t.Fatalf("got %s; want %s", data, want)
	}
}

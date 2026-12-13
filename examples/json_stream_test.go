package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

var errTrendTailEarly = errors.New("tail requested before the first record was handled")

type stagedTrendReader struct {
	first, tail *strings.Reader
	released    bool
}

func (r *stagedTrendReader) Read(buf []byte) (int, error) {
	if r.first.Len() != 0 {
		return r.first.Read(buf)
	}
	if !r.released {
		return 0, errTrendTailEarly
	}
	return r.tail.Read(buf)
}

func TestTrendArrayReadsOneRowBeforeTail(t *testing.T) {
	newStaged := func() *stagedTrendReader {
		return &stagedTrendReader{
			first: strings.NewReader(`[{"tag":"AHU-01","flow":0},`),
			tail:  strings.NewReader(`{"tag":"AHU-02","flow":41}]`),
		}
	}
	var batch []trendRow
	if err := json.NewDecoder(newStaged()).Decode(&batch); !errors.Is(err, errTrendTailEarly) {
		t.Fatalf("whole-array decode: got %v, want gated-read error", err)
	}
	in := newStaged()
	count := 0
	err := walkTrendArray(in, func(row trendRow) error {
		count++
		if count == 1 {
			if row != (trendRow{Tag: "AHU-01", Flow: 0}) {
				t.Fatalf("first record: %+v", row)
			}
			in.released = true
		} else if count != 2 || row != (trendRow{Tag: "AHU-02", Flow: 41}) {
			t.Fatalf("record %d: %+v", count, row)
		}
		return nil
	})
	if err != nil || count != 2 {
		t.Fatalf("incremental decode: count=%d err=%v", count, err)
	}
}

func TestTrendArrayValidatesEnd(t *testing.T) {
	for _, in := range []string{`{}`, `[`, `[{"tag":"AHU-01"}`, `[] null`, `[] x`} {
		if err := walkTrendArray(strings.NewReader(in), func(trendRow) error { return nil }); err == nil {
			t.Errorf("accepted invalid input %q", in)
		}
	}
	if err := walkTrendArray(strings.NewReader("[] \r\n"), func(trendRow) error {
		t.Fatal("empty array unexpectedly visited a record")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	firstError := errors.New("consumer stopped")
	if err := walkTrendArray(strings.NewReader(`[{"tag":"AHU-01"}]`), func(trendRow) error {
		return firstError
	}); !errors.Is(err, firstError) {
		t.Fatalf("consumer error not passed through: %v", err)
	}
}

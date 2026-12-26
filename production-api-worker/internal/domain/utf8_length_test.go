package domain

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestUTF8LengthContract(t *testing.T) {
	for _, p := range []struct {
		value string
		limit int
		key   bool
	}{
		{strings.Repeat("a", 4096), 4096, false}, {strings.Repeat("a", 4097), 4096, false},
		{strings.Repeat("溫", 1365) + "a", 4096, false}, {strings.Repeat("溫", 1365) + "ab", 4096, false},
		{strings.Repeat("€", 1366), 4096, false}, {strings.Repeat("🙂", 1024), 4096, false}, {strings.Repeat("🙂", 1025), 4096, false},
		{strings.Repeat("a", 128), 128, true}, {strings.Repeat("a", 129), 128, true}, {strings.Repeat("é", 64), 128, true},
		{strings.Repeat("é", 65), 128, true}, {strings.Repeat("溫", 42) + "ab", 128, true}, {strings.Repeat("溫", 43), 128, true},
	} {
		var err error
		if p.key {
			err = ValidateIdempotencyKey(p.value)
		} else {
			err = ValidateJobInput(JobInput{Name: "fixture", Payload: p.value})
		}
		want := len(p.value) <= p.limit
		if (err == nil) != want || (!want && !errors.Is(err, ErrInvalidInput)) {
			t.Fatal("byte limit mismatch", len(p.value), p.limit, err)
		}
		t.Logf("key=%t chars=%d bytes=%d limit=%d valid=%t", p.key, utf8.RuneCountInString(p.value), len(p.value), p.limit, want)
	}
}

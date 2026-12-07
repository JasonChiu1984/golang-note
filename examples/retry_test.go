package main

import (
	"context"
	"errors"
	"os"
	"regexp"
	"testing"
)

func TestRetryHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := retry(ctx, func(context.Context) error {
		t.Fatal("called callback after the context was canceled")
		return nil
	}, 3)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("retry returned %v, want context.Canceled", err)
	}

	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	err = retry(ctx, func(received context.Context) error {
		if received != ctx {
			t.Fatal("callback did not receive the original context")
		}
		cancel()
		return received.Err()
	}, 3)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("retry returned %v, want context.Canceled", err)
	}
}

func TestRetryPreservesFinalCauseAndBudget(t *testing.T) {
	cause := errors.New("fixture failure")
	calls := 0
	err := retry(context.Background(), func(context.Context) error {
		calls++
		return cause
	}, 2)
	if calls != 2 || !errors.Is(err, cause) {
		t.Fatalf("calls=%d, error=%v; want two attempts and the original cause", calls, err)
	}
}

func TestRetryDocumentationMatchesExample(t *testing.T) {
	read := func(path string) []byte {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	re := regexp.MustCompile("(?ms)^func retry\\(.*?^}")
	doc := re.Find(read("../chapters/04-functions-errors-interfaces-generics.md"))
	code := re.Find(read("functions_errors_interfaces_generics.go"))
	if len(doc) == 0 || string(doc) != string(code) {
		t.Fatal("retry code in Chapter 04 and in the example must match")
	}
}

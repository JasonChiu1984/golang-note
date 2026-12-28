package crawler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"
)

type countedBody struct {
	io.Reader
	read   int
	closed bool
}

func (b *countedBody) Read(p []byte) (int, error) {
	n, err := b.Reader.Read(p)
	b.read += n
	return n, err
}
func (b *countedBody) Close() error { b.closed = true; return nil }

type terminalErrorReader struct{ err error }

func (r terminalErrorReader) Read([]byte) (int, error) { return 0, r.err }

func TestHTTPFetcherBodyLimit(t *testing.T) {
	const limit = 64
	for _, known := range []bool{false, true} {
		for _, size := range []int{0, 1, limit - 1, limit, limit + 1, 4096} {
			t.Run(fmt.Sprintf("known=%t/size=%d", known, size), func(t *testing.T) {
				source := strings.Repeat("x", size)
				body := &countedBody{Reader: strings.NewReader(source)}
				f := NewHTTPFetcher(time.Second, limit)
				f.client.Transport = redirectTransportFunc(func(r *http.Request) (*http.Response, error) {
					length := int64(-1)
					if known {
						length = int64(size)
					}
					return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: body, ContentLength: length, Request: r}, nil
				})
				page, err := f.Fetch(context.Background(), Task{URL: "https://example.test/page"})
				if !body.closed || body.read > limit+1 {
					t.Fatalf("closed=%v read=%d", body.closed, body.read)
				}
				if size > limit {
					if err == nil || len(page.Body) != 0 {
						t.Fatalf("truncated body accepted: bytes=%d err=%v", len(page.Body), err)
					}
				} else if err != nil || string(page.Body) != source || page.StatusCode != http.StatusOK {
					t.Fatalf("valid body failed: size=%d err=%v", len(page.Body), err)
				}
			})
		}
	}
}

func TestHTTPFetcherExactBoundaryReadError(t *testing.T) {
	sentinel := errors.New("terminal read error")
	body := &countedBody{Reader: io.MultiReader(strings.NewReader("abcd"), terminalErrorReader{err: sentinel})}
	f := NewHTTPFetcher(time.Second, 4)
	f.client.Transport = redirectTransportFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: body, ContentLength: -1, Request: r}, nil
	})
	if page, err := f.Fetch(context.Background(), Task{URL: "https://example.test/page"}); !errors.Is(err, sentinel) || len(page.Body) != 0 || !body.closed {
		t.Fatalf("page=%+v err=%v closed=%v", page, err, body.closed)
	}
}

func TestHTTPFetcherMaxInt64SmallBody(t *testing.T) {
	f := NewHTTPFetcher(time.Second, math.MaxInt64)
	f.client.Transport = redirectTransportFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("ok")), Request: r}, nil
	})
	if page, err := f.Fetch(context.Background(), Task{URL: "https://example.test/page"}); err != nil || string(page.Body) != "ok" {
		t.Fatal(page, err)
	}
}

func TestCrawlerRejectsOversizedPageInsteadOfPartialLinks(t *testing.T) {
	const prefix = "<title>partial</title><a href=\"/one\">one</a>"
	const suffix = "<a href=\"/two\">two</a>"
	f := NewHTTPFetcher(time.Second, int64(len(prefix)))
	f.client.Transport = redirectTransportFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(prefix + suffix)), ContentLength: -1, Request: r}, nil
	})
	store := NewMemoryStore()
	c, err := New(f, LinkParser{}, store, Config{Workers: 1, MaxDepth: 0, MaxRetries: 0})
	if err != nil {
		t.Fatal(err)
	}
	stats, err := c.Run(context.Background(), []Task{{URL: "https://example.test/page"}})
	results := store.Results()
	if err != nil || stats.Fetched != 0 || stats.Failed != 1 || len(results) != 1 || results[0].Error == "" || len(results[0].Links) != 0 {
		t.Fatalf("stats=%+v results=%+v err=%v", stats, results, err)
	}
}

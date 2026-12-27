package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

type redirectTransportFunc func(*http.Request) (*http.Response, error)

func (f redirectTransportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestHTTPFetcherRedirectRelativeLinks(t *testing.T) {
	const seed = "https://example.test/old/index"
	const body = `<title>Docs</title><a href="intro.html">Intro</a><a href="../api">API</a><a href="/home">Home</a><a href="https://example.test/fixed">fixed</a>`
	cases := []struct {
		name, location, final string
		wants                 []string
	}{
		{"no-redirect", "", seed, []string{"https://example.test/old/intro.html", "https://example.test/api", "https://example.test/home", "https://example.test/fixed"}},
		{"different-directory", "/new/docs/", "https://example.test/new/docs/", []string{"https://example.test/new/docs/intro.html", "https://example.test/new/api", "https://example.test/home", "https://example.test/fixed"}},
		{"different-host", "https://docs.example.test/new/docs/", "https://docs.example.test/new/docs/", []string{"https://docs.example.test/new/docs/intro.html", "https://docs.example.test/new/api", "https://docs.example.test/home", "https://example.test/fixed"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			f := NewHTTPFetcher(time.Second, 4096)
			f.client.Transport = redirectTransportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				h := make(http.Header)
				if r.URL.String() == seed && tc.location != "" {
					h.Set("Location", tc.location)
					return &http.Response{StatusCode: http.StatusFound, Header: h, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
				}
				if r.URL.String() != tc.final {
					return nil, fmt.Errorf("unexpected fixture URL %s", r.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})
			page, err := f.Fetch(context.Background(), Task{URL: seed})
			if err != nil {
				t.Fatal(err)
			}
			if page.URL != seed || page.EffectiveURL != tc.final || page.StatusCode != http.StatusOK {
				t.Fatalf("page URL=%q effective=%q status=%d", page.URL, page.EffectiveURL, page.StatusCode)
			}
			parsed, err := (LinkParser{}).Parse(page)
			if err != nil {
				t.Fatal(err)
			}
			if parsed.Title != "Docs" || !reflect.DeepEqual(parsed.Links, tc.wants) {
				t.Fatalf("parsed=%+v want links=%v", parsed, tc.wants)
			}
			wantCalls := 1
			if tc.location != "" {
				wantCalls = 2
			}
			if calls != wantCalls {
				t.Fatalf("calls=%d want=%d", calls, wantCalls)
			}
		})
	}
}

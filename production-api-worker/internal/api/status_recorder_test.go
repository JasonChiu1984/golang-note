package api

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStatusRecorderMatchesWire(t *testing.T) {
	for _, tc := range []struct {
		name    string
		want    int
		handler func(http.ResponseWriter)
	}{
		{"implicit", 200, func(w http.ResponseWriter) { _, _ = w.Write([]byte("body")) }},
		{"explicit", 202, func(w http.ResponseWriter) { w.WriteHeader(202) }},
		{"implicit then late status", 200, func(w http.ResponseWriter) { _, _ = w.Write([]byte("body")); w.WriteHeader(500) }},
		{"explicit then late status", 202, func(w http.ResponseWriter) { w.WriteHeader(202); w.WriteHeader(500) }},
		{"informational then implicit", 200, func(w http.ResponseWriter) { w.WriteHeader(103); _, _ = w.Write([]byte("body")) }},
		{"informational then explicit", 201, func(w http.ResponseWriter) { w.WriteHeader(103); w.WriteHeader(201) }},
		{"informational then empty", 200, func(w http.ResponseWriter) { w.WriteHeader(103) }},
		{"empty", 200, func(w http.ResponseWriter) {}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorded := make(chan int, 1)
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
				tc.handler(recorder)
				recorded <- recorder.status
			}))
			server.Config.ErrorLog = log.New(io.Discard, "", 0)
			server.Start()
			defer server.Close()
			resp, err := server.Client().Get(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			_, err = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			got := <-recorded
			if resp.StatusCode != tc.want || got != resp.StatusCode {
				t.Fatalf("wire=%d recorded=%d want=%d", resp.StatusCode, got, tc.want)
			}
		})
	}
}

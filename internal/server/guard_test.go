package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGuard(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	h := guard(4242, ok)

	tests := []struct {
		name, method, host, origin, ctype, body string
		want                                    int
	}{
		{"get loopback", "GET", "127.0.0.1:4242", "", "", "", 200},
		{"get localhost", "GET", "localhost:4242", "", "", "", 200},
		{"rebinding host", "GET", "evil.example:4242", "", "", "", 403},
		{"wrong port", "GET", "127.0.0.1:9999", "", "", "", 403},
		{"post same origin", "POST", "127.0.0.1:4242", "http://127.0.0.1:4242", "application/json", "{}", 200},
		{"post no origin", "POST", "127.0.0.1:4242", "", "application/json", "{}", 403},
		{"post cross origin", "POST", "127.0.0.1:4242", "http://evil.example", "application/json", "{}", 403},
		{"post form body", "POST", "127.0.0.1:4242", "http://127.0.0.1:4242", "text/plain", "{}", 403},
		{"bodyless delete", "DELETE", "127.0.0.1:4242", "http://localhost:4242", "", "", 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/api/tasks", strings.NewReader(tt.body))
			r.Host = tt.host
			if tt.origin != "" {
				r.Header.Set("Origin", tt.origin)
			}
			if tt.ctype != "" {
				r.Header.Set("Content-Type", tt.ctype)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Errorf("got %d, want %d", w.Code, tt.want)
			}
		})
	}
}

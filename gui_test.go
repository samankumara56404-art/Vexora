package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerSecurity(t *testing.T) {
	h := handler(t.TempDir(), "127.0.0.1:1", "secret")
	call := func(method, path, host, key, body string) int {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = host
		r.Header.Set("X-Vexora-Key", key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, c := range []struct {
		got, want int
		name      string
	}{
		{call("GET", "/", "127.0.0.1:1", "", ""), http.StatusOK, "page"},
		{call("GET", "/api/state", "127.0.0.1:1", "secret", ""), http.StatusOK, "state"},
		{call("GET", "/api/state", "127.0.0.1:1", "wrong", ""), http.StatusForbidden, "bad key"},
		{call("GET", "/api/state", "evil.example", "secret", ""), http.StatusForbidden, "bad host"},
		{call("POST", "/api/action", "127.0.0.1:1", "", `{"action":"signout"}`), http.StatusForbidden, "no key"},
		{call("POST", "/api/action", "127.0.0.1:1", "secret", `{"action":"install","version":"1.16.0.2"}`), http.StatusBadRequest, "removed install action"},
	} {
		if c.got != c.want {
			t.Error(c.name, c.got, c.want)
		}
	}
}

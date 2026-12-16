// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newBackChannelTestServer(t *testing.T) *IDPServer {
	t.Helper()

	srv := New(nil, t.TempDir(), false, false, false)
	srv.SetServerURL("idp.example.ts.net", 443)

	return srv
}

func TestBackChannelHandler(t *testing.T) {
	t.Parallel()

	handler := newBackChannelTestServer(t).BackChannelHandler()

	tests := []struct {
		name    string
		method  string
		path    string
		blocked bool
	}{
		{"discovery", http.MethodGet, "/.well-known/openid-configuration", false},
		{"oauth metadata", http.MethodGet, "/.well-known/oauth-authorization-server", false},
		{"jwks", http.MethodGet, "/.well-known/jwks.json", false},
		{"token", http.MethodPost, "/token", false},
		{"introspect", http.MethodPost, "/introspect", false},
		{"userinfo", http.MethodGet, "/userinfo", false},
		{"authorize", http.MethodGet, "/authorize", true},
		{"admin ui", http.MethodGet, "/", true},
		{"new client ui", http.MethodGet, "/new", true},
		{"clients api", http.MethodGet, "/clients/", true},
		{"dynamic registration", http.MethodPost, "/register", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(test.method, test.path, nil)
			req.RemoteAddr = "192.0.2.7:51234"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if got := rec.Code == http.StatusNotFound; got != test.blocked {
				t.Fatalf("%s %s: status %d, blocked=%v, want blocked=%v",
					test.method, test.path, rec.Code, got, test.blocked)
			}
		})
	}
}

func TestServeBackChannel(t *testing.T) {
	t.Parallel()

	srv := newBackChannelTestServer(t)

	addr, err := srv.ServeBackChannel(t.Context(), "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	for path, want := range map[string]int{
		"/.well-known/openid-configuration": http.StatusOK,
		"/authorize":                        http.StatusNotFound,
	} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr.String()+path, nil)
		if err != nil {
			t.Fatal(err)
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}

		if err := resp.Body.Close(); err != nil {
			t.Fatal(err)
		}

		if resp.StatusCode != want {
			t.Errorf("GET %s: status %d, want %d", path, resp.StatusCode, want)
		}
	}
}

func TestServeBackChannelAddressInUse(t *testing.T) {
	t.Parallel()

	srv := newBackChannelTestServer(t)

	addr, err := srv.ServeBackChannel(t.Context(), "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := srv.ServeBackChannel(t.Context(), addr.String()); err == nil {
		t.Fatalf("listening twice on %s succeeded, want an error", addr)
	}
}

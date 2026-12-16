// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// backChannelHeaderTimeout bounds how long a back-channel caller may take to
// send its request headers.
const backChannelHeaderTimeout = 10 * time.Second

// BackChannelHandler serves only the endpoints a relying party calls server to
// server: discovery, the signing keys, token, introspect and userinfo. Each of
// them authenticates its caller itself or serves public data. The endpoints
// that decide who a caller is from where it connects (/authorize, the admin UI,
// /clients/ and /register) answer 404.
func (s *IDPServer) BackChannelHandler() http.Handler {
	full := s.lazyMux.Get(s.newMux)
	mux := http.NewServeMux()

	for _, path := range []string{
		"/.well-known/openid-configuration",
		"/.well-known/oauth-authorization-server",
		"/.well-known/jwks.json",
		"/token",
		"/introspect",
		"/userinfo",
	} {
		mux.Handle(path, full)
	}

	return mux
}

// ServeBackChannel starts serving BackChannelHandler on addr, outside the
// tailnet, and returns the address it listens on.
func (s *IDPServer) ServeBackChannel(ctx context.Context, addr string) (net.Addr, error) {
	var config net.ListenConfig

	listener, err := config.Listen(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listening for the back channel: %w", err)
	}

	httpServer := &http.Server{
		Handler:           s.BackChannelHandler(),
		ReadHeaderTimeout: backChannelHeaderTimeout,
	}

	go func() {
		slog.ErrorContext(ctx, "back channel stopped", slog.Any("error", httpServer.Serve(listener)))
	}()

	return listener.Addr(), nil
}

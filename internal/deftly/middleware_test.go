// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSecurityHeadersMiddleware(t *testing.T) {
	h := SecurityHeadersMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/campaigns", nil)
	req.Header.Set("X-Request-ID", "bad\nid")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !strings.HasPrefix(rec.Header().Get("X-Request-ID"), "req_") {
		t.Fatal("invalid request ID was not replaced")
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing security headers")
	}
}

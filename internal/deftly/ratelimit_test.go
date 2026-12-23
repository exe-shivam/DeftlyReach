// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	l := NewRateLimiter(2, time.Minute)
	now := time.Now()
	if !l.Allow("k", now) || !l.Allow("k", now.Add(time.Second)) {
		t.Fatal("first two calls should be allowed")
	}
	if l.Allow("k", now.Add(2*time.Second)) {
		t.Fatal("third call should be rate limited")
	}
	if !l.Allow("k", now.Add(2*time.Minute)) {
		t.Fatal("call after window should succeed")
	}
}

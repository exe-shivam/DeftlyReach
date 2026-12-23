// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestUnsubscribeToken(t *testing.T) {
	secret := "unsub_secret_key"
	tok := SignUnsubscribeToken(secret, "sub-1", "cmp-1", 2000)
	if !VerifyUnsubscribeToken(secret, "sub-1", "cmp-1", tok, 2000, 1500) {
		t.Fatal("expected valid unsubscribe token")
	}
	if VerifyUnsubscribeToken(secret, "sub-2", "cmp-1", tok, 2000, 1500) {
		t.Fatal("token must be bound to subscriber id")
	}
	if VerifyUnsubscribeToken(secret, "sub-1", "cmp-1", tok, 2000, 2001) {
		t.Fatal("expired token must be rejected")
	}
}

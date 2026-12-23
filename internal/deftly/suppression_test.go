// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestSuppressionListBlocksSending(t *testing.T) {
	list := NewSuppressionList()
	if !list.CanSendTo("ok@example.com") {
		t.Fatal("unsuppressed email should be sendable")
	}
	list.Add("  Blocked@Example.com ", "unsubscribe")
	if list.CanSendTo("blocked@example.com") {
		t.Fatal("suppressed email must be blocked")
	}
	ok, reason := list.IsSuppressed("blocked@example.com")
	if !ok || reason != "unsubscribe" {
		t.Fatalf("unexpected suppression result: %v/%q", ok, reason)
	}
}

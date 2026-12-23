// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestAutomationGuard(t *testing.T) {
	g := NewAutomationGuard(2)
	if err := g.AllowTrigger("evt-1", "sub-1", "cmp-1", 0); err != nil {
		t.Fatalf("first trigger should pass: %v", err)
	}
	if err := g.AllowTrigger("evt-1", "sub-1", "cmp-1", 0); err == nil {
		t.Fatal("duplicate trigger must be rejected")
	}
	if err := g.AllowTrigger("evt-2", "sub-1", "cmp-1", 2); err == nil {
		t.Fatal("deep trigger must be blocked to prevent loops")
	}
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestClassifyBounce(t *testing.T) {
	if k, s := ClassifyBounce("5.1.1", "User unknown"); k != BounceHard || !s {
		t.Fatalf("expected hard/suppress, got %s/%v", k, s)
	}
	if k, s := ClassifyBounce("4.2.2", "Mailbox full"); k != BounceSoft || s {
		t.Fatalf("expected soft/no-suppress, got %s/%v", k, s)
	}
	if k, s := ClassifyBounce("", "Spam complaint from FBL"); k != BounceComplaint || !s {
		t.Fatalf("expected complaint/suppress, got %s/%v", k, s)
	}
}

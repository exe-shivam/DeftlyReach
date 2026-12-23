// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestClassifySMTPError(t *testing.T) {
	if d := ClassifySMTPError(250, "OK"); d.Category != "success" || d.Retryable {
		t.Fatalf("unexpected 250 diagnostic: %+v", d)
	}
	if d := ClassifySMTPError(421, "Too many connections"); d.Category != "throttle" || !d.Retryable {
		t.Fatalf("unexpected 421 diagnostic: %+v", d)
	}
	if d := ClassifySMTPError(535, "Authentication failed"); d.Category != "auth_fail" || d.Retryable {
		t.Fatalf("unexpected 535 diagnostic: %+v", d)
	}
	if d := ClassifySMTPError(550, "5.1.1 User unknown"); d.Category != "recipient_reject" || d.Retryable {
		t.Fatalf("unexpected hard bounce diagnostic: %+v", d)
	}
}

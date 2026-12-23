// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestValidateConsentEvidence(t *testing.T) {
	now := time.Now()
	ok := ConsentEvidence{Email: "user@example.com", Source: "web_form", SubscribedAt: now, ConfirmedAt: now, DoubleOptIn: true}
	if err := ValidateConsentEvidence(ok); err != nil {
		t.Fatalf("expected valid consent: %v", err)
	}
	purchased := ok
	purchased.Source = "purchased_list"
	if err := ValidateConsentEvidence(purchased); err == nil {
		t.Fatal("purchased list must be rejected")
	}
	unconfirmed := ok
	unconfirmed.ConfirmedAt = time.Time{}
	if err := ValidateConsentEvidence(unconfirmed); err == nil {
		t.Fatal("unconfirmed double opt-in must be rejected")
	}
	if got := NeutralizeCSVCell("=HYPERLINK('http://evil')"); got != "'=HYPERLINK('http://evil')" {
		t.Fatalf("CSV formula not neutralized: %q", got)
	}
}

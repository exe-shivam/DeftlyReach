// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestSummarizeDeliverability(t *testing.T) {
	if s := SummarizeDeliverability(DeliverabilityMetrics{}); s.Health != "unknown" {
		t.Fatalf("expected unknown, got %s", s.Health)
	}
	ok := SummarizeDeliverability(DeliverabilityMetrics{Attempted: 1000, Accepted: 990, HardBounce: 5, SoftBounce: 5})
	if ok.Health != "healthy" || ok.BounceRatePct != 1.0 {
		t.Fatalf("unexpected healthy summary: %+v", ok)
	}
	crit := SummarizeDeliverability(DeliverabilityMetrics{Attempted: 1000, Accepted: 940, HardBounce: 60, Complaints: 4})
	if crit.Health != "critical" {
		t.Fatalf("expected critical, got %+v", crit)
	}
}

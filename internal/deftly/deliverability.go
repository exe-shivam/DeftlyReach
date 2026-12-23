// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

// DeliverabilityMetrics tracks honest sending outcomes without claiming inbox placement.
type DeliverabilityMetrics struct {
	Attempted  int
	Accepted   int // SMTP 250 acceptance (does NOT guarantee inbox placement)
	HardBounce int
	SoftBounce int
	Complaints int
}

// DeliverabilitySummary classifies sending health from observed rates.
type DeliverabilitySummary struct {
	BounceRatePct    float64
	ComplaintRatePct float64
	AcceptancePct    float64
	Health           string // healthy, warning, critical, unknown
	Notes            []string
}

// SummarizeDeliverability evaluates bounce, complaint, and acceptance rates honestly.
func SummarizeDeliverability(m DeliverabilityMetrics) DeliverabilitySummary {
	if m.Attempted <= 0 {
		return DeliverabilitySummary{Health: "unknown", Notes: []string{"no sending attempts recorded"}}
	}
	totalBounces := m.HardBounce + m.SoftBounce
	bouncePct := float64(totalBounces) * 100 / float64(m.Attempted)
	complaintPct := float64(m.Complaints) * 100 / float64(m.Attempted)
	acceptPct := float64(m.Accepted) * 100 / float64(m.Attempted)

	health := "healthy"
	notes := []string{"SMTP acceptance indicates relay acceptance only, not inbox placement."}
	if bouncePct >= 5.0 || complaintPct >= 0.3 {
		health = "critical"
		notes = append(notes, "bounce or complaint rate exceeds critical deliverability threshold")
	} else if bouncePct >= 2.0 || complaintPct >= 0.1 {
		health = "warning"
		notes = append(notes, "bounce or complaint rate is elevated; review list hygiene")
	}
	return DeliverabilitySummary{
		BounceRatePct:    bouncePct,
		ComplaintRatePct: complaintPct,
		AcceptancePct:    acceptPct,
		Health:           health,
		Notes:            notes,
	}
}

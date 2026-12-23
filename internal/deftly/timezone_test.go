// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestNormalizeCampaignSchedule(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	utc, tz, err := NormalizeCampaignSchedule("2026-06-15T10:30", "Asia/Kolkata", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tz != "Asia/Kolkata" {
		t.Fatalf("expected Asia/Kolkata, got %s", tz)
	}
	// 10:30 IST (+05:30) == 05:00 UTC
	if utc.Hour() != 5 || utc.Minute() != 0 {
		t.Fatalf("expected 05:00 UTC, got %s", utc.Format(time.RFC3339))
	}

	if _, _, err := NormalizeCampaignSchedule("2025-01-01T00:00", "UTC", now); err == nil {
		t.Fatal("expected error for past schedule")
	}
	if _, _, err := NormalizeCampaignSchedule("2026-06-15T10:30", "Invalid/Zone", now); err == nil {
		t.Fatal("expected error for invalid timezone")
	}
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"fmt"
	"time"
)

// NormalizeCampaignSchedule parses a local timestamp in the specified IANA timezone
// and returns the canonical UTC instant along with the resolved timezone name.
func NormalizeCampaignSchedule(localTimeStr, ianaTZ string, now time.Time) (time.Time, string, error) {
	if ianaTZ == "" {
		ianaTZ = "UTC"
	}
	loc, err := time.LoadLocation(ianaTZ)
	if err != nil {
		return time.Time{}, "", fmt.Errorf("invalid timezone %q: %w", ianaTZ, err)
	}
	parsed, err := time.ParseInLocation("2006-01-02T15:04", localTimeStr, loc)
	if err != nil {
		return time.Time{}, "", fmt.Errorf("invalid schedule format %q (expected YYYY-MM-DDTHH:MM): %w", localTimeStr, err)
	}
	utc := parsed.UTC()
	if !utc.After(now.UTC()) {
		return time.Time{}, "", fmt.Errorf("scheduled time %s must be in the future", utc.Format(time.RFC3339))
	}
	return utc, loc.String(), nil
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestSubscriberPreferences(t *testing.T) {
	now := time.Now()
	p := SubscriberPreferences{
		Email:       "a@example.com",
		Topics:      map[string]bool{"newsletter": true, "promos": false},
		RetainUntil: now.Add(-time.Hour),
	}
	if !p.CanReceiveTopic("newsletter") || p.CanReceiveTopic("promos") || p.CanReceiveTopic("missing") {
		t.Fatal("unexpected topic preference evaluation")
	}
	if !p.IsRetentionExpired(now) {
		t.Fatal("expected retention expired")
	}
}

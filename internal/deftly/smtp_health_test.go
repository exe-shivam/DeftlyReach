// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestSMTPHealthTracker(t *testing.T) {
	tr := NewSMTPHealthTracker()
	if s := tr.Snapshot("primary"); s.State != ProviderHealthy {
		t.Fatalf("expected healthy initial state, got %s", s.State)
	}
	for i := 0; i < 8; i++ {
		tr.RecordSuccess("primary")
	}
	for i := 0; i < 2; i++ {
		tr.RecordFailure("primary")
	}
	if s := tr.Snapshot("primary"); s.State != ProviderDegraded {
		t.Fatalf("expected degraded at 20%% failure rate, got %s", s.State)
	}
	for i := 0; i < 10; i++ {
		tr.RecordFailure("primary")
	}
	if s := tr.Snapshot("primary"); s.State != ProviderDown {
		t.Fatalf("expected down at >=50%% failure rate, got %s", s.State)
	}
}

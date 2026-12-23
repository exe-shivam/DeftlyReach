// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestBounceStore(t *testing.T) {
	bs := NewBounceStore()
	now := time.Now().UTC()
	bs.Record("a@example.com", "5.1.1", "user unknown", now)
	bs.Record("b@example.com", "4.2.2", "mailbox full", now)
	bs.Record("c@other.org", "", "abuse complaint feedback loop", now)

	summary := bs.SummarizeByDomain()
	ex := summary["example.com"]
	if ex.Total != 2 || ex.Hard != 1 || ex.Soft != 1 {
		t.Fatalf("unexpected example.com summary: %+v", ex)
	}
	oth := summary["other.org"]
	if oth.Total != 1 || oth.Complaint != 1 {
		t.Fatalf("unexpected other.org summary: %+v", oth)
	}
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestAgencyCrossOrgIsolation(t *testing.T) {
	mgr := NewAgencyManager()
	orgA := mgr.CreateOrg("Client A", "u-a")
	orgB := mgr.CreateOrg("Client B", "u-b")
	mgr.BindSubscriber("sub-a1", orgA.ID)
	mgr.AddMember(orgA.ID, "u-rev", RoleReviewer)

	if err := mgr.CanAccessSubscriber("sub-a1", "u-a", PermSubscriberRead); err != nil {
		t.Fatalf("org A owner should access sub-a1: %v", err)
	}
	if err := mgr.CanAccessSubscriber("sub-a1", "u-b", PermSubscriberRead); err == nil {
		t.Fatal("org B owner must not access org A subscriber")
	}
	if err := mgr.CanAccessSubscriber("sub-a1", "u-rev", PermExportData); err == nil {
		t.Fatal("reviewer must not export org A subscriber PII")
	}
	_ = orgB
}

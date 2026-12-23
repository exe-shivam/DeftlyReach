// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestRBACRoles(t *testing.T) {
	if err := RequirePermission(RoleViewer, PermCampaignRead); err != nil {
		t.Fatalf("viewer should read campaigns: %v", err)
	}
	if err := RequirePermission(RoleEditor, PermCampaignApprove); err == nil {
		t.Fatal("editor must not approve campaigns")
	}
	if err := RequirePermission(RoleReviewer, PermCampaignApprove); err != nil {
		t.Fatalf("reviewer should approve campaigns: %v", err)
	}
	if err := RequirePermission(RoleReviewer, PermExportData); err == nil {
		t.Fatal("reviewer must not export subscriber PII")
	}
	if err := RequirePermission(RoleAdmin, PermSMTPManage); err != nil {
		t.Fatalf("admin should manage SMTP: %v", err)
	}
}

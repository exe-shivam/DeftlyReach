// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "fmt"

// WorkspaceRole defines role hierarchy inside a DeftlyReach agency organization.
type WorkspaceRole string

const (
	RoleOwner    WorkspaceRole = "owner"
	RoleAdmin    WorkspaceRole = "admin"
	RoleReviewer WorkspaceRole = "reviewer"
	RoleEditor   WorkspaceRole = "editor"
	RoleViewer   WorkspaceRole = "viewer"
)

// Permission identifies an action gated by organization RBAC.
type Permission string

const (
	PermCampaignRead    Permission = "campaign:read"
	PermCampaignWrite   Permission = "campaign:write"
	PermCampaignApprove Permission = "campaign:approve"
	PermSubscriberRead  Permission = "subscriber:read"
	PermSubscriberWrite Permission = "subscriber:write"
	PermExportData      Permission = "data:export"
	PermSMTPManage      Permission = "smtp:manage"
	PermAuditRead       Permission = "audit:read"
)

var roleRank = map[WorkspaceRole]int{
	RoleViewer:   1,
	RoleEditor:   2,
	RoleReviewer: 3,
	RoleAdmin:    4,
	RoleOwner:    5,
}

var permMinRole = map[Permission]WorkspaceRole{
	PermCampaignRead:    RoleViewer,
	PermSubscriberRead:  RoleViewer,
	PermCampaignWrite:   RoleEditor,
	PermSubscriberWrite: RoleEditor,
	PermCampaignApprove: RoleReviewer,
	PermExportData:      RoleAdmin,
	PermSMTPManage:      RoleAdmin,
	PermAuditRead:       RoleAdmin,
}

// RequirePermission enforces role-based access server-side.
func RequirePermission(role WorkspaceRole, perm Permission) error {
	minRole, ok := permMinRole[perm]
	if !ok || roleRank[role] < roleRank[minRole] {
		return fmt.Errorf("role %q lacks permission %q", role, perm)
	}
	return nil
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestCampaignApprovalWorkflow(t *testing.T) {
	if err := CanQueueCampaign(StateDraft); err == nil {
		t.Fatal("draft campaign must not enter sending queue")
	}
	if err := CanQueueCampaign(StateApproved); err != nil {
		t.Fatalf("approved campaign should queue: %v", err)
	}
	if err := TransitionCampaign(StateDraft, StateInReview, RoleEditor); err != nil {
		t.Fatalf("editor should submit draft for review: %v", err)
	}
	if err := TransitionCampaign(StateInReview, StateApproved, RoleEditor); err == nil {
		t.Fatal("editor must not approve campaign")
	}
	if err := TransitionCampaign(StateInReview, StateApproved, RoleReviewer); err != nil {
		t.Fatalf("reviewer should approve campaign: %v", err)
	}
	if err := TransitionCampaign(StateApproved, StateCancelled, RoleAdmin); err != nil {
		t.Fatalf("admin should emergency-cancel campaign: %v", err)
	}
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestDeftlyReachEndToEndLifecycle(t *testing.T) {
	now := time.Now()
	// 1. Agency & RBAC
	agency := NewAgencyManager()
	org := agency.CreateOrg("Deftly Newsletter", "u-owner")
	agency.AddMember(org.ID, "u-rev", RoleReviewer)
	agency.BindSubscriber("sub-1", org.ID)

	// 2. Consent & Suppression
	if err := ValidateConsentEvidence(ConsentEvidence{Email: "reader@example.com", Source: "double_opt_in", SubscribedAt: now, ConfirmedAt: now, DoubleOptIn: true}); err != nil {
		t.Fatalf("consent failed: %v", err)
	}
	supp := NewSuppressionList()
	if !supp.CanSendTo("reader@example.com") {
		t.Fatal("reader should be sendable")
	}

	// 3. Template safety & Campaign approval
	if !ValidateEmailTemplate(`<html lang="en"><body><img src="https://cdn.example.com/a.png" alt="Hero"></body></html>`).Safe {
		t.Fatal("clean template should pass")
	}
	if err := CanQueueCampaign(StateDraft); err == nil {
		t.Fatal("draft must not queue")
	}
	if err := TransitionCampaign(StateInReview, StateApproved, RoleReviewer); err != nil {
		t.Fatalf("reviewer approval failed: %v", err)
	}

	// 4. Automation duplicate guard & bounce handling
	guard := NewAutomationGuard(3)
	if err := guard.AllowTrigger("evt-1", "sub-1", "cmp-1", 0); err != nil {
		t.Fatalf("first trigger failed: %v", err)
	}
	if err := guard.AllowTrigger("evt-1", "sub-1", "cmp-1", 0); err == nil {
		t.Fatal("duplicate send must be prevented")
	}
	if k, shouldSuppress := ClassifyBounce("5.1.1", "User unknown"); k != BounceHard || !shouldSuppress {
		t.Fatal("hard bounce must suppress")
	}
	supp.Add("reader@example.com", "hard_bounce")
	if supp.CanSendTo("reader@example.com") {
		t.Fatal("bounced recipient must be blocked")
	}
}

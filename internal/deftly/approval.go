// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"time"
)

// CampaignState represents the approval lifecycle of a campaign.
type CampaignState string

const (
	StateDraft     CampaignState = "draft"
	StateInReview  CampaignState = "in_review"
	StateApproved  CampaignState = "approved"
	StateRejected  CampaignState = "rejected"
	StateCancelled CampaignState = "cancelled"
)

// ApprovalRecord captures a campaign review transition.
type ApprovalRecord struct {
	CampaignID string
	From       CampaignState
	To         CampaignState
	ActorID    string
	Role       WorkspaceRole
	Comment    string
	At         time.Time
}

// CanQueueCampaign enforces that only approved campaigns may enter the sending queue.
func CanQueueCampaign(state CampaignState) error {
	if state != StateApproved {
		return errors.New("campaign cannot be queued: status must be approved")
	}
	return nil
}

// TransitionCampaign validates state transitions and reviewer permissions.
func TransitionCampaign(current, next CampaignState, actorRole WorkspaceRole) error {
	switch {
	case current == StateDraft && next == StateInReview:
		return RequirePermission(actorRole, PermCampaignWrite)
	case current == StateInReview && (next == StateApproved || next == StateRejected):
		return RequirePermission(actorRole, PermCampaignApprove)
	case current == StateRejected && next == StateDraft:
		return RequirePermission(actorRole, PermCampaignWrite)
	case next == StateCancelled && current != StateCancelled:
		return RequirePermission(actorRole, PermCampaignApprove)
	default:
		return errors.New("invalid campaign approval transition")
	}
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "time"

// SubscriberPreferences tracks explicit topic opt-ins and retention windows.
type SubscriberPreferences struct {
	Email        string
	Topics       map[string]bool
	UpdatedAt    time.Time
	RetainUntil  time.Time
}

// CanReceiveTopic returns true only if the subscriber explicitly opted into topic.
func (p SubscriberPreferences) CanReceiveTopic(topic string) bool {
	if p.Topics == nil {
		return false
	}
	return p.Topics[topic]
}

// IsRetentionExpired reports whether the record exceeded its configured retention window.
func (p SubscriberPreferences) IsRetentionExpired(now time.Time) bool {
	if p.RetainUntil.IsZero() {
		return false
	}
	return now.After(p.RetainUntil)
}

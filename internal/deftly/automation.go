// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
)

// AutomationGuard prevents duplicate sends, event replays, and infinite trigger loops.
type AutomationGuard struct {
	mu       sync.Mutex
	seen     map[string]bool
	maxDepth int
}

// NewAutomationGuard constructs a guard with maxDepth trigger recursion cap.
func NewAutomationGuard(maxDepth int) *AutomationGuard {
	if maxDepth <= 0 {
		maxDepth = 3
	}
	return &AutomationGuard{seen: make(map[string]bool), maxDepth: maxDepth}
}

// IdempotencyKey builds a deterministic key preventing duplicate sends for an event+subscriber+campaign.
func IdempotencyKey(eventID, subscriberID, campaignID string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s", eventID, subscriberID, campaignID)))
	return hex.EncodeToString(sum[:])
}

// AllowTrigger returns nil only if the trigger is within depth bounds and has not already fired.
func (g *AutomationGuard) AllowTrigger(eventID, subscriberID, campaignID string, depth int) error {
	if depth >= g.maxDepth {
		return fmt.Errorf("automation loop prevented: depth %d >= max %d", depth, g.maxDepth)
	}
	key := IdempotencyKey(eventID, subscriberID, campaignID)
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.seen[key] {
		return fmt.Errorf("duplicate send prevented for event %q", eventID)
	}
	g.seen[key] = true
	return nil
}

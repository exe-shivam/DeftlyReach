// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"sync"
	"time"
)

// SuppressionEntry records why an email address is blocked from sending.
type SuppressionEntry struct {
	Email     string
	Reason    string // unsubscribe, hard_bounce, complaint, manual
	CreatedAt time.Time
}

// SuppressionList provides server-side pre-send suppression checks.
type SuppressionList struct {
	mu      sync.RWMutex
	entries map[string]SuppressionEntry
}

// NewSuppressionList creates an empty SuppressionList.
func NewSuppressionList() *SuppressionList {
	return &SuppressionList{entries: make(map[string]SuppressionEntry)}
}

// Add suppresses an email address immediately (lowercased & trimmed).
func (s *SuppressionList) Add(email, reason string) {
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" {
		return
	}
	s.mu.Lock()
	s.entries[norm] = SuppressionEntry{Email: norm, Reason: reason, CreatedAt: time.Now().UTC()}
	s.mu.Unlock()
}

// IsSuppressed reports whether email must be blocked from sending.
func (s *SuppressionList) IsSuppressed(email string) (bool, string) {
	norm := strings.ToLower(strings.TrimSpace(email))
	s.mu.RLock()
	e, ok := s.entries[norm]
	s.mu.RUnlock()
	if !ok {
		return false, ""
	}
	return true, e.Reason
}

// CanSendTo returns false when an email is suppressed server-side.
func (s *SuppressionList) CanSendTo(email string) bool {
	suppressed, _ := s.IsSuppressed(email)
	return !suppressed
}

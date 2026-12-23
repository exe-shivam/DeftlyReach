// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"sync"
	"time"
)

// BounceRecord stores a classified bounce event with domain metadata.
type BounceRecord struct {
	Email    string
	Domain   string
	Kind     BounceKind
	Suppress bool
	Code     string
	Recorded time.Time
}

// DomainBounceSummary aggregates hard, soft, and complaint bounces for a recipient domain.
type DomainBounceSummary struct {
	Domain    string
	Hard      int
	Soft      int
	Complaint int
	Total     int
}

// BounceStore keeps bounce records in memory for operational diagnostics and aggregation.
type BounceStore struct {
	mu      sync.RWMutex
	records []BounceRecord
}

// NewBounceStore creates an empty BounceStore.
func NewBounceStore() *BounceStore {
	return &BounceStore{}
}

// Record classifies and stores a bounce event.
func (bs *BounceStore) Record(email, enhancedCode, reason string, at time.Time) BounceRecord {
	domain := ""
	if idx := strings.LastIndex(email, "@"); idx >= 0 && idx+1 < len(email) {
		domain = strings.ToLower(strings.TrimSpace(email[idx+1:]))
	}
	kind, suppress := ClassifyBounce(enhancedCode, reason)
	rec := BounceRecord{
		Email:    strings.ToLower(strings.TrimSpace(email)),
		Domain:   domain,
		Kind:     kind,
		Suppress: suppress,
		Code:     enhancedCode,
		Recorded: at.UTC(),
	}
	bs.mu.Lock()
	bs.records = append(bs.records, rec)
	bs.mu.Unlock()
	return rec
}

// SummarizeByDomain returns per-domain bounce counts across all recorded events.
func (bs *BounceStore) SummarizeByDomain() map[string]DomainBounceSummary {
	bs.mu.RLock()
	defer bs.mu.RUnlock()
	out := make(map[string]DomainBounceSummary)
	for _, r := range bs.records {
		s := out[r.Domain]
		s.Domain = r.Domain
		s.Total++
		switch r.Kind {
		case BounceHard:
			s.Hard++
		case BounceSoft:
			s.Soft++
		case BounceComplaint:
			s.Complaint++
		}
		out[r.Domain] = s
	}
	return out
}

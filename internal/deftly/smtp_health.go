// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "sync"

// ProviderHealthState summarizes the operational status of an SMTP provider.
type ProviderHealthState string

const (
	ProviderHealthy  ProviderHealthState = "healthy"
	ProviderDegraded ProviderHealthState = "degraded"
	ProviderDown     ProviderHealthState = "down"
)

// ProviderHealthSnapshot captures delivery counters and computed health for one SMTP provider.
type ProviderHealthSnapshot struct {
	Provider    string
	Sent        int64
	Failed      int64
	FailureRate float64
	State       ProviderHealthState
}

// SMTPHealthTracker maintains thread-safe per-provider delivery success/failure metrics.
type SMTPHealthTracker struct {
	mu      sync.RWMutex
	records map[string]*providerCounters
}

type providerCounters struct {
	sent   int64
	failed int64
}

// NewSMTPHealthTracker initializes a new provider health tracker.
func NewSMTPHealthTracker() *SMTPHealthTracker {
	return &SMTPHealthTracker{records: make(map[string]*providerCounters)}
}

// RecordSuccess increments the accepted-send counter for the named SMTP provider.
func (h *SMTPHealthTracker) RecordSuccess(provider string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.ensure(provider)
	c.sent++
}

// RecordFailure increments the failed-send counter for the named SMTP provider.
func (h *SMTPHealthTracker) RecordFailure(provider string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.ensure(provider)
	c.failed++
}

func (h *SMTPHealthTracker) ensure(provider string) *providerCounters {
	c, ok := h.records[provider]
	if !ok {
		c = &providerCounters{}
		h.records[provider] = c
	}
	return c
}

// Snapshot returns the current health classification for a provider.
// Note: SMTP acceptance does not imply inbox placement.
func (h *SMTPHealthTracker) Snapshot(provider string) ProviderHealthSnapshot {
	h.mu.RLock()
	defer h.mu.RUnlock()
	c, ok := h.records[provider]
	if !ok || (c.sent+c.failed) == 0 {
		return ProviderHealthSnapshot{Provider: provider, State: ProviderHealthy}
	}
	total := float64(c.sent + c.failed)
	rate := float64(c.failed) / total
	state := ProviderHealthy
	switch {
	case rate >= 0.5:
		state = ProviderDown
	case rate >= 0.1:
		state = ProviderDegraded
	}
	return ProviderHealthSnapshot{
		Provider:    provider,
		Sent:        c.sent,
		Failed:      c.failed,
		FailureRate: rate,
		State:       state,
	}
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"strings"
	"time"
)

// ConsentEvidence records auditable permission-based subscription proof.
type ConsentEvidence struct {
	Email        string
	Source       string // web_form, double_opt_in, api_verified
	IPAddress    string
	SubscribedAt time.Time
	ConfirmedAt  time.Time
	DoubleOptIn  bool
}

// ValidateConsentEvidence rejects purchased/empty sources and unconfirmed double opt-ins.
func ValidateConsentEvidence(c ConsentEvidence) error {
	if !strings.Contains(strings.TrimSpace(c.Email), "@") {
		return errors.New("valid subscriber email is required")
	}
	src := strings.ToLower(strings.TrimSpace(c.Source))
	if src == "" || strings.Contains(src, "purchased") || strings.Contains(src, "scraped") {
		return errors.New("consent source must be permission-based (purchased/scraped lists are rejected)")
	}
	if c.SubscribedAt.IsZero() {
		return errors.New("subscription timestamp is required")
	}
	if c.DoubleOptIn && c.ConfirmedAt.IsZero() {
		return errors.New("double opt-in consent requires confirmation timestamp")
	}
	return nil
}

// NeutralizeCSVCell prefixes spreadsheet formula triggers in consent exports.
func NeutralizeCSVCell(value string) string {
	if value == "" {
		return ""
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}

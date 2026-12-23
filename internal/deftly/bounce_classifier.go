// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "strings"

// BounceKind categorizes delivery failures into actionable bounce types.
type BounceKind string

const (
	BounceHard      BounceKind = "hard"
	BounceSoft      BounceKind = "soft"
	BounceComplaint BounceKind = "complaint"
)

// ClassifyBounce determines whether an SMTP/webhook bounce should suppress immediately.
func ClassifyBounce(enhancedCode, reason string) (kind BounceKind, suppress bool) {
	lower := strings.ToLower(reason)
	if strings.Contains(lower, "complaint") || strings.Contains(lower, "abuse") || strings.Contains(lower, "feedback loop") {
		return BounceComplaint, true
	}
	if strings.HasPrefix(enhancedCode, "5.1.") || strings.Contains(lower, "user unknown") || strings.Contains(lower, "mailbox unavailable") {
		return BounceHard, true
	}
	if strings.HasPrefix(enhancedCode, "4.") || strings.Contains(lower, "mailbox full") || strings.Contains(lower, "temporarily") {
		return BounceSoft, false
	}
	if strings.HasPrefix(enhancedCode, "5.") {
		return BounceHard, true
	}
	return BounceSoft, false
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"regexp"
	"strings"
)

var (
	viewportMetaRE = regexp.MustCompile(`(?i)<meta\b[^>]*name\s*=\s*["']?viewport["']?`)
	mediaQueryRE   = regexp.MustCompile(`(?i)@media\s*\(`)
	styleTagRE     = regexp.MustCompile(`(?is)<\s*style\b`)
	fixedWidthRE   = regexp.MustCompile(`(?i)\bwidth\s*=\s*["']?(\d{4,})["']?`)
)

// ResponsiveReport summarizes mobile/email-client responsiveness diagnostics.
type ResponsiveReport struct {
	Score    int
	Warnings []string
	Passed   []string
}

// CheckResponsiveLayout evaluates an email HTML document for common mobile rendering issues.
// Note: Static HTML checks do not guarantee rendering parity across email clients.
func CheckResponsiveLayout(html string) ResponsiveReport {
	var r ResponsiveReport
	score := 100
	lower := strings.ToLower(html)

	if strings.Contains(lower, "<head") {
		if viewportMetaRE.MatchString(html) {
			r.Passed = append(r.Passed, "viewport meta tag present")
		} else {
			score -= 20
			r.Warnings = append(r.Warnings, "missing <meta name=\"viewport\"> for mobile scaling")
		}
	}
	if styleTagRE.MatchString(html) && mediaQueryRE.MatchString(html) {
		r.Passed = append(r.Passed, "responsive @media query detected")
	} else {
		score -= 15
		r.Warnings = append(r.Warnings, "no @media query found for narrow screens")
	}
	if fixedWidthRE.MatchString(html) {
		score -= 25
		r.Warnings = append(r.Warnings, "fixed table/element width >= 1000px may cause horizontal overflow")
	} else {
		r.Passed = append(r.Passed, "no overly wide fixed width attributes")
	}
	if strings.Contains(lower, "max-width") {
		r.Passed = append(r.Passed, "fluid max-width styling detected")
	} else {
		score -= 10
		r.Warnings = append(r.Warnings, "consider adding max-width rules for fluid container scaling")
	}
	if score < 0 {
		score = 0
	}
	r.Score = score
	return r
}

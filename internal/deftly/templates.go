// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"regexp"
	"strings"
)

var (
	scriptTagRE = regexp.MustCompile(`(?is)<\s*script\b`)
	eventAttrRE = regexp.MustCompile(`(?i)\bon[a-z]+\s*=`)
	jsURLRE     = regexp.MustCompile(`(?i)javascript\s*:`)
	imgTagRE    = regexp.MustCompile(`(?i)<img\b[^>]*>`)
	altAttrRE   = regexp.MustCompile(`(?i)\balt\s*=`)
	htmlLangRE  = regexp.MustCompile(`(?i)<html\b[^>]*\blang\s*=`)
)

// TemplateValidationReport captures HTML security and accessibility findings.
type TemplateValidationReport struct {
	Safe     bool
	Errors   []string
	Warnings []string
}

// ValidateEmailTemplate checks email HTML for XSS risks and basic accessibility gaps.
func ValidateEmailTemplate(html string) TemplateValidationReport {
	var r TemplateValidationReport
	if strings.TrimSpace(html) == "" {
		r.Errors = append(r.Errors, "template HTML cannot be empty")
		return r
	}
	if scriptTagRE.MatchString(html) {
		r.Errors = append(r.Errors, "template contains forbidden <script> tag")
	}
	if eventAttrRE.MatchString(html) {
		r.Errors = append(r.Errors, "template contains forbidden inline event handler")
	}
	if jsURLRE.MatchString(html) {
		r.Errors = append(r.Errors, "template contains forbidden javascript: URI")
	}
	for _, img := range imgTagRE.FindAllString(html, -1) {
		if !altAttrRE.MatchString(img) {
			r.Warnings = append(r.Warnings, "one or more <img> tags are missing alt text")
			break
		}
	}
	if strings.Contains(strings.ToLower(html), "<html") && !htmlLangRE.MatchString(html) {
		r.Warnings = append(r.Warnings, "<html> tag should include a lang attribute for accessibility")
	}
	r.Safe = len(r.Errors) == 0
	return r
}

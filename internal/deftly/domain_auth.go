// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "strings"

// DomainAuthReport summarizes SPF, DKIM, and DMARC TXT record readiness.
type DomainAuthReport struct {
	SPFValid   bool
	DKIMValid  bool
	DMARCValid bool
	Issues     []string
}

// ValidateDomainAuthRecords performs static syntax validation on SPF, DKIM, and DMARC TXT records.
func ValidateDomainAuthRecords(spf, dkim, dmarc string) DomainAuthReport {
	var r DomainAuthReport
	spfT := strings.TrimSpace(spf)
	if strings.HasPrefix(strings.ToLower(spfT), "v=spf1 ") {
		r.SPFValid = true
	} else {
		r.Issues = append(r.Issues, "SPF record must start with 'v=spf1 '")
	}

	dkimT := strings.TrimSpace(dkim)
	if strings.Contains(strings.ToLower(dkimT), "v=dkim1") && strings.Contains(strings.ToLower(dkimT), "p=") {
		r.DKIMValid = true
	} else {
		r.Issues = append(r.Issues, "DKIM record must include 'v=DKIM1' and 'p=' public key")
	}

	dmarcT := strings.TrimSpace(dmarc)
	if strings.HasPrefix(strings.ToLower(dmarcT), "v=dmarc1") && strings.Contains(strings.ToLower(dmarcT), "p=") {
		r.DMARCValid = true
	} else {
		r.Issues = append(r.Issues, "DMARC record must start with 'v=DMARC1' and define policy 'p='")
	}
	return r
}

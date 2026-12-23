// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestValidateDomainAuthRecords(t *testing.T) {
	ok := ValidateDomainAuthRecords(
		"v=spf1 include:_spf.example.com ~all",
		"v=DKIM1; k=rsa; p=MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8A",
		"v=DMARC1; p=quarantine; rua=mailto:dmarc@example.com",
	)
	if !ok.SPFValid || !ok.DKIMValid || !ok.DMARCValid || len(ok.Issues) != 0 {
		t.Fatalf("expected all valid: %+v", ok)
	}
	bad := ValidateDomainAuthRecords("bad", "bad", "bad")
	if len(bad.Issues) != 3 {
		t.Fatalf("expected 3 issues, got %+v", bad)
	}
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestValidateOutboundWebhookURL(t *testing.T) {
	if err := ValidateOutboundWebhookURL("https://hooks.deftly.dev/bounce"); err != nil {
		t.Fatalf("expected valid URL: %v", err)
	}
	for _, bad := range []string{
		"http://hooks.deftly.dev/bounce",
		"https://127.0.0.1/hook",
		"https://169.254.169.254/latest/meta-data",
		"https://10.0.0.5/hook",
		"https://localhost/hook",
		"https://user:pass@hooks.deftly.dev/hook",
	} {
		if err := ValidateOutboundWebhookURL(bad); err == nil {
			t.Fatalf("expected SSRF rejection for %q", bad)
		}
	}
}

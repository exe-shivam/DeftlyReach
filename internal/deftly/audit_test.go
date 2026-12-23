// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestAuditLogRedactsSMTPPassword(t *testing.T) {
	l := NewAuditLog()
	ev := l.Record("org_1", "u_1", "smtp.updated", map[string]any{
		"host":          "smtp.postmarkapp.com",
		"smtp_password": "hidden",
		"nested":        map[string]any{"api_key": "secret-val", "port": 587},
	})
	if ev.Details["smtp_password"] != "[REDACTED]" {
		t.Fatalf("smtp_password leaked: %v", ev.Details)
	}
	nested := ev.Details["nested"].(map[string]any)
	if nested["api_key"] != "[REDACTED]" || nested["port"] != 587 {
		t.Fatalf("nested redaction failed: %v", nested)
	}
}

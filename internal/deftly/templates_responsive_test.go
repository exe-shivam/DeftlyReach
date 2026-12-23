// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestCheckResponsiveLayout(t *testing.T) {
	good := `<!doctype html><html lang="en"><head><meta name="viewport" content="width=device-width,initial-scale=1"><style>@media (max-width:600px){.c{width:100%}}</style></head><body><table style="max-width:600px"><tr><td>Hi</td></tr></table></body></html>`
	r := CheckResponsiveLayout(good)
	if r.Score != 100 || len(r.Warnings) != 0 {
		t.Fatalf("expected score 100 with no warnings, got score=%d warnings=%v", r.Score, r.Warnings)
	}

	bad := `<html><head></head><body><table width="1200"><tr><td>Wide</td></tr></table></body></html>`
	r2 := CheckResponsiveLayout(bad)
	if r2.Score >= 50 || len(r2.Warnings) < 3 {
		t.Fatalf("expected low score with warnings, got score=%d warnings=%v", r2.Score, r2.Warnings)
	}
}

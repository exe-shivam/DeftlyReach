// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestValidateEmailTemplate(t *testing.T) {
	good := `<html lang="en"><body><img src="https://cdn.example.com/logo.png" alt="Logo"><p>Hello</p></body></html>`
	r := ValidateEmailTemplate(good)
	if !r.Safe || len(r.Warnings) != 0 {
		t.Fatalf("expected clean template: %+v", r)
	}
	xss := `<p onclick="alert(1)"><script>x()</script><a href="javascript:void(0)">click</a></p>`
	bad := ValidateEmailTemplate(xss)
	if bad.Safe || len(bad.Errors) != 3 {
		t.Fatalf("expected 3 XSS errors: %+v", bad)
	}
	a11y := `<html><body><img src="https://cdn.example.com/a.png"></body></html>`
	warn := ValidateEmailTemplate(a11y)
	if !warn.Safe || len(warn.Warnings) != 2 {
		t.Fatalf("expected 2 accessibility warnings: %+v", warn)
	}
}

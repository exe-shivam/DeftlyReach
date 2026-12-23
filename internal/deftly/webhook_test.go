// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestVerifyWebhookReplayGuard(t *testing.T) {
	body := []byte(`{"event":"bounce"}`)
	sig := SignWebhook("sec", 1700000000, body)
	if !VerifyWebhook("sec", 1700000000, sig, body, 1700000060, 300) {
		t.Fatal("fresh valid webhook should pass")
	}
	if VerifyWebhook("sec", 1700000000, sig, body, 1700000301, 300) {
		t.Fatal("stale webhook must be rejected")
	}
	if VerifyWebhook("sec", 1700000000, sig, []byte(`{"event":"bad"}`), 1700000010, 300) {
		t.Fatal("tampered webhook must be rejected")
	}
}

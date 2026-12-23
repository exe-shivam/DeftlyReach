// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestQueueHealthAndRetryDelay(t *testing.T) {
	if QueueRetryDelay(1, time.Second, 10*time.Second) != time.Second {
		t.Fatal("expected 1s delay on attempt 1")
	}
	if QueueRetryDelay(5, time.Second, 10*time.Second) != 10*time.Second {
		t.Fatal("expected capped 10s delay")
	}
	if EvaluateQueueHealth(10, 0, 1000) != "healthy" {
		t.Fatal("expected healthy")
	}
	if EvaluateQueueHealth(1500, 5, 1000) != "degraded" {
		t.Fatal("expected degraded")
	}
	if EvaluateQueueHealth(5000, 120, 1000) != "critical" {
		t.Fatal("expected critical")
	}
}

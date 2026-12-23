// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"math"
	"time"
)

// QueueRetryDelay computes bounded exponential backoff for email queue retries.
func QueueRetryDelay(attempt int, base, maxDelay time.Duration) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	delay := time.Duration(float64(base) * math.Pow(2, float64(attempt-1)))
	if delay > maxDelay || delay < 0 {
		return maxDelay
	}
	return delay
}

// EvaluateQueueHealth classifies sending queue backlog and error pressure.
func EvaluateQueueHealth(pending, failedLastHour, maxHealthyPending int) string {
	if failedLastHour >= 100 || (maxHealthyPending > 0 && pending > maxHealthyPending*3) {
		return "critical"
	}
	if failedLastHour >= 20 || (maxHealthyPending > 0 && pending > maxHealthyPending) {
		return "degraded"
	}
	return "healthy"
}

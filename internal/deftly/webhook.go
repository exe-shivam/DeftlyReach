// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
)

// SignWebhook computes HMAC-SHA256 over "<timestamp>.<body>".
func SignWebhook(secret string, timestampSec int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = fmt.Fprintf(mac, "%d.", timestampSec)
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhook checks HMAC-SHA256 signature and enforces a replay window (default 300s).
func VerifyWebhook(secret string, timestampSec int64, sigHex string, body []byte, nowSec, toleranceSec int64) bool {
	if secret == "" || sigHex == "" {
		return false
	}
	if toleranceSec <= 0 {
		toleranceSec = 300
	}
	if math.Abs(float64(nowSec-timestampSec)) > float64(toleranceSec) {
		return false
	}
	expected := SignWebhook(secret, timestampSec, body)
	return hmac.Equal([]byte(sigHex), []byte(expected))
}

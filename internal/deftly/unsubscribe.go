// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// SignUnsubscribeToken generates an HMAC-SHA256 token bound to subscriber and campaign IDs.
func SignUnsubscribeToken(secret, subscriberID, campaignID string, expiresUnix int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = fmt.Fprintf(mac, "%s|%s|%d", subscriberID, campaignID, expiresUnix)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyUnsubscribeToken validates token integrity and expiration in constant time.
func VerifyUnsubscribeToken(secret, subscriberID, campaignID, token string, expiresUnix, nowUnix int64) bool {
	if secret == "" || token == "" || expiresUnix < nowUnix {
		return false
	}
	expected := SignUnsubscribeToken(secret, subscriberID, campaignID, expiresUnix)
	return hmac.Equal([]byte(token), []byte(expected))
}

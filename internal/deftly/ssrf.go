// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// ValidateOutboundWebhookURL blocks non-HTTPS URLs, embedded creds, and private/loopback/metadata IPs.
func ValidateOutboundWebhookURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return errors.New("invalid webhook URL")
	}
	if u.Scheme != "https" {
		return errors.New("webhook URL must use https")
	}
	if u.User != nil {
		return errors.New("webhook URL must not embed credentials")
	}
	host := strings.ToLower(strings.Trim(u.Hostname(), "[]"))
	if host == "" || host == "localhost" || host == "metadata.google.internal" || host == "metadata" {
		return errors.New("webhook host is forbidden")
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
			return errors.New("webhook IP is in a forbidden private/reserved range")
		}
	}
	return nil
}

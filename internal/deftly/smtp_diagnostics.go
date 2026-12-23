// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import "strings"

// SMTPDiagnostic describes a classified SMTP relay response without leaking credentials.
type SMTPDiagnostic struct {
	Code      int
	Category  string // success, throttle, temp_fail, auth_fail, recipient_reject, policy_block, unknown
	Retryable bool
	Hint      string
}

// ClassifySMTPError maps SMTP status codes and error text to actionable diagnostics.
func ClassifySMTPError(code int, rawMsg string) SMTPDiagnostic {
	lower := strings.ToLower(rawMsg)
	switch {
	case code >= 200 && code < 300:
		return SMTPDiagnostic{Code: code, Category: "success", Retryable: false, Hint: "Accepted by relay (does not confirm inbox delivery)."}
	case code == 421 || code == 450 && strings.Contains(lower, "rate"):
		return SMTPDiagnostic{Code: code, Category: "throttle", Retryable: true, Hint: "Provider rate limit hit; lower sending concurrency and back off."}
	case code == 535 || code == 534 || strings.Contains(lower, "auth"):
		return SMTPDiagnostic{Code: code, Category: "auth_fail", Retryable: false, Hint: "Check SMTP username/password or app credential (never log raw password)."}
	case code == 550 && (strings.Contains(lower, "user unknown") || strings.Contains(lower, "no such user") || strings.Contains(lower, "does not exist")):
		return SMTPDiagnostic{Code: code, Category: "recipient_reject", Retryable: false, Hint: "Hard bounce: suppress recipient immediately."}
	case code == 550 || code == 554 || strings.Contains(lower, "spam") || strings.Contains(lower, "dmarc"):
		return SMTPDiagnostic{Code: code, Category: "policy_block", Retryable: false, Hint: "Check SPF, DKIM, DMARC alignment and sender reputation."}
	case code >= 400 && code < 500:
		return SMTPDiagnostic{Code: code, Category: "temp_fail", Retryable: true, Hint: "Transient SMTP failure; retry with exponential backoff."}
	default:
		return SMTPDiagnostic{Code: code, Category: "unknown", Retryable: false, Hint: "Inspect sanitized provider response details."}
	}
}

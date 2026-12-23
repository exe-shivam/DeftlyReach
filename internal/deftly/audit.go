// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"sync"
	"time"
)

// AuditEvent records an immutable admin action with redacted secrets.
type AuditEvent struct {
	ID        string
	OrgID     string
	ActorID   string
	Action    string
	Details   map[string]any
	CreatedAt time.Time
}

var secretAuditKeys = map[string]bool{
	"password": true, "smtp_password": true, "secret": true, "token": true,
	"api_key": true, "authorization": true, "cookie": true,
}

// RedactDetails recursively masks sensitive keys before audit persistence.
func RedactDetails(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		if secretAuditKeys[strings.ToLower(k)] {
			out[k] = "[REDACTED]"
			continue
		}
		if nested, ok := v.(map[string]any); ok {
			out[k] = RedactDetails(nested)
		} else {
			out[k] = v
		}
	}
	return out
}

// AuditLog stores workspace-isolated redacted audit events.
type AuditLog struct {
	mu     sync.RWMutex
	events []AuditEvent
}

// NewAuditLog constructs an empty AuditLog.
func NewAuditLog() *AuditLog { return &AuditLog{} }

// Record appends a redacted audit event.
func (l *AuditLog) Record(orgID, actorID, action string, details map[string]any) AuditEvent {
	ev := AuditEvent{ID: "aud_" + randomHex(8), OrgID: orgID, ActorID: actorID, Action: action, Details: RedactDetails(details), CreatedAt: time.Now().UTC()}
	l.mu.Lock()
	l.events = append(l.events, ev)
	l.mu.Unlock()
	return ev
}

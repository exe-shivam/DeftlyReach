// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
)

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Organization represents an isolated agency client workspace.
type Organization struct {
	ID       string
	Name     string
	Branding string
}

// AgencyManager enforces strict server-side organization isolation for subscribers and campaigns.
type AgencyManager struct {
	mu          sync.RWMutex
	orgs        map[string]Organization
	members     map[string]map[string]WorkspaceRole
	subscribers map[string]string // subscriberID -> orgID
}

// NewAgencyManager creates an empty AgencyManager.
func NewAgencyManager() *AgencyManager {
	return &AgencyManager{
		orgs:        make(map[string]Organization),
		members:     make(map[string]map[string]WorkspaceRole),
		subscribers: make(map[string]string),
	}
}

// CreateOrg registers an organization owned by ownerID.
func (m *AgencyManager) CreateOrg(name, ownerID string) Organization {
	org := Organization{ID: "org_" + randomHex(8), Name: name}
	m.mu.Lock()
	m.orgs[org.ID] = org
	m.members[org.ID] = map[string]WorkspaceRole{ownerID: RoleOwner}
	m.mu.Unlock()
	return org
}

// AddMember grants role to userID inside orgID.
func (m *AgencyManager) AddMember(orgID, userID string, role WorkspaceRole) {
	m.mu.Lock()
	if m.members[orgID] != nil {
		m.members[orgID][userID] = role
	}
	m.mu.Unlock()
}

// BindSubscriber records which organization owns subscriberID.
func (m *AgencyManager) BindSubscriber(subscriberID, orgID string) {
	m.mu.Lock()
	m.subscribers[subscriberID] = orgID
	m.mu.Unlock()
}

// CanAccessSubscriber denies cross-organization subscriber access.
func (m *AgencyManager) CanAccessSubscriber(subscriberID, userID string, perm Permission) error {
	m.mu.RLock()
	orgID, ok := m.subscribers[subscriberID]
	if !ok {
		m.mu.RUnlock()
		return errors.New("subscriber not found")
	}
	role, isMember := m.members[orgID][userID]
	m.mu.RUnlock()
	if !isMember {
		return errors.New("cross-organization access denied")
	}
	return RequirePermission(role, perm)
}

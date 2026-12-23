// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// BackupManifest describes a verifiable backup archive or dump.
type BackupManifest struct {
	ArtifactName string    `json:"artifact_name"`
	SHA256       string    `json:"sha256"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}

// BuildBackupManifest computes a SHA-256 integrity manifest for raw backup bytes.
func BuildBackupManifest(artifactName string, data []byte, at time.Time) (BackupManifest, error) {
	if artifactName == "" {
		return BackupManifest{}, errors.New("artifact name is required")
	}
	sum := sha256.Sum256(data)
	return BackupManifest{
		ArtifactName: artifactName,
		SHA256:       hex.EncodeToString(sum[:]),
		SizeBytes:    int64(len(data)),
		CreatedAt:    at.UTC(),
	}, nil
}

// VerifyBackupManifest checks that data matches the recorded size and SHA-256 digest.
func VerifyBackupManifest(m BackupManifest, data []byte) error {
	if int64(len(data)) != m.SizeBytes {
		return fmt.Errorf("backup size mismatch: expected %d, got %d", m.SizeBytes, len(data))
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != m.SHA256 {
		return fmt.Errorf("backup checksum mismatch: expected %s, got %s", m.SHA256, got)
	}
	return nil
}

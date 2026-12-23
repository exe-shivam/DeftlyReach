// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestBackupManifest(t *testing.T) {
	data := []byte("-- deftlyreach pg_dump sample --")
	m, err := BuildBackupManifest("deftlyreach-2026-12-23.sql", data, time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := VerifyBackupManifest(m, data); err != nil {
		t.Fatalf("expected valid manifest: %v", err)
	}
	if err := VerifyBackupManifest(m, append([]byte{}, "tampered"...)); err == nil {
		t.Fatal("expected mismatch error on tampered data")
	}
	corrupted := append([]byte(nil), data...)
	corrupted[0] ^= 0xff
	if err := VerifyBackupManifest(m, corrupted); err == nil {
		t.Fatal("expected checksum mismatch error on corrupted byte")
	}
}

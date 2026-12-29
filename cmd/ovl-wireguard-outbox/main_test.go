package main

import (
	"os"
	"ovl-rebuilt-api/internal/adapters/wireguard/epoch"
	"path/filepath"
	"testing"
)

func TestPrivateTransfer(t *testing.T) {
	d := t.TempDir()
	if err := os.Chmod(d, 0700); err != nil {
		t.Fatal(err)
	}
	node, server := "123e4567-e89b-42d3-a456-426614174000", "223e4567-e89b-42d3-a456-426614174000"
	if _, err := transfer(d, node, server, 1); err == nil {
		t.Fatal("missing journal accepted")
	}
	j, err := epoch.Open(filepath.Join(d, "journal.sqlite"), node, server)
	if err != nil {
		t.Fatal(err)
	}
	j.Close()
	if _, err := transfer(d, server, node, 1); err == nil {
		t.Fatal("identity mismatch accepted")
	}
	lock, err := epoch.AcquireWriterLock(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transfer(d, node, server, 1); err == nil {
		t.Fatal("competing writer admitted")
	}
	lock.Close()
	if n, err := transfer(d, node, server, 1); err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

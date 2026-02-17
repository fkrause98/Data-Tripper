package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileMgr_Append_IncrementsBlocks(t *testing.T) {
	dbDir := t.TempDir()
	fm, err := NewFileMgr(dbDir, 400)
	if err != nil {
		t.Fatalf("Failed to create FileMgr: %v", err)
	}

	filename := "testfile"

	blk0, err := fm.Append(filename)
	if err != nil {
		t.Fatalf("Append failed: %v", err)
	}

	if blk0.Number() != 0 {
		t.Errorf("First block should be 0, got %d", blk0.Number())
	}

	blk1, err := fm.Append(filename)
	if err != nil {
		t.Fatalf("Append 2 failed: %v", err)
	}

	if blk1.Number() != 1 {
		t.Errorf("Second block should be 1, got %d", blk1.Number())
	}

	if blk1.FileName() != filename {
		t.Errorf("Filename mismatch. Want %s, got %s", filename, blk1.FileName())
	}
}

func TestFileMgr_WriteAndRead_DataIntegrity(t *testing.T) {
	dbDir := t.TempDir()
	blockSize := 1024
	fm, _ := NewFileMgr(dbDir, blockSize)
	filename := "integrity_test"

	blk, err := fm.Append(filename)
	if err != nil {
		t.Fatalf("Append failed: %v", err)
	}

	p1 := NewPage(blockSize)
	p1.SetString(0, "SimpleDB in Go")
	p1.SetInt(20, 9999)

	if err := fm.Write(blk, p1); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	p2 := NewPage(blockSize)
	if err := fm.Read(blk, p2); err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if val := p2.GetString(0); val != "SimpleDB in Go" {
		t.Errorf("String read mismatch. Got %q", val)
	}
	if val := p2.GetInt(20); val != 9999 {
		t.Errorf("Int read mismatch. Got %d", val)
	}
}

func TestFileMgr_Append_UpdatesFileSize(t *testing.T) {
	dbDir := t.TempDir()
	blockSize := 256
	fm, err := NewFileMgr(dbDir, blockSize)
	if err != nil {
		t.Fatalf("Failed to instance File Manager %v", err)
	}
	filename := "filesize_test"

	fm.Append(filename)
	fm.Append(filename)

	path := filepath.Join(dbDir, filename)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}

	expectedSize := int64(blockSize * 2)
	if info.Size() != expectedSize {
		t.Errorf("File size incorrect. Want %d, got %d", expectedSize, info.Size())
	}
}

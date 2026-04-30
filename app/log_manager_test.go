package main

import (
	"fmt"
	"testing"
)

func makeLogRecord(s string, n int) []byte {
	npos := MaxLength(len(s))
	b := make([]byte, npos+4)
	p := NewPageFromBytes(b)
	p.SetString(0, s)
	p.SetInt(npos, n)
	return b
}

func decodeLogRecord(rec []byte) (string, int) {
	p := NewPageFromBytes(rec)
	s := p.GetString(0)
	n := p.GetInt(MaxLength(len(s)))
	return s, n
}

func newTestLogMgr(t *testing.T) *LogMgr {
	t.Helper()
	fm, err := NewFileMgr(t.TempDir(), 400)
	if err != nil {
		t.Fatalf("NewFileMgr: %v", err)
	}
	lm, err := NewLogMgr(fm, "logtest")
	if err != nil {
		t.Fatalf("NewLogMgr: %v", err)
	}
	return lm
}

func appendRecords(t *testing.T, lm *LogMgr, start, end int) {
	t.Helper()
	for i := start; i <= end; i++ {
		lsn, err := lm.Append(makeLogRecord(fmt.Sprintf("record%d", i), i+100))
		if err != nil {
			t.Fatalf("Append record%d: %v", i, err)
		}
		if lsn != i {
			t.Errorf("record%d: got LSN %d, want %d", i, lsn, i)
		}
	}
}

func collectRecords(t *testing.T, lm *LogMgr) [][2]any {
	t.Helper()
	iter, err := lm.Iterator()
	if err != nil {
		t.Fatalf("Iterator: %v", err)
	}
	var out [][2]any
	for iter.HasNext() {
		rec, err := iter.Next()
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		s, n := decodeLogRecord(rec)
		out = append(out, [2]any{s, n})
	}
	return out
}

func TestLogMgr_Append_SequentialLSNs(t *testing.T) {
	lm := newTestLogMgr(t)
	appendRecords(t, lm, 1, 35)
}

func TestLogMgr_Iterator_ReturnsRecordsNewestFirst(t *testing.T) {
	lm := newTestLogMgr(t)
	appendRecords(t, lm, 1, 35)

	records := collectRecords(t, lm)

	if len(records) != 35 {
		t.Fatalf("got %d records, want 35", len(records))
	}
	for j, entry := range records {
		i := 35 - j // newest first
		wantStr := fmt.Sprintf("record%d", i)
		wantInt := i + 100
		if entry[0] != wantStr || entry[1] != wantInt {
			t.Errorf("records[%d] = [%v, %v], want [%s, %d]", j, entry[0], entry[1], wantStr, wantInt)
		}
	}
}

func TestLogMgr_FlushByLSN_AllRecordsReadable(t *testing.T) {
	lm := newTestLogMgr(t)
	appendRecords(t, lm, 1, 35)
	appendRecords(t, lm, 36, 70)

	if err := lm.Flush(65); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	records := collectRecords(t, lm)

	if len(records) != 70 {
		t.Fatalf("got %d records, want 70", len(records))
	}
	for j, entry := range records {
		i := 70 - j
		wantStr := fmt.Sprintf("record%d", i)
		wantInt := i + 100
		if entry[0] != wantStr || entry[1] != wantInt {
			t.Errorf("records[%d] = [%v, %v], want [%s, %d]", j, entry[0], entry[1], wantStr, wantInt)
		}
	}
}

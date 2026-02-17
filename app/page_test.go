package main

import (
	"math"
	"testing"
)

func TestPage_Int_Boundaries(t *testing.T) {
	p := NewPage(100)

	tests := []struct {
		val int
	}{
		{0},
		{-1},
		{math.MaxInt32},
		{math.MinInt32},
	}

	for _, tt := range tests {
		p.SetInt(0, tt.val)
		if got := p.GetInt(0); got != tt.val {
			t.Errorf("GetInt() = %v, want %v", got, tt.val)
		}
	}
}

func TestPage_String_EdgeCases(t *testing.T) {
	p := NewPage(100)

	tests := []struct {
		val string
	}{
		{""},
		{"Hello World"},
		{"€"},
		{"\n\t\r"},
	}

	for _, tt := range tests {
		p.SetString(0, tt.val)
		if got := p.GetString(0); got != tt.val {
			t.Errorf("GetString() = %q, want %q", got, tt.val)
		}
	}
}

func TestPage_Bytes_EdgeCases(t *testing.T) {
	p := NewPage(100)

	tests := [][]byte{
		{},
		nil,
		{0x00, 0xFF, 0x1A},
	}

	for _, tt := range tests {
		p.SetBytes(0, tt)
		got := p.GetBytes(0)

		if len(got) != len(tt) {
			t.Errorf("GetBytes len = %d, want %d", len(got), len(tt))
		}
		for i := range got {
			if got[i] != tt[i] {
				t.Errorf("Byte mismatch at index %d", i)
			}
		}
	}
}

func TestPage_MaxLength(t *testing.T) {
	if got := MaxLength(10); got != 14 {
		t.Errorf("MaxLength(10) = %d, want 14", got)
	}
	if got := MaxLength(0); got != 4 {
		t.Errorf("MaxLength(0) = %d, want 4", got)
	}
}

func TestPage_SequentialAccess(t *testing.T) {
	p := NewPage(100)

	intVal := 12345
	strVal := "testing"

	p.SetInt(20, intVal)
	p.SetString(24, strVal)

	if got := p.GetInt(20); got != intVal {
		t.Errorf("Sequential Int read failed. Got %d, want %d", got, intVal)
	}
	if got := p.GetString(24); got != strVal {
		t.Errorf("Sequential String read failed. Got %q, want %q", got, strVal)
	}
}

func TestPage_BufferOverflow_Panics(t *testing.T) {
	p := NewPage(10)

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic when writing out of bounds, but code did not panic")
		}
	}()

	p.SetInt(8, 123)
}

func TestPage_BufferUnderflow_Panics(t *testing.T) {
	p := NewPage(10)

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic when reading out of bounds, but code did not panic")
		}
	}()

	p.GetInt(8)
}

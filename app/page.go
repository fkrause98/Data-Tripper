package main

import (
	"encoding/binary"
)

type Page struct {
	buffer []byte
}

func NewPage(blockSize int) *Page {
	return &Page{
		buffer: make([]byte, blockSize),
	}
}

func NewPageFromBytes(b []byte) *Page {
	return &Page{
		buffer: b,
	}
}

func (p *Page) GetInt(offset int) int {
	return int(int32(binary.BigEndian.Uint32(p.buffer[offset : offset+4])))
}

func (p *Page) SetInt(offset int, n int) {
	binary.BigEndian.PutUint32(p.buffer[offset:offset+4], uint32(n))
}

func (p *Page) GetBytes(offset int) []byte {
	length := int(int32(binary.BigEndian.Uint32(p.buffer[offset : offset+4])))
	data := make([]byte, length)
	copy(data, p.buffer[offset+4:offset+4+length])
	return data
}

func (p *Page) SetBytes(offset int, b []byte) {
	binary.BigEndian.PutUint32(p.buffer[offset:offset+4], uint32(len(b)))
	copy(p.buffer[offset+4:], b)
}

func (p *Page) GetString(offset int) string {
	return string(p.GetBytes(offset))
}

func (p *Page) SetString(offset int, s string) {
	p.SetBytes(offset, []byte(s))
}

func MaxLength(strlen int) int {
	return 4 + strlen
}

func (p *Page) Contents() []byte {
	return p.buffer
}

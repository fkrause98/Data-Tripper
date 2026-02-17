package main

import "fmt"

type BlockId struct {
	blknum   int
	filename string
}

func NewBlockId(filename string, blknum int) *BlockId {
	return &BlockId{
		filename: filename,
		blknum:   blknum,
	}
}

func (b *BlockId) FileName() string {
	return b.filename
}

func (b *BlockId) Number() int {
	return b.blknum
}

func (b *BlockId) String() string {
	return fmt.Sprintf("[file %s, block %d]", b.filename, b.blknum)
}

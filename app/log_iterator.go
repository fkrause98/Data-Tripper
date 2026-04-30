package main

type LogIterator struct {
	fm         *FileMgr
	blk        BlockId
	p          *Page
	currentpos int
}

func NewLogIterator(fm *FileMgr, blk BlockId) (*LogIterator, error) {
	p := NewPage(fm.BlockSize())
	it := &LogIterator{fm: fm, blk: blk, p: p}
	if err := it.moveToBlock(blk); err != nil {
		return nil, err
	}
	return it, nil
}

func (it *LogIterator) HasNext() bool {
	return it.currentpos < it.fm.BlockSize() || it.blk.Number() > 0
}

func (it *LogIterator) Next() ([]byte, error) {
	if it.currentpos == it.fm.BlockSize() {
		if err := it.moveToBlock(*NewBlockId(it.blk.FileName(), it.blk.Number()-1)); err != nil {
			return nil, err
		}
	}
	rec := it.p.GetBytes(it.currentpos)
	it.currentpos += 4 + len(rec)
	return rec, nil
}

func (it *LogIterator) moveToBlock(blk BlockId) error {
	it.blk = blk
	if err := it.fm.Read(&it.blk, it.p); err != nil {
		return err
	}
	it.currentpos = it.p.GetInt(0)
	return nil
}

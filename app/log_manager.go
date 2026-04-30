package main

import "sync"

type LogMgr struct {
	fm           *FileMgr
	logFile      string
	logPage      *Page
	currentBlk   BlockId
	latestLSN    int
	lastSavedLSN int
	mu           sync.Mutex
}

func NewLogMgr(fm *FileMgr, logFile string) (lm *LogMgr, err error) {
	bytes := make([]byte, fm.blockSize)
	logSize, err := fm.length(logFile)
	if err != nil {
		return nil, err
	}
	logPage := NewPageFromBytes(bytes)
	lm = &LogMgr{
		fm:      fm,
		logFile: logFile,
		logPage: logPage,
	}
	if logSize == 0 {
		newBlock, err := lm.appendNewBlock()
		if err != nil {
			return nil, err
		}
		lm.currentBlk = *newBlock
	} else {
		lm.currentBlk = *NewBlockId(logFile, logSize-1)
		fm.Read(&lm.currentBlk, logPage)
	}
	return
}

func (lm *LogMgr) Flush(lsn int) error {
	if lsn >= lm.lastSavedLSN {
		return lm.flush()
	}
	return nil
}

func (lm *LogMgr) Iterator() (*LogIterator, error) {
	if err := lm.flush(); err != nil {
		return nil, err
	}
	return NewLogIterator(lm.fm, lm.currentBlk)
}

func (lm *LogMgr) Append(logrec []byte) (int, error) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	boundary := lm.logPage.GetInt(0)
	recsize := len(logrec)
	bytesneeded := recsize + 4
	if boundary-bytesneeded < 4 {
		if err := lm.flush(); err != nil {
			return 0, err
		}
		newBlk, err := lm.appendNewBlock()
		if err != nil {
			return 0, err
		}
		lm.currentBlk = *newBlk
		boundary = lm.logPage.GetInt(0)
	}
	recpos := boundary - bytesneeded
	lm.logPage.SetBytes(recpos, logrec)
	lm.logPage.SetInt(0, recpos)
	lm.latestLSN++
	return lm.latestLSN, nil
}

func (lm *LogMgr) appendNewBlock() (*BlockId, error) {
	id, err := lm.fm.Append(lm.logFile)
	if err != nil {
		return nil, err
	}
	lm.logPage.SetInt(0, lm.fm.BlockSize())
	if err := lm.fm.Write(id, lm.logPage); err != nil {
		return nil, err
	}
	return id, nil
}

func (lm *LogMgr) flush() error {
	if err := lm.fm.Write(&lm.currentBlk, lm.logPage); err != nil {
		return err
	}
	lm.lastSavedLSN = lm.latestLSN
	return nil
}

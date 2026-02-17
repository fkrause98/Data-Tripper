package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type FileMgr struct {
	dbDirectory string
	blockSize   int
	isNew       bool
	lock        sync.Mutex
	openFiles   map[string]*os.File
}

func NewFileMgr(dbDirectory string, blockSize int) (*FileMgr, error) {
	fm := &FileMgr{
		dbDirectory: dbDirectory,
		blockSize:   blockSize,
		openFiles:   make(map[string]*os.File),
	}

	if _, err := os.Stat(dbDirectory); os.IsNotExist(err) {
		fm.isNew = true
	} else {
		fm.isNew = false
	}

	if fm.isNew {
		if err := os.MkdirAll(dbDirectory, 0755); err != nil {
			return nil, err
		}
	}

	entries, err := os.ReadDir(dbDirectory)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "temp") {
			fullPath := filepath.Join(dbDirectory, entry.Name())
			if err := os.Remove(fullPath); err != nil {
				return nil, err
			}
		}
	}

	return fm, nil
}

func (fm *FileMgr) IsNew() bool {
	return fm.isNew
}

func (fm *FileMgr) BlockSize() int {
	return fm.blockSize
}

func (fm *FileMgr) getFile(filename string) (f *os.File, err error) {
	f, ok := fm.openFiles[filename]

	if !ok {
		path := filepath.Join(fm.dbDirectory, filename)
		f, err = os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
		fm.openFiles[filename] = f
		if err != nil {
			return nil, err
		}
	}
	return f, nil
}

func (fm *FileMgr) length(filename string) (l int, err error) {
	f, err := fm.getFile(filename)
	if err != nil {
		return 0, err
	}
	info, err := f.Stat()

	if err != nil {
		return 0, err
	}

	return int(info.Size()) / fm.blockSize, nil
}

func (fm *FileMgr) Read(blockId *BlockId, p *Page) (err error) {
	defer fm.lock.Unlock()
	fm.lock.Lock()
	if f, err := fm.getFile(blockId.FileName()); err == nil {
		f.Seek(int64(blockId.Number()*fm.blockSize), io.SeekStart)
		f.Read(p.buffer)
		return nil
	} else {
		return err
	}
}

func (fm *FileMgr) Write(blockId *BlockId, p *Page) (err error) {
	defer fm.lock.Unlock()
	fm.lock.Lock()
	if f, err := fm.getFile(blockId.FileName()); err == nil {
		f.Seek(int64(blockId.Number()*fm.blockSize), io.SeekStart)
		f.Write(p.buffer)
		return nil
	} else {
		return err
	}
}

func (fm *FileMgr) Append(filename string) (*BlockId, error) {
	fm.lock.Lock()
	defer fm.lock.Unlock()

	f, err := fm.getFile(filename)
	if err != nil {
		return nil, err
	}

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}

	newBlkNum := int(info.Size()) / fm.blockSize
	b := make([]byte, fm.blockSize)

	if _, err := f.WriteAt(b, int64(newBlkNum*fm.blockSize)); err != nil {
		return nil, err
	}

	return NewBlockId(filename, newBlkNum), nil
}

package storage

import "os"

const PageSize = 4096

type Pager struct {
	file       *os.File
	numPages   uint32
}

func Open(path string) (*Pager, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	return &Pager{file: f, numPages: uint32(info.Size() / PageSize)}, nil
}

func (p *Pager) Allocate() uint32 {
	pageNum := p.numPages
	p.numPages++
	return pageNum
}

func (p *Pager) ReadPage(pageNum uint32) ([]byte, error) {
	buf := make([]byte, PageSize)
	_, err := p.file.ReadAt(buf, int64(pageNum)*PageSize)
	if err != nil {
		return nil, err
	}
	return buf, nil
}

func (p *Pager) WritePage(pageNum uint32, data []byte) error {
	_, err := p.file.WriteAt(data, int64(pageNum)*PageSize)
	return err
}

func (p *Pager) Close() error {
	return p.file.Close()
}

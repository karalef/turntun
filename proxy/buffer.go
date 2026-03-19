package proxy

import (
	"io"
	"sync"
)

func NewBuffer(size int) *Buffer {
	if size == 0 {
		size = 32 * 1024
	}
	size = max(size, 1024)
	return &Buffer{size: size}
}

type Buffer struct {
	size int
	pool sync.Pool
}

func (b *Buffer) Get() []byte {
	pooled := b.pool.Get()
	if pooled != nil {
		return pooled.([]byte)
	}
	return make([]byte, b.size)
}

func (b *Buffer) Copy(dst io.Writer, src io.Reader) error {
	buf := b.Get()
	defer b.pool.Put(buf)
	_, err := io.CopyBuffer(dst, src, buf)
	return err
}

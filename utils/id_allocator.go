package utils

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"sync/atomic"
)

type Uint32IdAllocator struct {
	id     uint32
	initId uint32
	maxId  uint32
}

func NewUint32IdAllocator(seq int) *Uint32IdAllocator {
	initId := uint32(seq) << 10
	return &Uint32IdAllocator{id: initId, initId: initId, maxId: initId | 0xfffffff}
}

func (uia *Uint32IdAllocator) Get() uint32 {
	for {
		id := atomic.AddUint32(&uia.id, 1)
		if id < uia.maxId {
			return id
		}
		// 到达上界时回绕到 initId，随后由下一轮循环重新分配，避免多个协程同时回绕时返回重复 ID。
		atomic.CompareAndSwapUint32(&uia.id, id, uia.initId)
	}
}

func GenerateSessionId() (string, error) {
	k := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, k); err != nil {
		return "", err
	}
	return hex.EncodeToString(k), nil
}

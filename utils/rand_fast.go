package utils

import (
	"sync"
	"time"
)

var (
	FastRandUtil = NewFastRand(uint64(time.Now().UnixNano()))
)

type FastRand struct {
	mu   sync.Mutex
	seed uint64
}

func NewFastRand(seed uint64) *FastRand {
	if seed == 0 {
		seed = 0x9e3779b97f4a7c15
	}
	return &FastRand{seed: seed}
}

func (r *FastRand) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	v := r.Uint32()
	return int((uint64(v) * uint64(n)) >> 32)
}

func (r *FastRand) Uint32() uint32 {
	r.mu.Lock()
	r.seed ^= r.seed << 13
	r.seed ^= r.seed >> 17
	r.seed ^= r.seed << 5
	v := r.seed
	r.mu.Unlock()
	return uint32(v)
}

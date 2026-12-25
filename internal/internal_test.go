package internal

import (
	"bytes"
	"testing"
)

func TestBufferPoolZeroAndNormal(t *testing.T) {
	p := NewBufferPool(0, 1024)
	b := p.Get(0)
	if b == nil || b.Cap() < 1 {
		t.Fatalf("Get(0) returned %v", b)
	}
	b.WriteString("hello")
	p.Put(b)

	b2 := p.Get(100)
	if b2.Cap() < 100 {
		t.Fatalf("cap = %d, want >= 100", b2.Cap())
	}
	if b2.Len() != 0 {
		t.Fatalf("buffer not reset, len=%d", b2.Len())
	}

	big := p.Get(4096)
	if big.Cap() < 4096 {
		t.Fatalf("big cap = %d, want >= 4096", big.Cap())
	}
	p.Put(big)
}

func TestBinaryCeil(t *testing.T) {
	cases := map[uint32]uint32{0: 1, 1: 1, 2: 2, 3: 4, 5: 8, 1024: 1024, 1025: 2048}
	for in, want := range cases {
		if got := binaryCeil(in); got != want {
			t.Errorf("binaryCeil(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestBufferPoolPutNil(t *testing.T) {
	p := NewBufferPool(16, 256)
	p.Put(nil)
	p.Put(bytes.NewBuffer(make([]byte, 0, 32)))
}

func TestDequeBasic(t *testing.T) {
	var d Deque[int]
	for i := 0; i < 10; i++ {
		d.PushBack(i)
	}
	if d.Len() != 10 {
		t.Fatalf("Len = %d, want 10", d.Len())
	}
	for i := 0; i < 10; i++ {
		if got := d.PopFront(); got != i {
			t.Fatalf("PopFront = %d, want %d", got, i)
		}
	}
	if d.Len() != 0 {
		t.Fatalf("Len = %d, want 0", d.Len())
	}
	if got := d.PopFront(); got != 0 {
		t.Fatalf("PopFront on empty = %d, want 0", got)
	}
}

func TestDequeResetClearsReferences(t *testing.T) {
	var d Deque[*int]
	v := 42
	d.PushBack(&v)
	d.Reset()
	if len(d.elements) != 1 || d.elements[0].value != nil {
		t.Fatalf("Reset did not clear element values: %+v", d.elements)
	}
	if d.Len() != 0 {
		t.Fatalf("Len = %d, want 0", d.Len())
	}
	// Reuse after reset.
	d.PushBack(&v)
	if d.PopFront() != &v {
		t.Fatal("deque reuse after reset failed")
	}
}

func TestDequePushFrontAndBack(t *testing.T) {
	var d Deque[int]
	d.PushBack(2)
	d.PushFront(1)
	d.PushBack(3)
	if d.Front().Value() != 1 || d.Back().Value() != 3 {
		t.Fatalf("front=%d back=%d", d.Front().Value(), d.Back().Value())
	}
	if got := d.PopBack(); got != 3 {
		t.Fatalf("PopBack = %d", got)
	}
	if got := d.PopFront(); got != 1 {
		t.Fatalf("PopFront = %d", got)
	}
}

func TestStackPopEmpty(t *testing.T) {
	var s Stack[int]
	if got := s.Pop(); got != 0 {
		t.Fatalf("Pop empty = %d", got)
	}
	s.Push(1)
	s.Push(2)
	if s.Pop() != 2 || s.Pop() != 1 {
		t.Fatal("stack pop order wrong")
	}
}

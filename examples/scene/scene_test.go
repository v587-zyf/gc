package scene

import (
	"sort"
	"sync"
	"testing"

	"github.com/v587-zyf/gc/iface"
)

func TestAOIGetGidByPos(t *testing.T) {
	m := NewAOIManager(0, 300, 3, 0, 500, 5)
	cases := []struct {
		x, y float32
		want int
	}{
		{0, 0, 0},
		{50, 50, 0},
		{150, 150, 1*3 + 1},
		{299, 499, 4*3 + 2},
		{-10, -10, 0},
		{1000, 1000, 4*3 + 2},
	}
	for _, c := range cases {
		if got := m.GetGidByPos(c.x, c.y); got != c.want {
			t.Errorf("GetGidByPos(%v,%v)=%d want %d", c.x, c.y, got, c.want)
		}
	}
}

func TestAOIGetSurroundGridByGidNonSquare(t *testing.T) {
	m := NewAOIManager(0, 300, 3, 0, 500, 5)
	// (x=1,y=2) -> gid=7，九宫格应覆盖 y=1..3、x=0..2。
	got := m.GetSurroundGridByGid(7)
	ids := make([]int, 0, len(got))
	for _, g := range got {
		if g == nil {
			t.Fatal("surround grid contains nil")
		}
		ids = append(ids, g.ID())
	}
	sort.Ints(ids)
	want := []int{3, 4, 5, 6, 7, 8, 9, 10, 11}
	if len(ids) != len(want) {
		t.Fatalf("ids=%v want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids=%v want %v", ids, want)
		}
	}

	// 角格只有 4 个相邻格子。
	if corner := m.GetSurroundGridByGid(0); len(corner) != 4 {
		t.Fatalf("corner len=%d want 4", len(corner))
	}
	// 越界 gid 安全返回空。
	if out := m.GetSurroundGridByGid(100); len(out) != 0 {
		t.Fatalf("out-of-range gid returned %d grids", len(out))
	}
}

func TestAOIGetObjsSByPos(t *testing.T) {
	m := NewAOIManager(0, 300, 3, 0, 500, 5)
	// 在格子 (1,2) gid=7 的中心放一个对象。
	m.AddToGridByPos(iface.TileType(1), 150, 250)
	got := m.GetObjsSByPos(150, 250)
	if got[iface.TileType(1)] != 1 {
		t.Fatalf("GetObjsSByPos=%v", got)
	}
	// 边界外坐标被夹取到合法格子，不 panic。
	m.AddToGridByPos(iface.TileType(2), 1000, 1000)
	got = m.GetObjsSByPos(1000, 1000)
	if got[iface.TileType(2)] != 1 {
		t.Fatalf("clamped GetObjsSByPos=%v", got)
	}
}

func TestPointGetObjsSliceAndCopy(t *testing.T) {
	p := NewGrid(1, 0, 10, 0, 10)
	p.AddObj(iface.TileType(1))
	p.AddObj(iface.TileType(2))
	p.AddObj(iface.TileType(3))

	slice := p.GetObjsSlice()
	if len(slice) != 3 {
		t.Fatalf("len=%d want 3", len(slice))
	}
	seen := make(map[iface.TileType]bool)
	for _, v := range slice {
		if v == 0 {
			t.Fatal("GetObjsSlice contains zero value")
		}
		seen[v] = true
	}
	if !seen[1] || !seen[2] || !seen[3] {
		t.Fatalf("GetObjsSlice=%v", slice)
	}

	// GetObjs 返回副本，外部修改不影响内部 map。
	objs := p.GetObjs()
	delete(objs, iface.TileType(1))
	objs[iface.TileType(99)] = struct{}{}
	if len(p.GetObjs()) != 3 {
		t.Fatalf("internal map mutated via GetObjs: %v", p.GetObjs())
	}
	if p.GetObjsSlice()[0] == 0 {
		t.Fatal("unexpected zero tile type")
	}
}

func TestPointConcurrentReadWrite(t *testing.T) {
	p := NewGrid(1, 0, 10, 0, 10)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			p.AddObj(iface.TileType(i % 7))
			if i%3 == 0 {
				p.RemoveObj(iface.TileType(i % 7))
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = p.GetObjs()
			_ = p.GetObjsSlice()
		}
	}()
	wg.Wait()
}

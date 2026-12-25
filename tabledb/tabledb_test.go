package tabledb

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tealeg/xlsx"
	"github.com/v587-zyf/gc/iface"
)

type testCfg struct {
	Id   int    `col:"id" client:"id"`
	Name string `col:"name" client:"name"`
}

func TestDecoders(t *testing.T) {
	var is IntSlice
	if err := is.Decode("1|2|3"); err != nil || !reflect.DeepEqual([]int(is), []int{1, 2, 3}) {
		t.Fatalf("IntSlice=%v err=%v", is, err)
	}
	if is.String(",") != "1,2,3" || len(is.ToInt32Slice()) != 3 {
		t.Fatal("IntSlice String/ToInt32Slice wrong")
	}

	var fs FloatSlice
	if err := fs.Decode("1.5|2.5"); err != nil || len(fs) != 2 || fs[1] != 2.5 {
		t.Fatalf("FloatSlice=%v err=%v", fs, err)
	}

	var ss StringSlice
	if err := ss.Decode("a|b"); err != nil || !reflect.DeepEqual([]string(ss), []string{"a", "b"}) {
		t.Fatalf("StringSlice=%v err=%v", ss, err)
	}
	if err := ss.Decode("  "); err != nil || len(ss) != 0 {
		t.Fatalf("empty StringSlice=%v err=%v", ss, err)
	}

	var im IntMap
	if err := im.Decode("1,10|2,20"); err != nil || im[1] != 10 || im[2] != 20 {
		t.Fatalf("IntMap=%v err=%v", im, err)
	}
	if err := im.Decode("1,10|1,20"); err == nil {
		t.Fatal("duplicate IntMap key should error")
	}
	if err := im.Decode("1"); err == nil {
		t.Fatal("bad IntMap item should error")
	}
	im.Add(IntMap{1: 5})
	if im[1] != 15 || im.Clone()[2] != 20 {
		t.Fatalf("IntMap Add/Clone wrong: %v", im)
	}

	var hms HmsTime
	if err := hms.Decode("1:2:3"); err != nil || hms.Hour != 1 || hms.Minute != 2 || hms.Second != 3 {
		t.Fatalf("HmsTime=%+v err=%v", hms, err)
	}
	if hms.GetSecondsFromZero() != 3723 || hms.String() != "1:2:3" {
		t.Fatalf("HmsTime string/sec wrong: %s %d", hms.String(), hms.GetSecondsFromZero())
	}
	if err := hms.Decode("25:00:00"); err == nil {
		t.Fatal("invalid hour should error")
	}
	var hmss HmsTimes
	if err := hmss.Decode("1:2:3|4:5:6"); err != nil || len(hmss) != 2 {
		t.Fatalf("HmsTimes=%v err=%v", hmss, err)
	}

	var is2 IntSlice2
	if err := is2.Decode("1,2|3,4"); err != nil || len(is2) != 2 || is2[1][1] != 4 {
		t.Fatalf("IntSlice2=%v err=%v", is2, err)
	}
	var ss2 StringSlice2
	if err := ss2.Decode("a,b;c,d"); err != nil || len(ss2) != 2 || ss2[0][1] != "b" {
		t.Fatalf("StringSlice2=%v err=%v", ss2, err)
	}
}

func TestDecodeConfValues(t *testing.T) {
	if err := DecodeConfValues(nil, nil); err == nil {
		t.Fatal("nil obj should error")
	}
	if err := DecodeConfValues(testCfg{}, nil); err == nil {
		t.Fatal("non-pointer should error")
	}
	conf := &struct {
		A int    `conf:"a"`
		B string `conf:"b" default:"def"`
		C bool   `conf:"c"`
		D int    `conf:"missing" default:"7"`
		E IntSlice `conf:"e"`
	}{}
	if err := DecodeConfValues(conf, map[string]*GlobalBaseCfg{
		"a": {Name: "a", Value: "42"},
		"b": {Name: "b", Value: "val"},
		"c": {Name: "c", Value: "true"},
		"e": {Name: "e", Value: "1|2"},
	}); err != nil {
		t.Fatalf("DecodeConfValues: %v", err)
	}
	if conf.A != 42 || conf.B != "val" || !conf.C || conf.D != 7 || len(conf.E) != 2 {
		t.Fatalf("conf=%+v", conf)
	}
}

type mapDb struct {
	Cfgs map[int]*testCfg
	Name string
}

func (mapDb) Init(string)            {}
func (mapDb) Patch()                 {}
func (mapDb) Load(iface.ITableDb) error { return nil }
func (mapDb) GetConf() any           { return nil }
func (mapDb) CheckConf(any) error    { return nil }

func TestMapLoader(t *testing.T) {
	db := mapDb{}
	load := MapLoader("Cfgs", "Id")
	objs := []interface{}{&testCfg{Id: 1, Name: "a"}, &testCfg{Id: 2, Name: "b"}}
	if err := load(&db, objs); err != nil {
		t.Fatalf("MapLoader: %v", err)
	}
	if len(db.Cfgs) != 2 || db.Cfgs[2].Name != "b" {
		t.Fatalf("Cfgs=%v", db.Cfgs)
	}
	if err := load(&db, []interface{}{&testCfg{Id: 1}}); err == nil {
		t.Fatal("duplicate key should error")
	}
	if err := load(&db, []interface{}{"not-pointer"}); err == nil {
		t.Fatal("bad obj should error")
	}
	if err := MapLoader("Name", "Id")(&db, nil); err == nil {
		t.Fatal("non-map field should error")
	}
	if err := load(nil, objs); err == nil {
		t.Fatal("nil db should error")
	}
	if err := load(db, objs); err == nil {
		t.Fatal("non-pointer db should error")
	}
}

func TestCheckerNilSafe(t *testing.T) {
	tdb := &TableDb{}
	if err := tdb.checkAllViaObj(nil); err == nil {
		t.Fatal("nil obj should error")
	}
	if err := tdb.checkAllViaObj(testCfg{}); err == nil {
		t.Fatal("non-pointer obj should error")
	}
	if err := tdb.Check(); err != nil {
		t.Fatalf("Check with nil iTdb should be nil, got %v", err)
	}
}

func createXlsx(t *testing.T, dir, name string) {
	t.Helper()
	file := xlsx.NewFile()
	sheet, err := file.AddSheet("chapter")
	if err != nil {
		t.Fatal(err)
	}
	rows := [][]string{
		{"##var", "id", "name"},
		{"##type", "int", "string"},
		{"##group", "", ""},
		{"##", "id", "name"},
		{"", "1", "alpha"},
		{"", "2", "beta"},
	}
	for _, r := range rows {
		row := sheet.AddRow()
		for _, v := range r {
			cell := row.AddCell()
			cell.SetValue(v)
		}
	}
	p := filepath.Join(dir, name)
	if err := file.Save(p); err != nil {
		t.Fatal(err)
	}
}

func TestReadXlsxSheet(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "chapter.xlsx")
	createXlsx(t, dir, "chapter.xlsx")
	file, err := xlsx.OpenFile(p)
	if err != nil {
		t.Fatal(err)
	}
	sheet := file.Sheet["chapter"]
	objs, err := ReadXlsxSheet(sheet, &testCfg{}, 0, 2, nil)
	if err != nil {
		t.Fatalf("ReadXlsxSheet: %v", err)
	}
	if len(objs) != 2 {
		t.Fatalf("len=%d want 2", len(objs))
	}
	c := objs[0].(*testCfg)
	if c.Id != 1 || c.Name != "alpha" {
		t.Fatalf("cfg=%+v", c)
	}
	if _, err := ReadXlsxSheet(nil, &testCfg{}, 0, 2, nil); err == nil {
		t.Fatal("nil sheet should error")
	}
	if _, err := ReadXlsxSheet(sheet, struct{}{}, 0, 2, nil); err == nil {
		t.Fatal("non pointer should error")
	}
}

type loadT struct {
	*TableDb
	Cfgs map[int]*testCfg
}

func TestLoadConcurrentExcel(t *testing.T) {
	gob.Register(testCfg{})
	dir := t.TempDir()
	excelDir := filepath.Join(dir, "excel")
	if err := os.MkdirAll(excelDir, 0o755); err != nil {
		t.Fatal(err)
	}
	createXlsx(t, excelDir, "chapter.xlsx")
	createXlsx(t, excelDir, "chapter2.xlsx")

	l := &loadT{
		TableDb: &TableDb{
			FileModTime: make(map[string]int64),
			FileInfos: []FileInfo{
				{FileName: "chapter.xlsx", SheetInfos: []SheetInfo{{SheetName: "chapter", Initer: MapLoader("Cfgs", "Id"), ObjPropType: testCfg{}}}},
				{FileName: "chapter2.xlsx", SheetInfos: []SheetInfo{{SheetName: "chapter", Initer: func(db iface.ITableDb, objs []any) error { return nil }, ObjPropType: testCfg{}}}},
			},
		},
	}
	l.Init(dir)
	if err := l.Load(l); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(l.Cfgs) != 2 {
		t.Fatalf("Cfgs=%v", l.Cfgs)
	}
	if _, err := os.Stat(filepath.Join(dir, "tdb.dat")); err != nil {
		t.Fatalf("tdb.dat not generated: %v", err)
	}
}

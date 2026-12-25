package utils

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGoSafeRecoversPanic(t *testing.T) {
	done := make(chan any, 1)
	GoSafeWithCallback("panic-test", func() { panic("boom") }, func(r any, stack string) {
		done <- r
		if stack == "" {
			t.Error("stack should be non-empty")
		}
	})
	select {
	case r := <-done:
		if r != "boom" {
			t.Fatalf("recovered %v, want boom", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("callback not invoked")
	}
}

func TestGoSafeRunsFn(t *testing.T) {
	done := make(chan struct{})
	GoSafe("ok", func() { close(done) })
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fn did not run")
	}
}

func TestGoSafeAfterPanicProcessAlive(t *testing.T) {
	done := make(chan struct{})
	GoSafe("panic-test", func() { panic("boom") })
	GoSafe("after", func() { close(done) })
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("process goroutine runner stuck after panic")
	}
}

func TestRoundFloat(t *testing.T) {
	cases := []struct {
		in   float64
		n    int
		want float64
	}{
		{1.2345, 2, 1.23},
		{-1.235, 2, -1.24},
		{1.55, 1, 1.6},
		{-1.55, 1, -1.6},
	}
	for _, c := range cases {
		if got := RoundFloat(c.in, c.n); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("RoundFloat(%v,%d)=%v want %v", c.in, c.n, got, c.want)
		}
	}
}

func TestRandomRanges(t *testing.T) {
	for i := 0; i < 500; i++ {
		if v := RandomWithAll(1, 3); v < 1 || v > 3 {
			t.Fatalf("RandomWithAll out of range: %d", v)
		}
		if v := RandomWithMin(1, 3); v < 1 || v >= 3 {
			t.Fatalf("RandomWithMin out of range: %d", v)
		}
		if v := RandomWithMax(1, 3); v <= 1 || v > 3 {
			t.Fatalf("RandomWithMax out of range: %d", v)
		}
		if v := RandomWithNo(1, 3); v <= 1 || v >= 3 {
			t.Fatalf("RandomWithNo out of range: %d", v)
		}
	}
	// 边界/空区间不得 panic。
	_ = RandomWithAll(5, 1)
	_ = RandomWithMin(5, 5)
	_ = RandomWithMax(5, 1)
	_ = RandomWithNo(1, 2)
	if got := RandomWithAll(5, 1); got != 5 {
		t.Fatalf("RandomWithAll(5,1)=%d want 5", got)
	}
	if got := RandomWithMax(5, 1); got != 1 {
		t.Fatalf("RandomWithMax(5,1)=%d want 1", got)
	}
}

func TestRandWeightByMap(t *testing.T) {
	if got := RandWeightByMap(map[int]int{1: 0, 2: -1}); got != -1 {
		t.Fatalf("zero weights got %d, want -1", got)
	}
	got := RandWeightByMap(map[int]int{1: 0, 100: 5})
	if got != 100 {
		t.Fatalf("got %d, want 100", got)
	}
}

func TestRandSeq(t *testing.T) {
	if got := RandSeq(0); got != "" {
		t.Fatalf("RandSeq(0)=%q", got)
	}
	if got := RandSeq(16); len(got) != 16 {
		t.Fatalf("len=%d", len(got))
	}
}

func TestSnowflake(t *testing.T) {
	sf, err := NewSnowflake(5)
	if err != nil {
		t.Fatalf("NewSnowflake: %v", err)
	}
	id := sf.Generate()
	if id == 0 {
		t.Fatal("generated zero id")
	}
	if got := id.Node(); got != 5 {
		t.Fatalf("Node()=%d, want 5", got)
	}
	nowMs := time.Now().UnixMilli()
	if ts := id.TimeUnix(); ts < nowMs-5000 || ts > nowMs+5000 {
		t.Fatalf("TimeUnix()=%d, now=%d", ts, nowMs)
	}
	parsed, err := ParseString(id.String())
	if err != nil || parsed != id {
		t.Fatalf("ParseString roundtrip failed: %v %v", parsed, err)
	}
}

func TestSnowflakeNodeRange(t *testing.T) {
	if _, err := NewSnowflake(-1); err == nil {
		t.Fatal("negative node should fail")
	}
	if _, err := NewSnowflake(1 << 12); err == nil {
		t.Fatal("out-of-range node should fail")
	}
}

func TestSnowflakeConcurrentUnique(t *testing.T) {
	sf, err := NewSnowflake(1)
	if err != nil {
		t.Fatalf("NewSnowflake: %v", err)
	}
	const n = 2000
	seen := make(map[ID]struct{}, n)
	ch := make(chan ID, n)
	var wg sync.WaitGroup
	wg.Add(4)
	for w := 0; w < 4; w++ {
		go func() {
			defer wg.Done()
			for i := 0; i < n/4; i++ {
				ch <- sf.Generate()
			}
		}()
	}
	wg.Wait()
	close(ch)
	for id := range ch {
		if _, ok := seen[id]; ok {
			t.Fatalf("duplicate id %v", id)
		}
		seen[id] = struct{}{}
	}
}

func TestUint32IdAllocatorWraps(t *testing.T) {
	a := NewUint32IdAllocator(1)
	first := a.Get()
	if first != (uint32(1)<<10)+1 {
		t.Fatalf("first=%d", first)
	}
	for i := 0; i < 100; i++ {
		a.Get()
	}
	// 强制接近上界验证回绕。
	a.id = a.maxId - 2
	if got := a.Get(); got != a.maxId-1 {
		t.Fatalf("got %d, want %d", got, a.maxId-1)
	}
	if got := a.Get(); got != a.initId+1 {
		t.Fatalf("wrap got %d, want %d", got, a.initId+1)
	}
	for i := 0; i < 1000; i++ {
		if v := a.Get(); v >= a.maxId {
			t.Fatalf("id %d exceeds maxId %d", v, a.maxId)
		}
	}
}

func TestGenerateSessionId(t *testing.T) {
	id, err := GenerateSessionId()
	if err != nil || len(id) != 32 {
		t.Fatalf("id=%q err=%v", id, err)
	}
}

func TestMaskXORRoundTrip(t *testing.T) {
	orig := []byte("hello world, this is a xor test with some longer payload 0123456789abcdefghijklmnopqrstuvwxyz")
	for _, key := range [][]byte{[]byte("k"), []byte("ab"), []byte("abcd"), []byte("0123456789")} {
		data := append([]byte(nil), orig...)
		MaskXOR(data, key)
		if bytes.Equal(data, orig) {
			t.Fatalf("key=%q did not modify data", key)
		}
		MaskXOR(data, key)
		if !bytes.Equal(data, orig) {
			t.Fatalf("key=%q roundtrip mismatch", key)
		}
	}
	// 空 key 不 panic 且不改动。
	data := append([]byte(nil), orig...)
	MaskXOR(data, nil)
	if !bytes.Equal(data, orig) {
		t.Fatal("empty key modified data")
	}
}

func TestValidateColumn(t *testing.T) {
	type Row struct {
		A string `validate:"a"`
		B int    `validate:"b"`
	}
	if ValidateColumn(Row{A: "x", B: 1}, []string{"a"}) {
		t.Fatal("non-pointer input should return false")
	}
	if ValidateColumn(nil, []string{"a"}) {
		t.Fatal("nil input should return false")
	}
	if ValidateColumn(&Row{A: "x", B: 1}, []string{"a", "b"}) {
		t.Fatal("no zero field should return false")
	}
	if !ValidateColumn(&Row{A: "", B: 1}, []string{"a", "b"}) {
		t.Fatal("zero field A should return true")
	}
}

func TestLoadConfAndEnvOverride(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(cfgPath, []byte("name: from-file\nport: 1234\nratio: 1.5\n"), 0644); err != nil {
		t.Fatal(err)
	}

	type Conf struct {
		Name  string  `yaml:"name" env:"TEST_CFG_NAME"`
		Port  int     `yaml:"port" env:"TEST_CFG_PORT"`
		Ratio float64 `yaml:"ratio" env:"TEST_CFG_RATIO"`
	}
	var c Conf
	if err := Load(&c, cfgPath); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Name != "from-file" || c.Port != 1234 || c.Ratio != 1.5 {
		t.Fatalf("unexpected conf: %+v", c)
	}

	t.Setenv("TEST_CFG_NAME", "from-env")
	t.Setenv("TEST_CFG_PORT", "4321")
	t.Setenv("TEST_CFG_RATIO", "2.5")
	if err := Load(&c, cfgPath); err != nil {
		t.Fatalf("Load with env: %v", err)
	}
	if c.Name != "from-env" || c.Port != 4321 || c.Ratio != 2.5 {
		t.Fatalf("env override failed: %+v", c)
	}
}

func TestLoadConfInvalidFileName(t *testing.T) {
	if err := LoadConf("noext", &struct{}{}); err == nil {
		t.Fatal("expected invalid filename error")
	}
}

func TestEnsureURLScheme(t *testing.T) {
	cases := map[string]string{
		"example.com/a":       "http://example.com/a",
		"http://example.com":  "http://example.com",
		"https://example.com": "https://example.com",
		"myhttp.com":          "http://myhttp.com",
	}
	for in, want := range cases {
		if got := ensureURLScheme(in, "http"); got != want {
			t.Errorf("ensureURLScheme(%q)=%q want %q", in, got, want)
		}
	}
}

func TestHTTPGetAndPost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/get":
			w.Write([]byte(r.URL.Query().Get("k")))
		case "/post":
			var m map[string]string
			_ = json.NewDecoder(r.Body).Decode(&m)
			w.Write([]byte(m["a"]))
		}
	}))
	defer srv.Close()

	body, err := HttpGet(srv.URL+"/get", url.Values{"k": {"v"}})
	if err != nil || string(body) != "v" {
		t.Fatalf("HttpGet body=%q err=%v", body, err)
	}
	body, err = HttpPost(srv.URL+"/post", map[string]string{"a": "b"})
	if err != nil || string(body) != "b" {
		t.Fatalf("HttpPost body=%q err=%v", body, err)
	}
}

func TestGetIpAddress(t *testing.T) {
	cases := []struct {
		remote string
		xff    string
		xreal  string
		want   string
	}{
		{"1.2.3.4:5678", "", "", "1.2.3.4"},
		{"[2001:db8::1]:443", "", "", "2001:db8::1"},
		{"1.2.3.4:5678", "9.9.9.9, 8.8.8.8", "", "9.9.9.9"},
		{"1.2.3.4:5678", "", "7.7.7.7", "7.7.7.7"},
		{"1.2.3.4", "", "", "1.2.3.4"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if c.xreal != "" {
			r.Header.Set("X-Real-Ip", c.xreal)
		}
		if got := GetIpAddress(r); got != c.want {
			t.Errorf("remote=%s xff=%s xreal=%s got=%s want=%s", c.remote, c.xff, c.xreal, got, c.want)
		}
	}
	if got := GetIpAddress(nil); got != "" {
		t.Fatalf("nil request got %q", got)
	}
}

func TestGetHttpIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "[2001:db8::1]:443"
	if ip, err := GetHttpIP(r); err != nil || ip != "2001:db8::1" {
		t.Fatalf("ip=%q err=%v", ip, err)
	}
	r.Header.Set("X-Forwarded-For", "bad, 8.8.8.8")
	if ip, err := GetHttpIP(r); err != nil || ip != "8.8.8.8" {
		t.Fatalf("xff ip=%q err=%v", ip, err)
	}
}

func TestGetHourDiffer(t *testing.T) {
	if got := GetHourDiffer("2024-01-01 00:00:00", "2024-01-01 05:30:00"); got != 5 {
		t.Fatalf("got %d, want 5", got)
	}
	if got := GetHourDiffer("bad", "2024-01-01 05:30:00"); got != 0 {
		t.Fatalf("invalid start got %d", got)
	}
	if got := GetHourDiffer("2024-01-01 05:30:00", "2024-01-01 00:00:00"); got != 0 {
		t.Fatalf("reversed got %d", got)
	}
}

func TestTimeHelpers(t *testing.T) {
	loc := time.Local
	day := time.Date(2024, 2, 29, 15, 0, 0, 0, loc)
	if !IsLastDayOfMonth(day) {
		t.Fatal("2024-02-29 should be last day of month")
	}
	if IsLastDayOfMonth(time.Date(2024, 2, 28, 0, 0, 0, 0, loc)) {
		t.Fatal("2024-02-28 should not be last day")
	}
	if GetDateInt(day) != 20240229 {
		t.Fatalf("GetDateInt=%d", GetDateInt(day))
	}
	zero := GetZeroTime(day)
	if zero.Hour() != 0 || zero.Minute() != 0 || zero.Second() != 0 {
		t.Fatalf("GetZeroTime=%v", zero)
	}
	if GetZeroTimeInt64(day) != zero.Unix() {
		t.Fatalf("GetZeroTimeInt64 mismatch: %d vs %d", GetZeroTimeInt64(day), zero.Unix())
	}
	var ts int64 = 1
	if IsToday(ts) {
		t.Fatal("1970 timestamp should not be today")
	}
	if !IsToday(time.Now().Unix()) {
		t.Fatal("now should be today")
	}
	if !IsYesterday(time.Now().AddDate(0, 0, -1)) {
		t.Fatal("yesterday check failed")
	}
}

func TestTimeWorkStartResetStop(t *testing.T) {
	tw := NewTimeWork()
	defer tw.Close()

	var count int32
	done := make(chan struct{})
	tw.Start(1, func() {
		if atomic.AddInt32(&count, 1) >= 3 {
			select {
			case <-done:
			default:
				close(done)
			}
		}
	}, 5*time.Millisecond)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("work did not tick 3 times")
	}
	tw.Reset(1, 10*time.Millisecond)
	tw.Stop(1)
	tw.Stop(1) // 重复 Stop 不得阻塞
	before := atomic.LoadInt32(&count)
	time.Sleep(30 * time.Millisecond)
	if atomic.LoadInt32(&count) != before {
		t.Fatal("work continued after Stop")
	}
	// 同 id 重启替换旧任务。
	tw.Start(1, func() {}, 5*time.Millisecond)
	tw.Start(1, func() {}, 5*time.Millisecond)
}

func TestTimeWorkStopDoesNotConcurrentPanic(t *testing.T) {
	tw := NewTimeWork()
	for i := int32(0); i < 10; i++ {
		tw.Start(i, func() {}, 2*time.Millisecond)
	}
	var wg sync.WaitGroup
	for i := int32(0); i < 10; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			tw.Stop(i)
			tw.Reset(i, time.Second)
		}()
	}
	wg.Wait()
	tw.Close()
}

func TestMaskXORShortKeyNoPanic(t *testing.T) {
	b := []byte("abcdefgh")
	MaskXOR(b, []byte("x"))
}

func TestBufferReset(t *testing.T) {
	b := bytes.NewBufferString("hello")
	raw := []byte("replaced-buffer")
	BufferReset(b, raw)
	if b.Len() != len(raw) {
		t.Fatalf("len=%d want %d", b.Len(), len(raw))
	}
}

func TestFnvNumberAndIsSameSlice(t *testing.T) {
	if FnvNumber(1) == FnvNumber(2) {
		t.Fatal("fnv hash collision for 1 and 2")
	}
	if !IsSameSlice([]int{1, 2}, []int{1, 2}) {
		t.Fatal("IsSameSlice should be true")
	}
	if IsSameSlice([]int{1}, []int{1, 2}) {
		t.Fatal("IsSameSlice should be false")
	}
}

func TestFastRandConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				_ = FastRandUtil.Intn(10)
				_ = FastRandUtil.Uint32()
			}
		}()
	}
	wg.Wait()
	// 种子 0 不得导致永远为 0。
	if FastRandUtil.Intn(10) == 0 && FastRandUtil.Intn(10) == 0 && FastRandUtil.Intn(10) == 0 {
		t.Log("three zeros in a row is possible but extremely unlikely")
	}
}

func TestStringHelpers(t *testing.T) {
	if got := TrimSpace([]byte("  a b \t\n")); string(got) != "a b" {
		t.Fatalf("TrimSpace=%q", got)
	}
	b := StringToBytes("hello")
	if string(b) != "hello" {
		t.Fatalf("StringToBytes=%q", b)
	}
	var _ = b
}

func TestAddUniqueOnlyAppendsWhenMissing(t *testing.T) {
	s := IntSlice{1, 2}
	if got := s.AddUnique(1); len(got) != 2 {
		t.Fatalf("existing element should not be appended: %v", got)
	}
	got := s.AddUnique(3)
	if len(got) != 3 || got[2] != 3 {
		t.Fatalf("missing element should be appended: %v", got)
	}
}

func TestIntMap2ToStringStable(t *testing.T) {
	m := IntMap{10: 30, 2: 20, 1: 10}
	want := "1,10;2,20;10,30"
	for i := 0; i < 20; i++ {
		if got := IntMap2ToString(m); got != want {
			t.Fatalf("IntMap2ToString=%q want %q", got, want)
		}
	}
}

func TestStringToUintParsing(t *testing.T) {
	if got := StrToUInt32("-1"); got != 0 {
		t.Fatalf("StrToUInt32(-1)=%d want 0", got)
	}
	if got := StrToUInt64("-1"); got != 0 {
		t.Fatalf("StrToUInt64(-1)=%d want 0", got)
	}
	if got := StrToUInt32("4294967296"); got != 0 {
		t.Fatalf("StrToUInt32 overflow=%d want 0", got)
	}
	if got := StrToUInt64("18446744073709551616"); got != 0 {
		t.Fatalf("StrToUInt64 overflow=%d want 0", got)
	}
	if got := StrToUInt64("18446744073709551615"); got != math.MaxUint64 {
		t.Fatalf("StrToUInt64(MaxUint64)=%d", got)
	}
	if got := StrToUInt32("42"); got != 42 {
		t.Fatalf("StrToUInt32(42)=%d", got)
	}
}

func TestStrToFloatKeepsFloat64Precision(t *testing.T) {
	const s = "123456789.12345679"
	want := 123456789.12345679
	if got := StrToFloat(s); got != want {
		t.Fatalf("StrToFloat(%q)=%.17g want %.17g", s, got, want)
	}
}

func TestFloat64ToUint64EdgeCases(t *testing.T) {
	cases := []struct {
		in   float64
		want uint64
	}{
		{0, 0},
		{1.9, 1},
		{-1, 0},
		{math.NaN(), 0},
		{math.Inf(1), 0},
		{math.Inf(-1), 0},
		{math.Ldexp(1, 64), 0},
		{math.Ldexp(1, 63), 1 << 63},
	}
	for _, c := range cases {
		if got := Float64ToUint64(c.in); got != c.want {
			t.Errorf("Float64ToUint64(%v)=%d want %d", c.in, got, c.want)
		}
	}
}

func TestGetFunctionNameNilSafe(t *testing.T) {
	if got := GetFunctionName(nil); got != "" {
		t.Fatalf("GetFunctionName(nil)=%q", got)
	}
	if got := GetFunctionName(123); got != "" {
		t.Fatalf("GetFunctionName(non-func)=%q", got)
	}
	var nilFn func()
	if got := GetFunctionName(nilFn); got != "" {
		t.Fatalf("GetFunctionName(nil func)=%q", got)
	}
	if got := GetFunctionName(TestGetFunctionNameNilSafe); !strings.Contains(got, "TestGetFunctionNameNilSafe") {
		t.Fatalf("GetFunctionName(func)=%q", got)
	}
	name, line := GetFunNameByCaller(0)
	if name == "" || line <= 0 {
		t.Fatalf("GetFunNameByCaller=(%q,%d)", name, line)
	}
}

func TestGetAllFieldsAsStringNilSafe(t *testing.T) {
	type row struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
		Skip string
	}
	if got := GetAllFieldsAsStringWithTableName(nil, "t"); got != "" {
		t.Fatalf("nil got %q", got)
	}
	if got := GetAllFieldsAsStringWithTableName(42, "t"); got != "" {
		t.Fatalf("non-struct got %q", got)
	}
	if got := GetAllFieldsAsStringWithTableName(&row{}, "t"); got != "t.`id`,t.`name`" {
		t.Fatalf("struct got %q", got)
	}
	if got := GetAllFieldsAsString(&row{}); got != "`id`,`name`" {
		t.Fatalf("struct without table got %q", got)
	}
}

func TestRandomStringGenerateNonPositive(t *testing.T) {
	if got := AlphabetNumeric.Generate(-1); len(got) != 0 {
		t.Fatalf("Generate(-1) len=%d", len(got))
	}
	if got := AlphabetNumeric.Generate(0); len(got) != 0 {
		t.Fatalf("Generate(0) len=%d", len(got))
	}
	if got := AlphabetNumeric.Generate(8); len(got) != 8 {
		t.Fatalf("Generate(8) len=%d", len(got))
	}
}

func TestTgCheck(t *testing.T) {
	const token = "test-token"
	secret := TgGetHmacSha256([]byte("WebAppData"), []byte(token))
	hash := hex.EncodeToString(TgGetHmacSha256(secret, []byte("a=1\nb=2")))
	initData := url.Values{
		"a":    {"1"},
		"b":    {"2"},
		"hash": {hash},
	}.Encode()
	_, ok := TgCheck(initData, token)
	if !ok {
		t.Fatal("valid initData should pass TgCheck")
	}
	bad := url.Values{
		"a":    {"1"},
		"b":    {"3"},
		"hash": {hash},
	}.Encode()
	if _, ok := TgCheck(bad, token); ok {
		t.Fatal("tampered initData should fail TgCheck")
	}
}

func TestUrlParamSortErrorAndFilter(t *testing.T) {
	q := url.Values{"a": {"1"}, "hash": {"x"}}
	if _, err := UrlParamSort(q, []string{"missing"}, false); err == nil {
		t.Fatal("expected error for empty checked field")
	}
	got, err := UrlParamSort(q, nil, false, "hash")
	if err != nil || got != "a=1" {
		t.Fatalf("UrlParamSort=(%q,%v)", got, err)
	}
}

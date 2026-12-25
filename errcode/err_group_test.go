package errcode

import (
	"sync"
	"testing"

	"github.com/v587-zyf/gc/enums"
)

func TestErrorFallbackWhenLanguageMissing(t *testing.T) {
	old := currentLanguage()
	defer SetLanguage(old)

	code := CreateErrCode(9001, NewCodeLang("only-english", enums.LANG_EN))
	SetLanguage(enums.LANG_CN)
	if got := code.Error(); got != "only-english" {
		t.Fatalf("Error() = %q, want fallback to english", got)
	}

	SetLanguage(enums.LANG_EN)
	if got := code.Error(); got != "only-english" {
		t.Fatalf("Error() = %q, want english", got)
	}
}

func TestErrorUnknownCode(t *testing.T) {
	if got := ErrCode(999999).Error(); got == "" {
		t.Fatal("unknown code should still return non-empty description")
	}
}

func TestSetLanguageConcurrentWithError(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			SetLanguage(enums.LANG_CN)
			SetLanguage(enums.LANG_EN)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = ERR_PARAM.Error()
		}
	}()
	wg.Wait()
}

func TestCreateErrCodeDuplicatePanics(t *testing.T) {
	CreateErrCode(9002, NewCodeLang("a", enums.LANG_EN))
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate CreateErrCode should panic")
		}
	}()
	CreateErrCode(9002, NewCodeLang("b", enums.LANG_EN))
}

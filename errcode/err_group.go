package errcode

import (
	"fmt"
	"sync"

	"github.com/v587-zyf/gc/enums"
)

var (
	errMu       sync.RWMutex
	language    = enums.DEFAULT_LANGUAGE
	defaultErrs = make(ErrGroup)
)

type ErrCode int32
type ErrGroup map[ErrCode]map[enums.LANGUAGE]string

func SetLanguage(lang enums.LANGUAGE) {
	errMu.Lock()
	language = lang
	errMu.Unlock()
}

func currentLanguage() enums.LANGUAGE {
	errMu.RLock()
	defer errMu.RUnlock()
	return language
}

type CodeLang struct {
	desc string
	lang enums.LANGUAGE
}

func NewCodeLang(desc string, lang enums.LANGUAGE) CodeLang {
	return CodeLang{
		desc: desc,
		lang: lang,
	}
}

func CreateErrCode(code int32, args ...CodeLang) ErrCode {
	if len(args) <= 0 {
		panic("create err code must have at least one language")
	}

	errMu.Lock()
	defer errMu.Unlock()

	errCode := ErrCode(code)
	msgs, ok := defaultErrs[errCode]
	if !ok {
		msgs = make(map[enums.LANGUAGE]string)
		defaultErrs[errCode] = msgs
	}

	for _, arg := range args {
		if _, ok := msgs[arg.lang]; ok {
			msg := fmt.Sprintf("duplicate create err code, code:%d msg:%s lang:%s", code, arg.desc, arg.lang)
			panic(msg)
		}
		msgs[arg.lang] = arg.desc
	}

	return errCode
}

// Error 返回当前语言描述；当前语言缺失时回退到英文，再退化到任意已有语言。
func (code ErrCode) Error() string {
	errMu.RLock()
	defer errMu.RUnlock()

	msgs, ok := defaultErrs[code]
	if !ok {
		return fmt.Sprintf("UNKNOW_ERR_CODE[%d]", code)
	}
	if v, ok := msgs[language]; ok {
		return v
	}
	if v, ok := msgs[enums.LANG_EN]; ok {
		return v
	}
	for _, v := range msgs {
		return v
	}
	return fmt.Sprintf("UNKNOW_ERR_CODE[%d]", code)
}

func (code ErrCode) Int() int {
	return int(code)
}
func (code ErrCode) Int32() int32 {
	return int32(code)
}
func (code ErrCode) UInt32() uint32 {
	return uint32(code)
}

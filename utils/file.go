package utils

import (
	"encoding/json"
	"os"
)

// WriteFile 将字节写入文件（覆盖）。
func WriteFile(data []byte, file string) error {
	ofile, oerr := os.OpenFile(file, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if oerr != nil {
		return oerr
	}
	defer ofile.Close()

	_, werr := ofile.Write(data)
	return werr
}

// AppendFile 将字节追加写入文件。
func AppendFile(data []byte, file string) error {
	ofile, oerr := os.OpenFile(file, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if oerr != nil {
		return oerr
	}
	defer ofile.Close()

	_, werr := ofile.Write(data)
	return werr
}

// WriteJSONFile 将结构序列化为 JSON 写入文件（覆盖）。
func WriteJSONFile(v interface{}, file string) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}

	ofile, oerr := os.OpenFile(file, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if oerr != nil {
		return oerr
	}
	defer ofile.Close()

	_, werr := ofile.Write(body)
	return werr
}

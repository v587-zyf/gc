package utils

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/v587-zyf/gc/log"
	"go.uber.org/zap"
)

// ensureURLScheme 补齐缺失的 scheme；已带合法 scheme 的原样返回。
func ensureURLScheme(raw, defaultScheme string) string {
	if strings.Contains(raw, "://") {
		return raw
	}
	return defaultScheme + "://" + raw
}

func HttpPost(urls string, params map[string]string) ([]byte, error) {
	urls = ensureURLScheme(urls, "http")

	values, err := json.Marshal(params)
	if err != nil {
		log.Error("json marshal err", zap.Error(err))
		return nil, err
	}
	resp, err := http.Post(urls,
		"application/json",
		strings.NewReader(string(values)))
	if err != nil {
		log.Error("post err", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("read body err", zap.Error(err))
		return nil, err
	}

	return body, nil
}

func HttpGet(urls string, params url.Values) ([]byte, error) {
	urls = ensureURLScheme(urls, "http")

	parseURL, err := url.Parse(urls)
	if err != nil {
		log.Error("url parse err", zap.Error(err))
		return nil, err
	}
	if params != nil {
		parseURL.RawQuery = params.Encode()
	}

	resp, err := http.Get(parseURL.String())
	if err != nil {
		log.Error("get err", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("read body err", zap.Error(err))
		return nil, err
	}

	return body, nil
}

// PostForm 以 form 表单提交 http post。
func PostForm(urls string, data url.Values) ([]byte, error) {
	urls = ensureURLScheme(urls, "http")

	resp, err := http.PostForm(urls, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return content, nil
}

func PostJson(urls string, data []byte) ([]byte, error) {
	urls = ensureURLScheme(urls, "https")

	var client = http.DefaultClient

	req, err := http.NewRequest("POST", urls, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

func PostJsonDiyClient(urls string, data []byte, caAddr string) ([]byte, error) {
	urls = ensureURLScheme(urls, "https")

	tlsConfig := &tls.Config{}
	if caAddr != "" {
		caCert, err := os.ReadFile(caAddr)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(caCert) {
			return nil, &x509.UnknownAuthorityError{}
		}
		tlsConfig.RootCAs = pool
	} else {
		// 未提供 CA 时保持原行为：跳过服务端证书校验。
		tlsConfig.InsecureSkipVerify = true
	}

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
		},
	}

	req, err := http.NewRequest("POST", urls, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	return body, nil
}

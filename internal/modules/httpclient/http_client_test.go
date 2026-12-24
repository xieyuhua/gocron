package httpclient

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPClientRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/get":
			w.Write([]byte("get-ok"))
		case "/postjson":
			if r.Method != http.MethodPost {
				t.Errorf("期望POST, 实际%s", r.Method)
			}
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				t.Errorf("Content-Type错误: %s", r.Header.Get("Content-Type"))
			}
			w.Write([]byte("json-ok"))
		case "/postparams":
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
				t.Errorf("Content-Type错误: %s", r.Header.Get("Content-Type"))
			}
			w.Write([]byte("params-ok"))
		case "/error":
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("server-error"))
		}
	}))
	defer server.Close()

	if resp := Get(server.URL+"/get", 5); resp.StatusCode != 200 || resp.Body != "get-ok" {
		t.Fatalf("GET请求结果错误: %+v", resp)
	}
	if resp := PostJson(server.URL+"/postjson", `{"a":1}`, 5); resp.StatusCode != 200 || resp.Body != "json-ok" {
		t.Fatalf("PostJson请求结果错误: %+v", resp)
	}
	if resp := PostParams(server.URL+"/postparams", "a=1&b=2", 5); resp.StatusCode != 200 || resp.Body != "params-ok" {
		t.Fatalf("PostParams请求结果错误: %+v", resp)
	}
	if resp := Get(server.URL+"/error", 5); resp.StatusCode != 500 || resp.Body != "server-error" {
		t.Fatalf("非200响应结果错误: %+v", resp)
	}
}

func TestHTTPClientInvalidRequest(t *testing.T) {
	resp := Get("://bad-url", 5)
	if resp.StatusCode != 0 || !strings.Contains(resp.Body, "创建HTTP请求错误") {
		t.Fatalf("非法URL应返回创建请求错误: %+v", resp)
	}
}

func TestHTTPClientResponseLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chunk := make([]byte, 1024*1024)
		for i := 0; i < maxResponseBodySize/(1024*1024)+2; i++ {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer server.Close()

	resp := Get(server.URL, 30)
	if !strings.Contains(resp.Body, "超过最大限制") {
		t.Fatalf("超大响应体应被限制: len=%d, body=%q", len(resp.Body), resp.Body)
	}
}

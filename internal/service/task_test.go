package service

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ouqiang/gocron/internal/models"
)

type panicHandler struct{}

func (panicHandler) Run(models.Task, int64) (string, error) {
	panic("boom")
}

func TestExecJobRecover(t *testing.T) {
	result := execJob(panicHandler{}, models.Task{Id: 1}, 1)
	if result.Err == nil {
		t.Fatalf("handler panic 应返回错误结果")
	}
	if result.Result == "" {
		t.Fatalf("handler panic 应返回错误信息")
	}
}

func TestHTTPHandlerPostParams(t *testing.T) {
	var (
		method      string
		path        string
		body        string
		contentType string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		path = r.URL.Path
		contentType = r.Header.Get("Content-Type")
		bodyBytes, _ := ioutil.ReadAll(r.Body)
		body = string(bodyBytes)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	taskModel := models.Task{
		Id:         1,
		HttpMethod: models.TaskHttpMethodPost,
		Command:    server.URL + "/hook?a=1?b=2",
		Timeout:    5,
	}
	output, err := (&HTTPHandler{}).Run(taskModel, 1)
	if err != nil {
		t.Fatalf("POST任务执行失败: %s", err)
	}
	if output != "ok" {
		t.Fatalf("返回结果错误: %q", output)
	}
	if method != http.MethodPost || path != "/hook" || body != "a=1?b=2" {
		t.Fatalf("请求拆分错误: method=%s path=%s body=%s", method, path, body)
	}
	if contentType != "application/x-www-form-urlencoded" {
		t.Fatalf("Content-Type错误: %s", contentType)
	}
}

func TestRunUnsupportedProtocol(t *testing.T) {
	// 不支持的任务协议不应 panic
	ServiceTask.Run(models.Task{Id: 1, Protocol: 0})
}

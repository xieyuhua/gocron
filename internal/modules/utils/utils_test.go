package utils

import (
	"runtime"
	"testing"
	"time"

	"golang.org/x/net/context"
)

func TestRandString(t *testing.T) {
	str := RandString(32)
	if len(str) != 32 {
		t.Fatalf("长度不匹配,目标长度32, 实际%d-%s", len(str), str)
	}
}

func TestMd5(t *testing.T) {
	str := Md5("123456")
	if len(str) != 32 {
		t.Fatalf("长度不匹配,目标长度32, 实际%d-%s", len(str), str)
	}
}

func TestRandNumber(t *testing.T) {
	num := RandNumber(10000)
	if num < 0 || num >= 10000 {
		t.Fatalf("随机数不在有效范围内-%d", num)
	}
	if RandNumber(0) != 0 || RandNumber(-1) != 0 {
		t.Fatalf("非正上限应返回0")
	}
}

func TestExecShellCanceled(t *testing.T) {
	command := "sleep 5"
	if runtime.GOOS == "windows" {
		command = "ping -n 6 127.0.0.1 > nul"
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	if _, err := ExecShell(ctx, command); err == nil {
		t.Fatalf("已取消的context应返回错误")
	}
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Fatalf("取消命令超时未及时结束: %s", elapsed)
	}
}

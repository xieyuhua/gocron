package utils

import (
	"strings"
	"testing"
)

func TestRandStringCharset(t *testing.T) {
	const length = 64
	str := RandString(length)
	if len(str) != length {
		t.Fatalf("长度不匹配, 目标长度%d, 实际%d", length, len(str))
	}
	sources := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for i := 0; i < len(str); i++ {
		if !strings.ContainsRune(sources, rune(str[i])) {
			t.Fatalf("包含非法字符: %q", str[i])
		}
	}
	if RandString(0) != "" {
		t.Fatalf("长度为0应返回空字符串")
	}
}

func TestValidateHTTPURL(t *testing.T) {
	cases := []struct {
		url   string
		valid bool
	}{
		{"", true},
		{"http://example.com/hook", true},
		{"https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=abc", true},
		{"ftp://example.com/hook", false},
		{"example.com/hook", false},
		{"http://", false},
		{"http://example.com/" + strings.Repeat("a", 2048), false},
		{" javascript:alert(1)", false},
	}
	for _, c := range cases {
		err := ValidateHTTPURL(c.url)
		if (err == nil) != c.valid {
			t.Errorf("ValidateHTTPURL(%q) err=%v, want valid=%v", c.url, err, c.valid)
		}
	}
}

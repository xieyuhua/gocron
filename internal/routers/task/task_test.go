package task

import (
	"reflect"
	"testing"
)

func TestParseHostIds(t *testing.T) {
	ids, err := parseHostIds(" 1, 2 ,2,3 ")
	if err != nil {
		t.Fatalf("解析有效主机ID失败: %s", err)
	}
	if !reflect.DeepEqual(ids, []int{1, 2, 3}) {
		t.Fatalf("主机ID解析结果错误: %v", ids)
	}

	invalid := []string{"", " , ", "0", "-1", "32768", "abc", "1,abc", "1;2"}
	for _, input := range invalid {
		if _, err := parseHostIds(input); err == nil {
			t.Errorf("parseHostIds(%q) 应返回错误", input)
		}
	}
}

func TestNormalizeTaskIds(t *testing.T) {
	got, err := normalizeTaskIds(" 2, 1,2, 03 ")
	if err != nil {
		t.Fatalf("规范有效任务ID失败: %s", err)
	}
	if got != "2,1,3" {
		t.Fatalf("任务ID规范化结果错误: %q", got)
	}

	empty, err := normalizeTaskIds("  ")
	if err != nil || empty != "" {
		t.Fatalf("空任务ID应返回空字符串: %q, %v", empty, err)
	}

	invalid := []string{"-1", "0", "abc", "1,abc", "1.5"}
	for _, input := range invalid {
		if _, err := normalizeTaskIds(input); err == nil {
			t.Errorf("normalizeTaskIds(%q) 应返回错误", input)
		}
	}
}

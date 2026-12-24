package notify

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateBytes(t *testing.T) {
	cases := []struct {
		input    string
		maxBytes int
		want     string
	}{
		{"", 10, ""},
		{"hello", 0, ""},
		{"hello", 10, "hello"},
		{"hello", 5, "hello"},
		{"hello", 4, "hell"},
		{"你好世界", 5, "你"},
		{"abc你好", 5, "abc"},
		{"abc你好", 3, "abc"},
		{"你好", 2, ""},
		{"你好", 3, "你"},
		{"你好", 6, "你好"},
	}
	for _, c := range cases {
		got := truncateBytes(c.input, c.maxBytes)
		if got != c.want {
			t.Errorf("truncateBytes(%q, %d) = %q, want %q", c.input, c.maxBytes, got, c.want)
		}
		if len(got) > c.maxBytes && c.maxBytes >= 0 {
			t.Errorf("truncateBytes(%q, %d) 输出长度超限: %d", c.input, c.maxBytes, len(got))
		}
		if !utf8.ValidString(got) {
			t.Errorf("truncateBytes(%q, %d) 输出不是合法UTF-8: %q", c.input, c.maxBytes, got)
		}
	}
}

func TestMessageHelpers(t *testing.T) {
	msg := Message{
		"name": "task-a",
		"id":   1,
	}
	if msg.String("name") != "task-a" {
		t.Fatalf("String 获取字符串字段错误")
	}
	if msg.String("id") != "1" {
		t.Fatalf("String 获取非字符串字段错误: %q", msg.String("id"))
	}
	if msg.String("missing") != "" || msg.String("nil") != "" {
		t.Fatalf("String 获取缺失字段应返回空字符串")
	}
	clone := msg.Clone()
	clone["name"] = "changed"
	if msg.String("name") != "task-a" {
		t.Fatalf("Clone 修改后影响了原消息")
	}

	if v, ok := int8Value(Message{"task_type": int8(4)}, "task_type"); !ok || v != 4 {
		t.Fatalf("int8Value int8 解析失败")
	}
	if v, ok := int8Value(Message{"task_type": 4}, "task_type"); !ok || v != 4 {
		t.Fatalf("int8Value int 解析失败")
	}
	if _, ok := int8Value(Message{"task_type": "4"}, "task_type"); ok {
		t.Fatalf("int8Value 非数字类型不应解析成功")
	}
	if _, ok := int8Value(Message{"task_type": 300}, "task_type"); ok {
		t.Fatalf("int8Value 越界不应解析成功")
	}
}

func TestParseNotifyTemplate(t *testing.T) {
	msg := Message{
		"task_id": 10,
		"name":    "test-task",
		"status":  "成功",
		"output":  "ok",
		"remark":  "note",
	}
	tmpl := `{{.TaskId}}-{{.TaskName}}-{{.Status}}-{{.Result}}-{{.Remark}}`
	if got := parseNotifyTemplate(tmpl, msg); got != "10-test-task-成功-ok-note" {
		t.Fatalf("模板渲染结果错误: %q", got)
	}
	if got := parseNotifyTemplate("", msg); !strings.Contains(got, "test-task") || !strings.Contains(got, "ok") {
		t.Fatalf("空模板应使用默认内容: %q", got)
	}
	if got := parseNotifyTemplate("{{.TaskName", msg); !strings.Contains(got, "解析通知模板失败") {
		t.Fatalf("非法模板应返回解析失败: %q", got)
	}
	if got := parseNotifyTemplate("{{.TaskName.Nope}}", msg); !strings.Contains(got, "渲染通知模板失败") {
		t.Fatalf("渲染失败应返回错误信息: %q", got)
	}
}

func TestSlackFormat(t *testing.T) {
	content := "hello \"world\"\n&<>"
	channel := `we"ird`
	body, err := (&Slack{}).format(content, channel)
	if err != nil {
		t.Fatalf("format 发生错误: %s", err)
	}
	var parsed map[string]string
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatalf("format 输出不是合法JSON: %s, body=%s", err, body)
	}
	if parsed["channel"] != channel {
		t.Fatalf("channel 不一致: %q != %q", parsed["channel"], channel)
	}
	if parsed["username"] != "gocron" {
		t.Fatalf("username 不一致: %q", parsed["username"])
	}
	wantText := "hello \"world\"\n&amp;&lt;&gt;"
	if parsed["text"] != wantText {
		t.Fatalf("text 不一致: %q != %q", parsed["text"], wantText)
	}
}

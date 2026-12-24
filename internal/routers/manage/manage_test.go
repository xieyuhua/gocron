package manage

import "testing"

func TestValidateTemplate(t *testing.T) {
	if err := validateTemplate(""); err == nil {
		t.Fatalf("空模板应校验失败")
	}
	if err := validateTemplate("   "); err == nil {
		t.Fatalf("空白模板应校验失败")
	}
	if err := validateTemplate("{{.TaskName}}"); err != nil {
		t.Fatalf("正常模板应校验通过: %s", err)
	}
	longTemplate := make([]byte, maxSettingValueLength+1)
	for i := range longTemplate {
		longTemplate[i] = 'a'
	}
	if err := validateTemplate(string(longTemplate)); err == nil {
		t.Fatalf("超长模板应校验失败")
	}
}

func TestValidateNotifyConfig(t *testing.T) {
	if err := validateNotifyConfig("", "{{.TaskName}}"); err != nil {
		t.Fatalf("空URL允许保存: %s", err)
	}
	if err := validateNotifyConfig("https://example.com/hook", "{{.TaskName}}"); err != nil {
		t.Fatalf("合法配置应校验通过: %s", err)
	}
	if err := validateNotifyConfig("ftp://example.com/hook", "{{.TaskName}}"); err == nil {
		t.Fatalf("非HTTP URL应校验失败")
	}
	if err := validateNotifyConfig("https://example.com/hook", ""); err == nil {
		t.Fatalf("空模板应校验失败")
	}
}

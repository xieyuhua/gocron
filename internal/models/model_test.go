package models

import "testing"

func TestParsePageAndPageSize(t *testing.T) {
	model := BaseModel{}
	model.parsePageAndPageSize(CommonMap{"Page": 0, "PageSize": 0})
	if model.Page != Page || model.PageSize != MaxPageSize {
		t.Fatalf("默认分页参数错误: %+v", model)
	}

	model = BaseModel{}
	model.parsePageAndPageSize(CommonMap{"Page": 2, "PageSize": MaxPageSize + 1})
	if model.Page != 2 || model.PageSize != MaxPageSize {
		t.Fatalf("分页大小未限制上限: %+v", model)
	}

	model = BaseModel{}
	model.parsePageAndPageSize(CommonMap{"Page": "1", "PageSize": "20"})
	if model.Page != Page || model.PageSize != MaxPageSize {
		t.Fatalf("非法类型不应panic并使用默认值: %+v", model)
	}
}

func TestNormalizeTaskLogTable(t *testing.T) {
	oldPrefix := TablePrefix
	TablePrefix = "gc_"
	defer func() { TablePrefix = oldPrefix }()

	valid := map[string]string{
		"":                   "gc_task_log",
		"task_log":           "gc_task_log",
		"gc_task_log":        "gc_task_log",
		" gc_task_log ":      "gc_task_log",
		"gc_task_log_202601": "gc_task_log_202601",
	}
	for input, want := range valid {
		got, err := NormalizeTaskLogTable(input)
		if err != nil || got != want {
			t.Errorf("NormalizeTaskLogTable(%q) = (%q, %v), want (%q, nil)", input, got, err, want)
		}
	}

	invalid := []string{
		"user",
		"gc_task_log_",
		"gc_task_log_2026",
		"gc_task_log_2026011",
		"gc_task_log_20260a",
		"gc_task_log_202601; drop table gc_user",
		"gc_task_log_2026 01",
		"task_log_202601",
	}
	for _, input := range invalid {
		if _, err := NormalizeTaskLogTable(input); err == nil {
			t.Errorf("NormalizeTaskLogTable(%q) 应返回错误", input)
		}
	}
}

package task

import "testing"

func TestEventKeyIsStableAndUnambiguous(t *testing.T) {
	first := eventKeyOf("task.schedule", "task-1", "executor", "", "user-1", 30, int64(1767225600), []string{"email", "in_app"})
	second := eventKeyOf("task.schedule", "task-1", "executor", "", "user-1", 30, int64(1767225600), []string{"email", "in_app"})
	if first != second {
		t.Fatalf("同一输入 key 不稳定: %s != %s", first, second)
	}
	if first == eventKeyOf("task.schedule", "task-1executor", "", "", "user-1", 30, int64(1767225600), []string{"email", "in_app"}) {
		t.Fatal("不同字段边界生成了相同 key")
	}
	if first != eventKeyOf("task.schedule", "task-1", "executor", "", "user-1", 30, int64(1767225600), []string{"in_app", "email"}) {
		t.Fatal("channels 顺序不应影响 key:[]string 必须在 eventKeyOf 内部排序")
	}
}

func TestEventKeyNormalizesStringSlices(t *testing.T) {
	base := eventKeyOf("task.schedule", "task-1", []string{"email", "in_app"})
	reordered := eventKeyOf("task.schedule", "task-1", []string{"in_app", "email"})
	if base != reordered {
		t.Fatalf("[]string 顺序不应影响 key: %s != %s", base, reordered)
	}
	deduplicated := eventKeyOf("task.schedule", "task-1", []string{"in_app", "email", "in_app"})
	if base != deduplicated {
		t.Fatalf("[]string 重复项不应影响 key: %s != %s", base, deduplicated)
	}
}

func TestEventKeyPanicsOnUnknownTypes(t *testing.T) {
	type unknownShape struct{ Value int }

	defer func() {
		if recover() == nil {
			t.Fatal("未知类型应直接 panic,不能静默降级")
		}
	}()
	eventKeyOf("task.unknown", unknownShape{Value: 1})
}

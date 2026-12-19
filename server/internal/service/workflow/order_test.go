package workflow

import "testing"

func TestSameStatusValuesRequiresSameOrder(t *testing.T) {
	left := []Status{{Value: "open"}, {Value: "done"}}
	if sameStatusValues(left, []Status{{Value: "open"}, {Value: "done"}}) != true {
		t.Fatal("同顺序状态应一致")
	}
	if sameStatusValues(left, []Status{{Value: "done"}, {Value: "open"}}) {
		t.Fatal("重排状态顺序应被拒绝")
	}
}

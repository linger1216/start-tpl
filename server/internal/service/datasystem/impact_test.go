package datasystem

import "testing"

func TestValidateDeleteOptions(t *testing.T) {
	admin := Actor{ID: "admin", Admin: true}
	user := Actor{ID: "user"}
	if err := validateDeleteOptions(user, DeleteOptions{}); err != nil {
		t.Fatalf("普通删除不应报错: %v", err)
	}
	if err := validateDeleteOptions(user, DeleteOptions{Force: true, Choice: DeleteChoiceCascade}); err == nil {
		t.Fatal("非管理员强制删除应失败")
	}
	if err := validateDeleteOptions(admin, DeleteOptions{Force: true}); err == nil {
		t.Fatal("强制删除未选方式应失败")
	}
	if err := validateDeleteOptions(admin, DeleteOptions{Force: true, Choice: DeleteChoiceCascade}); err != nil {
		t.Fatalf("管理员级联删除应通过: %v", err)
	}
	if !canCascadeDelete(DeleteOptions{Force: true, Choice: DeleteChoiceCascade}) {
		t.Fatal("cascade 应识别为级联")
	}
}

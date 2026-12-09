package datasystem

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
)

func TestSubjectWritesRollBackTogether(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	actor := Actor{ID: ids.New()}
	typeCode := "tx-" + ids.New()
	subjectType, err := SaveSubjectType(ctx, actor, "", typeCode, "事务测试", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = dao.DataSubjectType.Ctx(context.Background()).Where("id", subjectType.ID).Unscoped().Delete()
	})
	input := Subject{SubjectName: "档案导入事务测试", SubjectType: typeCode, Status: 1,
		Attrs: map[string]Attribute{"门牌号": {Type: "text", Label: "门牌号", Value: json.RawMessage(`"12号"`)}}}
	var subjects []Subject
	for range 2 {
		item, err := SaveSubject(ctx, actor, input)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = dao.DataSubject.Ctx(context.Background()).Where("id", item.ID).Unscoped().Delete()
		})
		subjects = append(subjects, item)
	}

	changes := make([]Change, 0, len(subjects))
	for _, subject := range subjects {
		changes = append(changes, Change{SubjectID: subject.ID, FieldKey: "门牌号",
			Value: json.RawMessage(`"12号A"`), Source: Origin{Kind: "import", OutputField: "标准门牌号"}})
	}
	// Force a stale second row after the first row has already been updated inside the transaction.
	subjects[1].SubjectName = "过期的档案名称"
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := commitImportChanges(ctx, tx, actor, OutputSchema{}, changes, subjects)
		if gerror.Code(err) != consts.CodeConflict {
			t.Errorf("expected a stale second row: %v", err)
			return err
		}
		record, readErr := lockedSubject(ctx, tx, subjects[0].ID)
		if readErr != nil {
			return readErr
		}
		current, history, readErr := subjectSnapshot(record)
		if readErr != nil {
			return readErr
		}
		if string(current.Attrs["门牌号"].Value) != `"12号A"` || len(history["门牌号"]) != 2 {
			t.Errorf("first row was not written before the conflict: %#v, %#v", current.Attrs, history)
		}
		return err
	})
	if gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("expected transaction conflict: %v", err)
	}
	for _, subject := range subjects {
		current, err := GetSubject(ctx, subject.ID)
		if err != nil {
			t.Fatal(err)
		}
		history, total, err := FieldHistory(ctx, subject.ID, "门牌号", 1, 20)
		if err != nil {
			t.Fatal(err)
		}
		if string(current.Attrs["门牌号"].Value) != `"12号"` || total != 1 || history[0].Source.Kind != "manual" {
			t.Fatalf("current value and history must roll back together: %#v, %#v", current.Attrs, history)
		}
	}
}

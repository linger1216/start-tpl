package convert

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
)

// 校验零值时间输出 nil、空白文本更新写 Raw NULL 以及格式化保留。
func TestTimeStringZeroAndNullableStringWhitespace(t *testing.T) {
	var zero gtime.Time
	if TimeString(&zero) != nil {
		t.Fatal("零值时间应返回 nil")
	}
	value := gtime.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("UTC+8", 8*3600)))
	text := TimeString(value)
	if text == nil || *text != "2026-01-01T19:04:05Z" {
		t.Fatalf("时区应统一转 UTC: %v", text)
	}
	empty := "   "
	if got, ok := NullableString(&empty).(gdb.Raw); !ok || got != "NULL" {
		t.Fatalf("空白文本应输出 Raw NULL: %#v", got)
	}
	if got := Nullable(&empty); got != nil {
		t.Fatalf("空白文本插入值应为 nil: %#v", got)
	}
}

// 校验结构体转换对 nil 输入返回零值、空切片保持非 nil，指针转换兼容类型化 nil。
func TestMapStructNilInputsReturnZeroAndEmptySlice(t *testing.T) {
	type source struct {
		Name string
	}
	type target struct {
		Name string
	}
	got, err := MapStruct[target](nil)
	if err != nil || got.Name != "" {
		t.Fatalf("nil 结构体输入应返回零值: %+v %v", got, err)
	}
	slice, err := MapStructs[target](nil)
	if err != nil || slice == nil || len(slice) != 0 {
		t.Fatalf("nil 切片输入应返回非 nil 空切片: %#v %v", slice, err)
	}
	var typedNil *source
	ptr, err := MapStructPtr[target](typedNil)
	if err != nil || ptr != nil {
		t.Fatalf("类型化 nil 指针应返回 nil: %+v %v", ptr, err)
	}
}

// 校验时间解析拒绝非法日期和纯空白输入，同时接受带时区偏移的 RFC3339。
func TestParseTimeRejectsInvalidInput(t *testing.T) {
	for _, value := range []string{"", "   ", "not-time", "2026-02-30"} {
		if _, ok := ParseTime(value); ok {
			t.Fatalf("%q 应解析失败", value)
		}
	}
	instant, ok := ParseTime("2026-01-02T03:04:05+08:00")
	if !ok || instant.UTC().Hour() != 19 || instant.UTC().Day() != 1 {
		t.Fatalf("带时区 RFC3339 解析错误: %v %v", instant, ok)
	}
}

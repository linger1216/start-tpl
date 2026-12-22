package bi

import (
	"testing"

	"stacktpl/server/internal/model/bi"
)

func TestStrategiesToTotalConfigs(t *testing.T) {
	configs := strategiesToTotalConfigs(map[string]string{
		"current": "SUM",
		"ly":      "avg",
		"lp":      "NONE",
		"yoy":     "not-a-strategy",
		"mom":     "MAX",
	})
	want := []bi.TotalConfig{
		{Variant: bi.VariantCurrent, Strategy: bi.AggregationSum},
		{Variant: bi.VariantLY, Strategy: bi.AggregationAvg},
		{Variant: bi.VariantMoM, Strategy: bi.AggregationMax},
	}
	if len(configs) != len(want) {
		t.Fatalf("策略数量不符: %+v", configs)
	}
	for index := range want {
		if configs[index] != want[index] {
			t.Fatalf("第 %d 个策略不符: %+v != %+v", index, configs[index], want[index])
		}
	}
	if got := strategiesToTotalConfigs(nil); len(got) != 0 {
		t.Fatalf("空策略应为空: %+v", got)
	}
}

func TestResolveSheetTotalConfigs(t *testing.T) {
	configs := resolveSheetTotalConfigs(map[string]string{"current": "MAX"}, nil)
	if len(configs) != 1 || configs[0].Strategy != bi.AggregationMax {
		t.Fatalf("应优先使用报表策略: %+v", configs)
	}
	metricTotals := []bi.TotalConfig{{Variant: bi.VariantCurrent, Strategy: bi.AggregationAvg}}
	configs = resolveSheetTotalConfigs(nil, metricTotals)
	if len(configs) != 1 || configs[0].Strategy != bi.AggregationAvg {
		t.Fatalf("无报表策略时应使用指标策略: %+v", configs)
	}
	configs = resolveSheetTotalConfigs(map[string]string{}, nil)
	if len(configs) != len(defaultSheetTotalConfigs) {
		t.Fatalf("都缺省时应使用默认策略: %+v", configs)
	}
}

func TestComputeSheetPreviewTotal(t *testing.T) {
	rows := []bi.PreviewRow{
		{Group: "a", Current: floatPointer(10), LY: floatPointer(5), LP: floatPointer(8), YoY: floatPointer(1), MoM: floatPointer(0.25), Share: floatPointer(0.4)},
		{Group: "b", Current: floatPointer(20), LY: floatPointer(10), LP: floatPointer(12), YoY: floatPointer(1), MoM: floatPointer(0.67), Share: floatPointer(0.6)},
	}
	total := computeSheetPreviewTotal(rows, defaultSheetTotalConfigs)
	assertFloatNear(t, floatValue(t, total.Current, "current"), 30, "current")
	assertFloatNear(t, floatValue(t, total.LY, "ly"), 15, "ly")
	assertFloatNear(t, floatValue(t, total.LP, "lp"), 20, "lp")
	if total.YoY != nil || total.MoM != nil || total.Share != nil {
		t.Fatalf("NONE 策略应输出 null: %+v", total)
	}
	custom := computeSheetPreviewTotal(rows, []bi.TotalConfig{
		{Variant: bi.VariantCurrent, Strategy: bi.TotalStrategyNone},
		{Variant: bi.VariantLY, Strategy: bi.AggregationAvg},
	})
	assertFloatNear(t, floatValue(t, custom.Current, "NONE 回退 current"), 0, "current 回退 0")
	assertFloatNear(t, floatValue(t, custom.LY, "avg ly"), 7.5, "avg ly")
	assertFloatNear(t, floatValue(t, custom.LP, "lp 回退"), 0, "lp 回退 0")
	empty := computeSheetPreviewTotal(nil, defaultSheetTotalConfigs)
	assertFloatNear(t, floatValue(t, empty.Current, "空 current"), 0, "空 current")
	if empty.YoY != nil {
		t.Fatalf("空合计 yoy 应为 null: %+v", empty)
	}
}

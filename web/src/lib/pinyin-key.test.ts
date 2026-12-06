import assert from "node:assert/strict";
import test from "node:test";
import { pinyinKey } from "./pinyin-key.ts";

// 业务键是主体档案 attrs 的 JSON key,默认由表头转出来:
// 同一份表头必须永远得到同一个键,否则重新识别就会让历史数据对不上。
test("业务键按拼音下划线生成", () => {
	assert.equal(pinyinKey("房屋编码"), "fang_wu_bian_ma");
	assert.equal(pinyinKey("姓名"), "xing_ming");
	assert.equal(pinyinKey("现门牌"), "xian_men_pai");
	assert.equal(pinyinKey("A栋1"), "a_dong_1");
});

test("标点只当分隔符,数字开头的键剥掉数字", () => {
	assert.equal(pinyinKey("登记日期(必填)"), "deng_ji_ri_qi_bi_tian");
	assert.equal(pinyinKey("2024年度"), "nian_du");
	assert.equal(pinyinKey("面积㎡"), "mian_ji");
});

test("生成不出字母开头的键时留空", () => {
	assert.equal(pinyinKey("123"), "");
	assert.equal(pinyinKey("——"), "");
});

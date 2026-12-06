import { pinyin } from "pinyin-pro";

/**
 * 中文表头 → 业务键(拼音下划线)。
 *
 * **业务键就是主体档案 `attrs` 的 JSON key**,也是治理输出字段的 key ——
 * 一旦定下就跟着数据走,不该随手改,所以默认给一个稳定的机器名:
 * 「房屋编码」→ `fang_wu_bian_ma`,「A栋1」→ `a_dong_1`。
 *
 * 规则:
 *   - 连续汉字逐字转音节,音节之间用 `_` 分开;连续拉丁字母/数字算一个词;
 *   - 其它字符(空格、括号、标点、㎡)只当分隔符,不进键;
 *   - 全小写;开头是数字就剥掉(键以字母开头更像标识符)。
 *
 * 生成不出字母开头(纯数字 / 纯符号)时返回空串,交给人自己填。
 */
export function pinyinKey(text: string): string {
	const segments = text.trim().match(/[一-龥]+|[a-zA-Z0-9]+/g);
	if (!segments) return "";
	const tokens = segments
		.map((segment) =>
			/[一-龥]/.test(segment) ? pinyin(segment, { toneType: "none", type: "array" }).join("_") : segment.toLowerCase(),
		)
		.filter(Boolean);
	// 开头的纯数字段剥掉(键以字母开头更像标识符);剥完只剩数字就当没这一段。
	if (tokens[0] && /^[0-9]/.test(tokens[0])) tokens[0] = tokens[0].replace(/^[0-9]+/, "");
	if (!tokens[0]) tokens.shift();
	return tokens.join("_");
}

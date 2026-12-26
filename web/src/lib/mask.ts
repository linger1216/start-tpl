/**
 * 页面展示用的打码:手机号 3+4、身份证 3+6+4,其余按长度收敛。
 * 只影响显示;导出与接口返回仍是原值。
 */
export function maskValue(value: string): string {
	const text = value.trim();
	if (!text) return text;
	if (text.length <= 2) return "*".repeat(text.length);
	if (text.length <= 6) return `${text[0]}${"*".repeat(text.length - 2)}${text[text.length - 1]}`;
	return `${text.slice(0, 3)}${"*".repeat(Math.max(1, Math.min(text.length - 7, 6)))}${text.slice(-4)}`;
}

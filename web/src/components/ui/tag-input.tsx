// Lucian UX/UI Prompt #029 · MIT License (c) 2026 Seokwooo · https://lucianlabs.dev/uxui-prompt/#029
/**
 * TagInput —— 业务无关的数组型标签输入组件(照 #029 复刻)。
 *
 * 用法(回车提交 = 常见 TagInput 交互):
 *   <TagInput value={entries} onChange={setEntries} max={20} />
 *
 * 交互:
 *  - 输入后回车 / 逗号 / 失焦 / 点「添加」→ 加入列表(去空 / 去重),清空输入框
 *  - 草稿展开:`a,b,c` 一次添加 3 条、`["x","y"]` 一次添加 2 条
 *    (逗号分隔 / JSON 数组字符串自动展开;细节见 parseDraftItems)
 *  - 已添加的 Tag 上有 × 按钮,点击删除单个条目
 *  - 输入为空时按退格:第一次高亮最后一个标签,第二次才删除
 *  - 达到 max 后禁用添加;展开后超过 max 会被截断
 *
 * 外层是 350px 设计稿里的「标题 + 计数 → 大圆角标签框 → 提示行 → 快捷动作行」结构,
 * 颜色走项目语义 token,深色主题由 `--ux-*` 自动翻转。
 */

import { Plus, X } from "lucide-react";
import { type CSSProperties, type ReactNode, useEffect, useRef, useState } from "react";
import { stableIndex, TAG_HUE_TOKENS } from "#/lib/tag-color";

/** 标签条目(通用形态:仅一个 value 字段) */
type TagEntry = { value: string };

/**
 * 草稿展开:把 `"a,b,c"` 拆成多值、把 `'["x","y"]'` 识别为 JSON 数组并展开;
 * 其他情况按单值处理。失败返回 null。
 */
function parseDraftItems(draft: string): string[] {
	const text = draft.trim();
	if (!text) return [];
	if (text.startsWith("[")) {
		try {
			const parsed = JSON.parse(text);
			if (Array.isArray(parsed)) {
				return parsed.map((item) => String(item).trim()).filter(Boolean);
			}
		} catch {
			// 落到下面的单值处理
		}
	}
	return text
		.split(/[,，;；|]/)
		.map((s) => s.trim())
		.filter(Boolean);
}

/** 去空 + 去重(保留首次出现顺序) */
function dedupEntries(entries: TagEntry[]): TagEntry[] {
	const seen = new Set<string>();
	const out: TagEntry[] = [];
	for (const e of entries) {
		const v = e.value.trim();
		if (!v) continue;
		if (seen.has(v)) continue;
		seen.add(v);
		out.push({ value: v });
	}
	return out;
}

export function TagInput({
	value,
	onChange,
	max = 20,
	title = "标签",
	placeholder = "输入标签后按 Enter",
	disabled,
	trailingAction,
}: {
	value: TagEntry[];
	onChange: (next: TagEntry[]) => void;
	max?: number;
	/** 上方标题(设计里是「项目标签」) */
	title?: string;
	placeholder?: string;
	disabled?: boolean;
	trailingAction?: ReactNode;
}) {
	const [draft, setDraft] = useState("");
	const [armedIndex, setArmedIndex] = useState<number | null>(null);
	const [shake, setShake] = useState(false);
	const [message, setMessage] = useState<{ text: string; warn: boolean } | null>(null);
	const inputRef = useRef<HTMLInputElement>(null);
	const messageTimer = useRef<number | null>(null);

	const remaining = Math.max(0, max - value.length);
	const isDisabled = disabled === true || remaining === 0;

	// 父组件外部重置(例如 dialog 重新打开)时,清空草稿
	useEffect(() => {
		setDraft("");
		setArmedIndex(null);
	}, [value]);

	useEffect(
		() => () => {
			if (messageTimer.current) window.clearTimeout(messageTimer.current);
		},
		[],
	);

	function say(text: string, warn = false) {
		setMessage({ text, warn });
		if (messageTimer.current) window.clearTimeout(messageTimer.current);
		messageTimer.current = window.setTimeout(() => {
			setMessage(null);
			messageTimer.current = null;
		}, 1800);
	}

	function shakeField() {
		setShake(true);
		window.setTimeout(() => setShake(false), 440);
	}

	function commitDraft() {
		setArmedIndex(null);
		// 草稿展开:逗号分隔或 JSON 数组字符串会一次性展开为多条;单值按原逻辑处理
		const items = parseDraftItems(draft);
		if (items.length === 0) {
			setDraft("");
			return;
		}
		// 去重 + 不超过 max(超出部分截断)
		const next = dedupEntries([...value, ...items.map((v: string) => ({ value: v }))]);
		if (next.length > max) {
			shakeField();
			say(`最多可以添加 ${max} 个标签`, true);
		} else if (next.length === value.length) {
			say("这个标签已经存在", true);
		} else {
			say(`已添加 ${next.length - value.length} 个标签`);
		}
		const capped = next.length > max ? next.slice(0, max) : next;
		onChange(capped);
		setDraft("");
	}

	function removeAt(index: number) {
		setArmedIndex(null);
		onChange(value.filter((_, idx) => idx !== index));
	}

	return (
		<div className="ux u029">
			<div className="u029-head">
				<b>{title}</b>
				<span className={`u029-n ${remaining === 0 ? "full" : ""}`} title={`已添加 ${value.length} 个，上限 ${max} 个`}>
					{value.length} / {max}
				</span>
			</div>
			<label className={`u029-field ${shake ? "is-shake" : ""} ${disabled ? "opacity-50" : ""}`}>
				{value.map((entry, index) => (
					<span
						key={entry.value}
						className={`u029-tag ${armedIndex === index ? "is-armed" : ""}`}
						style={
							{
								"--c": TAG_HUE_TOKENS[stableIndex(entry.value, TAG_HUE_TOKENS.length)],
							} as CSSProperties
						}
					>
						<span>{entry.value}</span>
						<button
							type="button"
							className="u029-tag-remove"
							onMouseDown={(event) => event.preventDefault()}
							onClick={() => removeAt(index)}
							disabled={disabled}
							aria-label={`删除 ${entry.value}`}
							title="删除"
						>
							<X aria-hidden />
						</button>
					</span>
				))}
				<input
					ref={inputRef}
					className="u029-input"
					value={draft}
					onChange={(event) => {
						setDraft(event.target.value);
						setArmedIndex(null);
					}}
					onKeyDown={(event) => {
						if (event.nativeEvent.isComposing || event.nativeEvent.keyCode === 229) return;
						if (event.key === "Enter" || event.key === "," || event.key === "，") {
							event.preventDefault();
							commitDraft();
							return;
						}
						if (event.key === "Backspace" && draft === "" && value.length > 0) {
							event.preventDefault();
							if (armedIndex !== null) {
								removeAt(armedIndex);
							} else {
								setArmedIndex(value.length - 1);
							}
						}
					}}
					onBlur={() => {
						setArmedIndex(null);
						commitDraft();
					}}
					placeholder={value.length === 0 ? placeholder : ""}
					disabled={isDisabled}
					aria-label="输入后回车添加"
				/>
			</label>
			<p className={`u029-msg ${message?.warn ? "warn" : ""}`} aria-live="polite">
				{message?.text ?? ""}
			</p>
			<div className="u029-sg-row" role="group" aria-label="快捷操作">
				<button
					type="button"
					className="u029-sg"
					onClick={commitDraft}
					disabled={isDisabled || draft.trim() === ""}
					aria-label="添加"
					title="添加"
				>
					<Plus aria-hidden />
					添加
				</button>
				{trailingAction}
			</div>
		</div>
	);
}

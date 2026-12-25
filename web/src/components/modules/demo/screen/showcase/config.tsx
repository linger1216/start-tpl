import { RotateCcw, SlidersHorizontal } from "lucide-react";
import type { ReactNode } from "react";
import { Input } from "#/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Slider } from "#/components/ui/slider";
import { Switch } from "#/components/ui/switch";
import { type ThemePalette, useThemePalette } from "#/lib/theme-palette";
import { cn } from "#/lib/utils";

export type ThemePreset = "default" | "sky" | "teal" | "violet" | "amber" | "rose" | "mono";

function resolveThemeColors(theme: ThemePreset, palette: ThemePalette): string[] | undefined {
	if (theme === "default") return undefined;
	if (theme === "sky") return [palette.sky, palette.blue];
	if (theme === "teal") return [palette.teal, palette.emerald];
	if (theme === "violet") return [palette.violet, palette.blue];
	if (theme === "amber") return [palette.amber, palette.orange];
	if (theme === "rose") return [palette.rose, palette.violet];
	return [palette.text, palette.sky];
}

export { resolveThemeColors };

const THEME_OPTIONS: Array<{ key: ThemePreset; label: string }> = [
	{ key: "default", label: "默认" },
	{ key: "sky", label: "天青" },
	{ key: "teal", label: "青绿" },
	{ key: "violet", label: "紫罗兰" },
	{ key: "amber", label: "琥珀" },
	{ key: "rose", label: "玫红" },
	{ key: "mono", label: "墨白" },
];

export function ShowcaseConfigPopover({ children }: { children: ReactNode }) {
	return (
		<Popover>
			<PopoverTrigger aria-label="打开组件配置" className="showcase-config-trigger" title="在线调整组件参数">
				<SlidersHorizontal aria-hidden="true" />
			</PopoverTrigger>
			<PopoverContent align="end" side="bottom" sideOffset={6} className="w-80 p-3.5">
				{children}
			</PopoverContent>
		</Popover>
	);
}

export function ShowcaseConfigPanel({
	title,
	description,
	onReset,
	children,
}: {
	title: string;
	description?: string;
	onReset?: () => void;
	children: ReactNode;
}) {
	return (
		<div className="showcase-config-panel">
			<header className="showcase-config-head">
				<div>
					<strong>{title}</strong>
					{description ? <p>{description}</p> : null}
				</div>
				{onReset ? (
					<button type="button" className="showcase-config-reset" onClick={onReset}>
						<RotateCcw aria-hidden="true" />
						恢复默认
					</button>
				) : null}
			</header>
			<div className="showcase-config-body">{children}</div>
		</div>
	);
}

function ConfigField({ label, hint, children }: { label: string; hint?: string; children: ReactNode }) {
	return (
		<div className="showcase-config-field">
			<div className="showcase-config-label">
				<span>{label}</span>
				{hint ? <small>{hint}</small> : null}
			</div>
			{children}
		</div>
	);
}

export function ConfigThemePicker({
	value,
	onChange,
	label = "主题配色",
}: {
	value: ThemePreset;
	onChange: (value: ThemePreset) => void;
	label?: string;
}) {
	const palette = useThemePalette();
	return (
		<ConfigField label={label} hint="使用项目 token 双色组合">
			<div className="showcase-config-themes">
				{THEME_OPTIONS.map((option) => {
					const colors = resolveThemeColors(option.key, palette) ?? [palette.sky, palette.blue];
					return (
						<button
							key={option.key}
							type="button"
							aria-label={`${label}：${option.label}`}
							aria-pressed={value === option.key}
							className={cn("showcase-config-swatch", value === option.key && "is-active")}
							onClick={() => onChange(option.key)}
							title={option.label}
						>
							<i style={{ background: colors[0] }} />
							<i style={{ background: colors[1] }} />
							<span>{option.label}</span>
						</button>
					);
				})}
			</div>
		</ConfigField>
	);
}

export function ConfigSlider({
	label,
	value,
	min,
	max,
	step = 1,
	unit,
	onChange,
}: {
	label: string;
	value: number;
	min: number;
	max: number;
	step?: number;
	unit?: string;
	onChange: (value: number) => void;
}) {
	return (
		<ConfigField label={label} hint={`${value}${unit ?? ""}`}>
			<Slider
				aria-label={label}
				min={min}
				max={max}
				step={step}
				value={value}
				onValueChange={(next: number | readonly number[]) => {
					const nextValue = typeof next === "number" ? next : Number(next[0]);
					if (Number.isFinite(nextValue)) onChange(nextValue);
				}}
			/>
		</ConfigField>
	);
}

export function ConfigSwitch({
	label,
	checked,
	onChange,
}: {
	label: string;
	checked: boolean;
	onChange: (checked: boolean) => void;
}) {
	return (
		<div className="showcase-config-switch-row">
			<span>{label}</span>
			<Switch aria-label={label} checked={checked} onCheckedChange={onChange} />
		</div>
	);
}

export function ConfigText({
	label,
	value,
	placeholder,
	onChange,
}: {
	label: string;
	value: string;
	placeholder?: string;
	onChange: (value: string) => void;
}) {
	return (
		<ConfigField label={label}>
			<Input
				aria-label={label}
				value={value}
				placeholder={placeholder}
				maxLength={30}
				className="h-8 text-xs"
				onChange={(event) => onChange(event.target.value)}
			/>
		</ConfigField>
	);
}

export function ConfigSelect({
	label,
	value,
	options,
	onChange,
}: {
	label: string;
	value: string;
	options: Array<{ label: string; value: string }>;
	onChange: (value: string) => void;
}) {
	return (
		<ConfigField label={label}>
			<Select items={options} value={value} onValueChange={(next) => onChange(String(next ?? ""))}>
				<SelectTrigger aria-label={label} size="sm" className="w-full">
					<SelectValue />
				</SelectTrigger>
				<SelectContent>
					{options.map((option) => (
						<SelectItem key={option.value} value={option.value}>
							{option.label}
						</SelectItem>
					))}
				</SelectContent>
			</Select>
		</ConfigField>
	);
}

export function ConfigColorPicker({
	label,
	value,
	onChange,
}: {
	label: string;
	value: string;
	onChange: (value: string) => void;
}) {
	const palette = useThemePalette();
	const options = [
		{ key: "sky", label: "天青", color: palette.sky },
		{ key: "teal", label: "青绿", color: palette.teal },
		{ key: "blue", label: "靛蓝", color: palette.blue },
		{ key: "violet", label: "紫罗兰", color: palette.violet },
		{ key: "amber", label: "琥珀", color: palette.amber },
		{ key: "orange", label: "橙色", color: palette.orange },
		{ key: "rose", label: "玫红", color: palette.rose },
		{ key: "emerald", label: "翠绿", color: palette.emerald },
		{ key: "paper", label: "纸白", color: palette.text },
	];
	return (
		<ConfigField label={label}>
			<div className="showcase-config-colors">
				{options.map((option) => (
					<button
						key={option.key}
						type="button"
						aria-label={`${label}：${option.label}`}
						aria-pressed={value === option.color}
						className={cn("showcase-config-color-dot", value === option.color && "is-active")}
						style={{ background: option.color }}
						onClick={() => onChange(option.color)}
						title={option.label}
					/>
				))}
			</div>
		</ConfigField>
	);
}

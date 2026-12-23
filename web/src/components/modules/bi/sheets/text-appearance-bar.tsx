import { AlignCenter, AlignLeft, AlignRight } from "lucide-react";
import type { ReactNode } from "react";
import { InputNumber } from "#/components/ui/input-number";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { cn } from "#/lib/utils";
import { SHEET_FONT_OPTIONS, type TextAppearance } from "../shared/model";

const DEFAULT_FONT_VALUE = "__default__";

const ALIGN_OPTIONS = [
	{ value: "left", label: "左对齐", Icon: AlignLeft },
	{ value: "center", label: "居中", Icon: AlignCenter },
	{ value: "right", label: "右对齐", Icon: AlignRight },
] as const;

export function TextAppearanceBar({
	value = {},
	onChange,
	extra,
	className,
}: {
	value?: TextAppearance;
	onChange: (recipe: (draft: TextAppearance) => void) => void;
	extra?: ReactNode;
	className?: string;
}) {
	const toggleKey = (key: "bold" | "italic" | "underline") =>
		onChange((draft) => {
			draft[key] = !draft[key];
		});

	const toggleClass = (active: boolean) =>
		cn(
			"inline-flex size-6 shrink-0 items-center justify-center rounded-md border text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
			active
				? "border-primary bg-primary/10 font-semibold text-primary"
				: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
		);

	const fontValue =
		value.font && SHEET_FONT_OPTIONS.some((option) => option.value === value.font) ? value.font : DEFAULT_FONT_VALUE;

	return (
		<div className={cn("flex flex-wrap items-center gap-2", className)}>
			<button
				type="button"
				title="加粗"
				aria-label="加粗"
				aria-pressed={Boolean(value.bold)}
				onClick={() => toggleKey("bold")}
				className={cn(toggleClass(Boolean(value.bold)), "font-semibold")}
			>
				B
			</button>
			<button
				type="button"
				title="斜体"
				aria-label="斜体"
				aria-pressed={Boolean(value.italic)}
				onClick={() => toggleKey("italic")}
				className={cn(toggleClass(Boolean(value.italic)), "italic")}
			>
				I
			</button>
			<button
				type="button"
				title="下划线"
				aria-label="下划线"
				aria-pressed={Boolean(value.underline)}
				onClick={() => toggleKey("underline")}
				className={cn(toggleClass(Boolean(value.underline)), "underline")}
			>
				U
			</button>

			<div className="flex items-center gap-0.5">
				{ALIGN_OPTIONS.map((option) => {
					const active = value.align === option.value;
					return (
						<button
							key={option.value}
							type="button"
							title={option.label}
							aria-label={option.label}
							aria-pressed={active}
							onClick={() =>
								onChange((draft) => {
									draft.align = active ? undefined : option.value;
								})
							}
							className={toggleClass(active)}
						>
							<option.Icon className="size-3" aria-hidden="true" />
						</button>
					);
				})}
			</div>

			<input
				type="color"
				aria-label="文字颜色"
				title="文字颜色"
				value={value.color ?? "#000000"}
				onChange={(event) =>
					onChange((draft) => {
						draft.color = event.target.value;
					})
				}
				className="size-6 shrink-0 cursor-pointer rounded-md border border-border bg-background p-0.5"
			/>
			<input
				type="color"
				aria-label="背景颜色"
				title="背景颜色"
				value={value.bg && value.bg !== "transparent" ? value.bg : "#ffffff"}
				onChange={(event) =>
					onChange((draft) => {
						draft.bg = event.target.value;
					})
				}
				className="size-6 shrink-0 cursor-pointer rounded-md border border-border bg-background p-0.5"
			/>

			<InputNumber
				value={value.fontSize ?? 12}
				min={8}
				max={72}
				onChange={(fontSize) =>
					onChange((draft) => {
						draft.fontSize = fontSize;
					})
				}
				className="h-6 w-12 px-1"
			/>

			<Select
				value={fontValue}
				onValueChange={(next) =>
					onChange((draft) => {
						const picked = String(next ?? "");
						draft.font = picked === DEFAULT_FONT_VALUE ? undefined : picked;
					})
				}
			>
				<SelectTrigger aria-label="字体" className="h-7 w-28 shrink-0 text-xs">
					<SelectValue>
						{SHEET_FONT_OPTIONS.find((option) => option.value === fontValue)?.label ?? "默认字体"}
					</SelectValue>
				</SelectTrigger>
				<SelectContent alignItemWithTrigger={false} align="start" className="max-h-64">
					{SHEET_FONT_OPTIONS.map((option) => (
						<SelectItem
							key={option.value || DEFAULT_FONT_VALUE}
							value={option.value || DEFAULT_FONT_VALUE}
							style={option.value ? { fontFamily: option.value } : undefined}
						>
							{option.label}
						</SelectItem>
					))}
				</SelectContent>
			</Select>

			{extra}
		</div>
	);
}

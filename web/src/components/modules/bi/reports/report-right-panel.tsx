import { CircleDot, Clock, Copy, FileText, Frame, Info, LayoutGrid, Settings2, Square, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";

import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { InputNumber } from "#/components/ui/input-number";
import { JsonBlock } from "#/components/ui/json-block";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Textarea } from "#/components/ui/textarea";
import type { MetricRow, SheetRow } from "#/lib/api/bi";
import { cn } from "#/lib/utils";
import {
	type CanvasType,
	type EditableReport,
	type ReportComponent,
	type ReportConfig,
	snapshotReportState,
} from "./model";
import { orientationFromSize, PAPER_SIZE_OPTIONS } from "./size";
import { BarConfig } from "./widget-config/bar-config";
import { DigitConfig } from "./widget-config/digit-config";
import { LineConfig } from "./widget-config/line-config";
import { PieConfig } from "./widget-config/pie-config";
import { PropsSection, SwitchRow } from "./widget-config/shared";
import { SheetConfig } from "./widget-config/sheet-config";
import { TextConfig } from "./widget-config/text-config";
import { TitleConfig } from "./widget-config/title-config";

type RightTab = "component" | "report" | "json";

const CANVAS_OPTIONS: Array<{
	value: CanvasType;
	label: string;
	Icon: React.ComponentType<{ className?: string }>;
}> = [
	{ value: "grid", label: "网格", Icon: LayoutGrid },
	{ value: "dot", label: "点阵", Icon: CircleDot },
	{ value: "white", label: "纯白", Icon: Square },
	{ value: "transparent", label: "透明", Icon: Frame },
];

export function ReportRightPanel({
	selected,
	report,
	patchReport,
	metrics,
	sheets,
	metricsLoading,
	sheetsLoading,
	onDuplicateSelected,
	onRemoveSelected,
}: {
	selected: ReportComponent | null;
	report: EditableReport;
	patchReport: (recipe: (draft: EditableReport) => void) => void;
	metrics: MetricRow[];
	sheets: SheetRow[];
	metricsLoading?: boolean;
	sheetsLoading?: boolean;
	onDuplicateSelected: () => void;
	onRemoveSelected: () => void;
}) {
	const [tab, setTab] = useState<RightTab>(selected ? "component" : "report");
	const selectedId = selected?.id ?? null;

	useEffect(() => {
		if (selectedId) setTab("component");
		else setTab((previous) => (previous === "component" ? "report" : previous));
	}, [selectedId]);

	const patchSelected = (recipe: (draft: ReportComponent) => void) => {
		const id = selected?.id;
		if (!id) return;
		patchReport((draft) => {
			const component = draft.config.components.find((item) => item.id === id);
			if (component) recipe(component);
		});
	};
	const patchSelectedData = (recipe: (draft: Record<string, unknown>) => void) =>
		patchSelected((draft) => {
			recipe(draft.data as unknown as Record<string, unknown>);
		});
	const patchConfig = (recipe: (draft: ReportConfig) => void) =>
		patchReport((draft) => {
			recipe(draft.config);
		});

	const { width, height, canvas } = report.config;
	const isLandscape = orientationFromSize(width, height) === "landscape";

	const componentTabBody = !selected ? (
		<p className="rounded-md border border-dashed border-border px-3 py-6 text-center text-xs leading-relaxed text-muted-foreground">
			点击画布中的组件查看并编辑配置
		</p>
	) : (
		<div className="space-y-2.5">
			<PropsSection icon={Settings2} title="组件属性">
				<div className="block space-y-1">
					<span className="block text-xs text-muted-foreground">组件名称</span>
					<Input
						aria-label="组件名称"
						value={selected.name ?? ""}
						placeholder="组件名称"
						onChange={(event) =>
							patchSelected((draft) => {
								draft.name = event.target.value;
							})
						}
						className="h-8 text-xs"
					/>
				</div>
			</PropsSection>

			{selected.type === "title" ? (
				<TitleConfig key={selected.id} component={selected} onUpdateData={patchSelectedData} />
			) : selected.type === "text" ? (
				<TextConfig key={selected.id} component={selected} onUpdateData={patchSelectedData} metrics={metrics} />
			) : selected.type === "line" ? (
				<LineConfig key={selected.id} component={selected} onUpdateData={patchSelectedData} metrics={metrics} />
			) : selected.type === "bar" ? (
				<BarConfig key={selected.id} component={selected} onUpdateData={patchSelectedData} metrics={metrics} />
			) : selected.type === "pie" ? (
				<PieConfig key={selected.id} component={selected} onUpdateData={patchSelectedData} metrics={metrics} />
			) : selected.type === "digit" ? (
				<DigitConfig key={selected.id} component={selected} onUpdateData={patchSelectedData} metrics={metrics} />
			) : (
				<SheetConfig
					key={selected.id}
					component={selected}
					onUpdateData={patchSelectedData}
					metrics={metrics}
					sheets={sheets}
					sheetsLoading={sheetsLoading}
				/>
			)}

			{metricsLoading &&
			(selected.type === "line" ||
				selected.type === "bar" ||
				selected.type === "pie" ||
				selected.type === "digit" ||
				selected.type === "sheet" ||
				selected.type === "text") ? (
				<p className="text-[11px] text-muted-foreground">正在加载指标列表…</p>
			) : null}

			<PropsSection icon={LayoutGrid} title="布局">
				<div className="grid grid-cols-4 gap-1.5">
					{(
						[
							{ key: "x", label: "X" },
							{ key: "y", label: "Y" },
							{ key: "w", label: "宽" },
							{ key: "h", label: "高" },
						] as const
					).map((field) => (
						<div key={field.key} className="min-w-0 space-y-1">
							<span className="block text-[11px] text-muted-foreground">{field.label}</span>
							<InputNumber
								value={selected[field.key]}
								min={field.key === "w" || field.key === "h" ? 1 : 0}
								max={4000}
								onChange={(value) =>
									patchSelected((draft) => {
										draft[field.key] = value;
									})
								}
								className="w-full px-1"
							/>
						</div>
					))}
				</div>
				<div className="flex items-center gap-2 border-t border-border pt-2">
					<Button type="button" size="xs" variant="outline" onClick={onDuplicateSelected}>
						<Copy className="size-3" aria-hidden="true" />
						复制组件
					</Button>
					<Button type="button" size="xs" variant="destructive" onClick={onRemoveSelected}>
						<Trash2 className="size-3" aria-hidden="true" />
						删除组件
					</Button>
				</div>
			</PropsSection>
		</div>
	);

	const reportTabBody = (
		<div className="space-y-2.5">
			<PropsSection icon={FileText} title="基本信息">
				<div className="block space-y-1">
					<span className="block text-xs text-muted-foreground">报告名称</span>
					<Input
						aria-label="报告名称"
						value={report.name}
						placeholder="报告名称"
						onChange={(event) =>
							patchReport((draft) => {
								draft.name = event.target.value;
							})
						}
						className="h-8 text-xs"
					/>
				</div>
				<div className="block space-y-1">
					<span className="block text-xs text-muted-foreground">描述</span>
					<Textarea
						aria-label="报告描述"
						value={report.description ?? ""}
						rows={2}
						placeholder="可选，简要说明报告用途"
						onChange={(event) =>
							patchReport((draft) => {
								draft.description = event.target.value;
							})
						}
						className="min-h-14 text-xs"
					/>
				</div>
				<div className="border-t border-border pt-2">
					<SwitchRow
						label="共享给其他用户"
						checked={report.share}
						onCheckedChange={(checked) =>
							patchReport((draft) => {
								draft.share = checked;
							})
						}
					/>
				</div>
				<SwitchRow
					label="启用报告"
					checked={report.status}
					onCheckedChange={(checked) =>
						patchReport((draft) => {
							draft.status = checked;
						})
					}
				/>
			</PropsSection>

			<PropsSection icon={Frame} title="画布尺寸">
				<div className="space-y-1.5">
					<span className="block text-xs text-muted-foreground">快速选择纸张</span>
					<div className="flex items-center gap-1.5">
						{PAPER_SIZE_OPTIONS.map((paper) => {
							const active = (width === paper.w && height === paper.h) || (width === paper.h && height === paper.w);
							return (
								<button
									key={paper.value}
									type="button"
									aria-pressed={active}
									title={`${paper.label} ${paper.w}×${paper.h}`}
									onClick={() =>
										patchConfig((draft) => {
											if (isLandscape) {
												draft.width = paper.h;
												draft.height = paper.w;
											} else {
												draft.width = paper.w;
												draft.height = paper.h;
											}
										})
									}
									className={cn(
										"min-w-0 flex-1 truncate rounded-md border px-2 py-1 text-center text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
										active
											? "border-primary bg-primary/10 font-semibold text-primary"
											: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
									)}
								>
									{paper.label}
								</button>
							);
						})}
					</div>
					<p className="font-mono text-[11px] text-muted-foreground tabular-nums">
						当前尺寸 {width}×{height} px
					</p>
				</div>

				<div className="space-y-1.5">
					<span className="block text-xs text-muted-foreground">方向</span>
					<div className="grid grid-cols-2 gap-1 rounded-md border border-border bg-background p-0.5">
						{(["portrait", "landscape"] as const).map((orientation) => {
							const active = (orientation === "landscape") === isLandscape;
							return (
								<button
									key={orientation}
									type="button"
									aria-pressed={active}
									onClick={() => {
										if (active) return;
										patchConfig((draft) => {
											const nextWidth = draft.height;
											draft.height = draft.width;
											draft.width = nextWidth;
										});
									}}
									className={cn(
										"rounded-sm px-2 py-1 text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
										active
											? "bg-primary/10 font-semibold text-primary"
											: "text-muted-foreground hover:bg-muted hover:text-foreground",
									)}
								>
									{orientation === "portrait" ? "纵向" : "横向"}
								</button>
							);
						})}
					</div>
				</div>

				<div className="grid grid-cols-2 gap-2">
					<div className="space-y-1">
						<span className="block text-xs text-muted-foreground">宽 (px)</span>
						<InputNumber
							value={width}
							min={100}
							max={5000}
							onChange={(value) =>
								patchConfig((draft) => {
									draft.width = value;
								})
							}
							className="w-full"
						/>
					</div>
					<div className="space-y-1">
						<span className="block text-xs text-muted-foreground">高 (px)</span>
						<InputNumber
							value={height}
							min={100}
							max={5000}
							onChange={(value) =>
								patchConfig((draft) => {
									draft.height = value;
								})
							}
							className="w-full"
						/>
					</div>
				</div>

				<div className="space-y-1.5">
					<span className="block text-xs text-muted-foreground">网格风格</span>
					<div className="grid grid-cols-4 gap-1">
						{CANVAS_OPTIONS.map((option) => {
							const active = canvas === option.value;
							return (
								<button
									key={option.value}
									type="button"
									aria-pressed={active}
									onClick={() =>
										patchConfig((draft) => {
											draft.canvas = option.value;
										})
									}
									className={cn(
										"flex min-w-0 flex-col items-center gap-0.5 rounded-md border px-1 py-1.5 text-[11px] transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
										active
											? "border-primary bg-primary/10 font-semibold text-primary"
											: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
									)}
								>
									<option.Icon className="size-3.5" aria-hidden="true" />
									{option.label}
								</button>
							);
						})}
					</div>
				</div>
			</PropsSection>

			<PropsSection icon={Clock} title="全局时间" defaultOpen={false}>
				<p className="flex items-start gap-1.5 text-[11px] leading-relaxed text-muted-foreground">
					<Info className="mt-0.5 size-3 shrink-0" aria-hidden="true" />
					画布组件默认跟随顶部时间搜索；单组件可在各自配置里启用固定时间窗口覆盖。
				</p>
			</PropsSection>
		</div>
	);

	const jsonValue = snapshotReportState(report);

	function copyJson() {
		void navigator.clipboard
			.writeText(JSON.stringify(jsonValue, null, 2))
			.then(() => toast.success("已复制报告 JSON"))
			.catch(() => toast.error("复制失败，请手动选择文本"));
	}

	return (
		<div className="flex h-full min-w-0 flex-col overflow-hidden">
			<Tabs
				value={tab}
				onValueChange={(value) => {
					if (value === "component" || value === "report" || value === "json") setTab(value);
				}}
				className="flex min-h-0 min-w-0 flex-1 flex-col gap-0"
			>
				<TabsList className="mx-3 mt-2 flex shrink-0">
					<TabsTrigger value="component" className="flex-1 justify-center text-xs" disabled={!selected}>
						组件配置
					</TabsTrigger>
					<TabsTrigger value="report" className="flex-1 justify-center text-xs">
						报告配置
					</TabsTrigger>
					<TabsTrigger value="json" className="flex-1 justify-center text-xs">
						JSON
					</TabsTrigger>
				</TabsList>
				<TabsContent value="component" className="min-h-0 flex-1 overflow-y-auto">
					<div className="p-3">{componentTabBody}</div>
				</TabsContent>
				<TabsContent value="report" className="min-h-0 flex-1 overflow-y-auto">
					<div className="p-3">{reportTabBody}</div>
				</TabsContent>
				<TabsContent value="json" className="min-h-0 flex-1 overflow-y-auto">
					<div className="space-y-2 p-3">
						<div className="flex items-center justify-between gap-2">
							<span className="text-xs text-muted-foreground">当前报告状态</span>
							<Button type="button" size="xs" variant="outline" onClick={copyJson}>
								<Copy className="size-3" aria-hidden="true" />
								复制 JSON
							</Button>
						</div>
						<JsonBlock value={jsonValue} className="max-h-[calc(100vh-260px)] text-[11px]" />
					</div>
				</TabsContent>
			</Tabs>
		</div>
	);
}

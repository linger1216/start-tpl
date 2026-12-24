import type { LogRow } from "#/components/modules/settings/logs/table";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { DetailRow } from "#/components/ui/detail-row";
import { JsonBlock } from "#/components/ui/json-block";
import { Tag } from "#/components/ui/tag";
import { PLACEHOLDER_EMPTY } from "#/lib/constants";
import { formatDiffValue, parseDiffRows } from "./diff";

/** 入参快照是 JSON 文本 —— 能解析就格式化渲染;解析不了的(脏数据/空)退回原样展示 */
export function tryParseJson(input: string | null): unknown {
	if (!input) return null;
	try {
		return JSON.parse(input);
	} catch {
		return null;
	}
}

/**
 * 审计日志详情 —— 只读。
 *
 * 与文件详情同形(`DetailDialog` + 单列 `DetailRow`),差别只有两处:
 *  · **没有 `onEdit`** —— 审计行不可改;
 *  · 入参快照用 `<pre>` 原样展示(它本来就是一段 JSON 文本)。
 * 时间不进字段列表:由 `DetailDialog` 的 `meta` 渲染在底部那行。
 */

export function SettingsLogsDetail({
	row,
	open,
	onOpenChange,
}: {
	row: LogRow | null;
	open: boolean;
	onOpenChange: (next: boolean) => void;
}) {
	const diffRows = row ? parseDiffRows(row.beforeData, row.afterData) : [];
	return (
		<DetailDialog
			open={open}
			onOpenChange={onOpenChange}
			title={row?.label ?? row?.path ?? "审计详情"}
			description={row?.path}
			tag={
				row ? (
					<Tag variant={row.status === 1 ? "secondary" : "destructive"}>{row.status === 1 ? "成功" : "失败"}</Tag>
				) : null
			}
			meta={row ? { id: row.id, createdAt: row.createTime } : null}
		>
			{row ? (
				<>
					<DetailRow label="动作">{row.label ?? PLACEHOLDER_EMPTY}</DetailRow>
					<DetailRow label="接口路径">
						<span className="font-mono text-xs">{row.path}</span>
					</DetailRow>
					<DetailRow label="类型">{row.type ?? PLACEHOLDER_EMPTY}</DetailRow>
					<DetailRow label="操作人">
						{row.operatorName ? (
							<>
								{row.operatorName}
								<span className="ml-2 font-mono text-xs text-muted-foreground">{row.operatorId ?? ""}</span>
							</>
						) : (
							<span className="text-muted-foreground">系统 / 脚本(无请求上下文)</span>
						)}
					</DetailRow>
					<DetailRow label="目标">{row.target ?? PLACEHOLDER_EMPTY}</DetailRow>
					<DetailRow label="耗时">{row.durationMs === null ? PLACEHOLDER_EMPTY : `${row.durationMs} ms`}</DetailRow>
					<DetailRow label="来源 IP">
						<span className="font-mono text-xs">{row.ip ?? PLACEHOLDER_EMPTY}</span>
					</DetailRow>
					<DetailRow label="追踪号">
						<span className="font-mono text-xs">{row.traceId ?? PLACEHOLDER_EMPTY}</span>
						<span className="ml-2 text-xs text-muted-foreground">与后端 stdout 日志同值,可串起一次调用的全部日志</span>
					</DetailRow>
					{row.status === 0 ? (
						<>
							<DetailRow label="错误码">
								<span className="font-mono text-xs">{row.errorCode ?? PLACEHOLDER_EMPTY}</span>
							</DetailRow>
							<DetailRow label="错误信息">{row.errorMessage ?? PLACEHOLDER_EMPTY}</DetailRow>
						</>
					) : null}
					<div className="space-y-1 py-2">
						<div className="text-xs font-medium text-muted-foreground">入参快照(写入前已脱敏)</div>
						{(() => {
							if (!row.input) return <p className="text-xs text-muted-foreground">(无入参)</p>;
							const parsed = tryParseJson(row.input);
							// JSON 请求体格式化成树看;纯文本 / 解析不了的原样展示
							return parsed !== null ? (
								<JsonBlock value={parsed} className="max-h-64 bg-muted/60 break-all" />
							) : (
								<pre className="code-block max-h-64 rounded-md bg-muted/40 p-2.5 break-all">{row.input}</pre>
							);
						})()}
					</div>
					{row.beforeData || row.afterData ? (
						<div className="space-y-1.5 py-2">
							<div className="text-xs font-medium text-muted-foreground">修改前 / 修改后</div>
							<div className="overflow-hidden rounded-md border border-border">
								{diffRows.length === 0 ? (
									<p className="px-3 py-2 text-xs text-muted-foreground">快照内容一致</p>
								) : (
									diffRows.map((item) => (
										<div
											key={item.key}
											className="grid grid-cols-[120px_minmax(0,1fr)] gap-2 border-b border-border px-3 py-2 text-xs last:border-b-0"
										>
											<span className="font-mono text-muted-foreground">{item.key}</span>
											<div className="min-w-0 space-y-1">
												<div className="break-all text-destructive">
													<span className="mr-1 text-[11px] text-muted-foreground">前</span>
													{formatDiffValue(item.before)}
												</div>
												<div className="break-all text-success-fg">
													<span className="mr-1 text-[11px] text-muted-foreground">后</span>
													{formatDiffValue(item.after)}
												</div>
											</div>
										</div>
									))
								)}
							</div>
						</div>
					) : null}
				</>
			) : null}
		</DetailDialog>
	);
}

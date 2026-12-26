import { Loader2 } from "lucide-react";
import { formatDuration, QualityStatusTag } from "#/components/modules/quality/status";
import { Progress } from "#/components/ui/progress";
import { SkeletonList } from "#/components/ui/skeleton";
import type { QualityRunDetail } from "#/lib/api/quality";

type ReportCase = NonNullable<QualityRunDetail["report"]>["categories"][number]["cases"][number];

function CaseTestsDetail({ tests }: { tests: NonNullable<ReportCase["tests"]> }) {
	const passed = tests.filter((test) => test.status === "passed").length;
	const failed = tests.filter((test) => test.status === "failed");
	const unverified = tests.filter((test) => test.status === "unverified").length;
	return (
		<div className="space-y-1 text-xs text-muted-foreground">
			<p>
				测试明细：通过 {passed} / 失败 {failed.length} / 未验证 {unverified}（共 {tests.length}）
			</p>
			{failed.length > 0 ? (
				<p className="break-all text-destructive">
					失败测试：
					{failed
						.slice(0, 10)
						.map((test) => test.id)
						.join("、")}
					{failed.length > 10 ? ` 等 ${failed.length} 个` : ""}
				</p>
			) : null}
		</div>
	);
}

export function QualityReportView({ run, loading }: { run?: QualityRunDetail; loading: boolean }) {
	if (loading) {
		return <SkeletonList rows={6} avatar={false} />;
	}
	if (!run) {
		return <p className="text-sm text-muted-foreground">暂无运行记录。</p>;
	}
	if (run.runStatus === "running") {
		const total = run.progressTotal || run.totalCount || 0;
		const done = run.progressDone ?? 0;
		const percent = total > 0 ? (done / total) * 100 : null;
		return (
			<div className="space-y-3">
				<div className="flex flex-wrap items-center justify-between gap-2 text-sm">
					<span className="flex items-center gap-2">
						<Loader2 className="size-4 animate-spin" />
						{run.currentCaseTitle ? `正在运行：${run.currentCaseTitle}` : "准备中…"}
					</span>
					<span className="text-xs tabular-nums text-muted-foreground">{total > 0 ? `${done}/${total}` : ""}</span>
				</div>
				<Progress value={percent} ariaLabel="测试进度" />
				{run.progressDetail ? <p className="text-xs text-muted-foreground">{run.progressDetail}</p> : null}
				{run.currentCaseCategory ? (
					<p className="text-xs text-muted-foreground">当前类别：{run.currentCaseCategory}</p>
				) : null}
			</div>
		);
	}
	if (run.runStatus === "error") {
		return <p className="text-sm break-words text-destructive">执行异常：{run.errorMessage || "未知错误"}</p>;
	}
	const report = run.report;
	if (!report) {
		return <p className="text-sm text-muted-foreground">本次运行没有报告数据。</p>;
	}
	return (
		<div className="space-y-4">
			<div className="space-y-1.5 rounded-md border border-border bg-secondary/30 px-3 py-2.5">
				<div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
					<span className="text-xs font-medium text-muted-foreground">测试用例</span>
					<span>
						通过 <strong className="tabular-nums">{report.summary.detail?.passed ?? 0}</strong>
					</span>
					<span>
						失败 <strong className="tabular-nums">{report.summary.detail?.failed ?? 0}</strong>
					</span>
					<span>
						未验证 <strong className="tabular-nums">{report.summary.detail?.unverified ?? 0}</strong>
					</span>
					<span className="text-xs text-muted-foreground">
						共 {report.summary.detail?.total ?? 0} 条 · 耗时 {formatDuration(report.durationMs)}
					</span>
				</div>
				<div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
					<span className="font-medium">质量检查项</span>
					<span>通过 {report.summary.passed}</span>
					<span>失败 {report.summary.failed}</span>
					<span>未验证 {report.summary.unverified}</span>
					<span>共 {report.summary.total} 项</span>
				</div>
				<p className="text-xs text-muted-foreground">
					未验证 = 人工确认项或环境跳过项，不计失败；不计入测试用例的运行次数统计。
				</p>
			</div>
			{report.categories.map((category) => (
				<section key={category.category} className="space-y-2">
					<div>
						<h3 className="font-heading text-sm font-semibold">{category.name}</h3>
						<p className="text-xs text-muted-foreground">标准：{category.standard}</p>
					</div>
					<div className="divide-y divide-border rounded-md border border-border">
						{category.cases.map((item) => (
							<div key={item.id} className="space-y-1.5 px-3 py-2">
								<div className="flex flex-wrap items-center gap-2">
									<QualityStatusTag status={item.status} />
									<span className="text-sm font-medium">{item.title}</span>
									<span className="font-mono text-xs text-muted-foreground">{item.id}</span>
								</div>
								<p className="text-xs text-muted-foreground">
									标准：{item.standard} · 结果：{item.reason}
								</p>
								{item.tests && item.tests.length > 0 ? <CaseTestsDetail tests={item.tests} /> : null}
								{item.status === "failed" && item.evidence ? (
									<pre className="max-h-48 overflow-auto rounded-md bg-muted p-2 font-mono text-xs whitespace-pre-wrap">
										{item.evidence}
									</pre>
								) : null}
								{item.knowledge.length > 0 ? (
									<p className="text-xs text-muted-foreground">
										修复经验：{item.knowledge.map((entry) => entry.file).join("、")}
									</p>
								) : null}
							</div>
						))}
					</div>
				</section>
			))}
		</div>
	);
}

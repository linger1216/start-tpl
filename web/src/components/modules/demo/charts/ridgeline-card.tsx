import { Ridgeline, type RidgelineSeries } from "#/components/ui/ridgeline";

const MONTHS = ["1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"];
const MEANS = [4, 6, 11, 16, 21, 25, 29, 28, 24, 18, 12, 6];

function gaussian(seed: number) {
	let state = seed;
	return () => {
		state = (state * 1103515245 + 12345) % 2147483648;
		const u = state / 2147483648;
		state = (state * 1103515245 + 12345) % 2147483648;
		const v = state / 2147483648;
		return Math.sqrt(-2 * Math.log(u || 1e-9)) * Math.cos(2 * Math.PI * v);
	};
}

const RIDGELINE_SERIES: RidgelineSeries[] = MONTHS.map((label, index) => {
	const next = gaussian(index * 97 + 11);
	const values = Array.from({ length: 60 }, () => MEANS[index] + next() * 3.4);
	return { id: label, label, values };
});

export function RidgelineDarkCard() {
	return (
		<div className="flex min-w-0 flex-col gap-3 rounded-card border border-border bg-ink p-4 text-paper">
			<div className="flex flex-wrap items-start justify-between gap-3">
				<div className="min-w-0 space-y-1">
					<h2 className="font-heading text-[15px] leading-snug font-semibold tracking-[-0.01em] text-paper text-balance">
						Ridgeline 分布图 · 暗色组件
					</h2>
					<p className="text-xs leading-relaxed text-muted-foreground text-pretty">
						12 个月日均气温分布。悬停查看中位数与四分位；聚焦后用上下方向键切换山脊，左右方向键移动游标。
					</p>
				</div>
				<span className="rounded-md border border-border px-2 py-1 text-xs font-medium tracking-wider text-muted-foreground">
					RIDGELINE
				</span>
			</div>
			<div className="min-h-0 min-w-0">
				<Ridgeline series={RIDGELINE_SERIES} label="12 个月日均气温分布" unit="℃" tone="dark" rowHeight={26} />
			</div>
		</div>
	);
}

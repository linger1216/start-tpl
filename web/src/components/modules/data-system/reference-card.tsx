import { useQuery } from "@tanstack/react-query";
import { Link2 } from "lucide-react";

import { Spinner } from "#/components/ui/spinner";
import {
	type DataDeleteImpactTarget,
	DELETE_IMPACT_ACTION_LABELS,
	DELETE_IMPACT_KIND_PATHS,
	dataApi,
} from "#/lib/api/data-system";

/** 详情页的只读引用关系摘要:和删除影响预检共用同一接口。 */
export function DataReferenceCard({ target, id }: { target: DataDeleteImpactTarget; id: string }) {
	const query = useQuery(dataApi.deleteImpact.queryOptions(target, [id]));
	if (query.isPending) {
		return (
			<section className="flex items-center gap-2 rounded-md border border-border px-3 py-2 text-xs text-muted-foreground">
				<Spinner className="size-3.5" />
				正在检查引用关系…
			</section>
		);
	}
	if (query.isError || !query.data) return null;
	const { blockers, effects } = query.data;
	if (blockers.length === 0 && effects.length === 0) {
		return (
			<section className="flex items-center gap-2 rounded-md border border-border px-3 py-2 text-xs text-muted-foreground">
				<Link2 className="size-3.5" />
				引用关系：暂无引用或连带影响
			</section>
		);
	}
	return (
		<section className="space-y-2 rounded-md border border-border px-3 py-2">
			<div className="flex items-center gap-2 text-xs font-semibold tracking-wide text-muted-foreground">
				<Link2 className="size-3.5" />
				引用关系
			</div>
			{blockers.length > 0 ? (
				<div className="space-y-1">
					{blockers.map((group) => (
						<div
							key={`${group.kind}-${group.message}`}
							className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 text-xs"
						>
							<span className="font-medium text-foreground">
								{group.label} · {group.count}
							</span>
							{group.message ? <span className="text-muted-foreground">{group.message}</span> : null}
							{DELETE_IMPACT_KIND_PATHS[group.kind] ? (
								<a
									href={DELETE_IMPACT_KIND_PATHS[group.kind]}
									className="text-primary underline-offset-2 hover:underline"
								>
									去处理
								</a>
							) : null}
						</div>
					))}
				</div>
			) : null}
			{effects.length > 0 ? (
				<ul className="flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground">
					{effects.map((effect) => (
						<li key={`${effect.kind}-${effect.action}`}>
							{effect.label}：{DELETE_IMPACT_ACTION_LABELS[effect.action] ?? effect.action} {effect.count} 条
						</li>
					))}
				</ul>
			) : null}
		</section>
	);
}

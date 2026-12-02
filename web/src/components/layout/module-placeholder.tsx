import { Construction } from "lucide-react";
import { EmptyState } from "#/components/layout/empty-state";
import { PageFrame } from "#/components/layout/page-frame";

/** 尚未迁移到 Go 后端的模块占位。 */
export function ModulePlaceholder({ title }: { title: string }) {
	return (
		<PageFrame>
			<EmptyState
				title={title}
				description="这个模块还在迁移中,稍后开放。"
				icon={<Construction className="size-6" />}
			/>
		</PageFrame>
	);
}

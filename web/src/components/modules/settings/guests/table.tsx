import { actionsColumn, timeColumn } from "#/components/modules/shared/table-kit";
import { ActionButton } from "#/components/ui/action-button";
import { Tag } from "#/components/ui/tag";
import { TagList } from "#/components/ui/tag-list";
import { isShareLinkExpired } from "#/lib/share-link-spec";
import { createAppColumnHelper } from "#/lib/table";
import { formatLocalDate } from "#/lib/time";

/**
 * 访客令牌台账的一行(REST `GET /share-links` 出参)—— 与 `sys_share_link` 的列一一对应
 * (`allowed_paths` 已解析成数组)。`token` 在清单里就带着:行操作「复制链接」要随时拿得到。
 */
export type ShareLinkRow = {
	id: string;
	token: string;
	remark: string;
	allowedPaths: string[];
	expiresAt: string | null;
	status: number;
	createdAt: string | null;
	updatedAt: string | null;
};

/** 三态:启用(在有效期内)/ 停用 / 已过期 —— 表格与详情共用一份折算 */
export function shareLinkStatusOf(row: ShareLinkRow): {
	label: string;
	variant: "secondary" | "outline";
	expired: boolean;
} {
	if (row.status !== 1) return { label: "停用", variant: "outline", expired: false };
	if (isShareLinkExpired(row.expiresAt)) return { label: "已过期", variant: "outline", expired: true };
	return { label: "启用", variant: "secondary", expired: false };
}

const columnHelper = createAppColumnHelper<ShareLinkRow>();

/**
 * 访客令牌台账的列定义 —— 版式对齐用户 / 参数的台账页。
 * 「有效期至」空值显「长期有效」;状态是启用 × 有效期折算出的三态,不是表里的裸 `enabled`。
 */
export function shareLinkColumns({
	onCopyLink,
	onToggle,
	onView,
	onEdit,
	onDelete,
}: {
	onCopyLink: (row: ShareLinkRow) => void;
	onToggle: (row: ShareLinkRow) => void;
	onView: (row: ShareLinkRow) => void;
	onEdit: (row: ShareLinkRow) => void;
	onDelete: (row: ShareLinkRow) => void;
}) {
	return columnHelper.columns([
		columnHelper.accessor("remark", {
			header: "备注",
			sortFn: "text",
			size: 180,
			cell: (ctx) => <span className="text-sm">{ctx.getValue() || "(无备注)"}</span>,
		}),
		columnHelper.accessor("allowedPaths", {
			header: "链接入口",
			size: 220,
			cell: (ctx) => (
				<TagList values={ctx.getValue()} layout="wrap" color="stable" emptyPlaceholder="未配置(使用首页)" />
			),
		}),
		columnHelper.accessor("expiresAt", {
			header: "有效期至",
			size: 130,
			cell: (ctx) => {
				// 存的是 ISO(UTC),给人看要折成本地日期 —— 直接 slice 会差一天
				const value = formatLocalDate(ctx.getValue());
				return <span className="text-xs tabular-nums text-muted-foreground">{value || "长期有效"}</span>;
			},
		}),
		columnHelper.accessor("status", {
			header: "状态",
			size: 96,
			cell: (ctx) => {
				const status = shareLinkStatusOf(ctx.row.original);
				return (
					<Tag variant={status.variant} className={`text-xs${status.expired ? " text-warn-fg" : ""}`}>
						{status.label}
					</Tag>
				);
			},
		}),
		timeColumn<ShareLinkRow>("createdAt", { header: "创建时间", size: 140 }),
		actionsColumn<ShareLinkRow>({
			// 行操作:复制链接 / 启停(页面特有)+ 详情 / 编辑 / 删除
			size: 250,
			extra: (row) => (
				<>
					<ActionButton onClick={() => onCopyLink(row)}>复制链接</ActionButton>
					<ActionButton onClick={() => onToggle(row)}>{row.status === 1 ? "停用" : "启用"}</ActionButton>
				</>
			),
			onView,
			onEdit,
			onDelete,
		}),
	]);
}

import { EyeOff, Plus, Trash2 } from "lucide-react";

import { NAV_ICON_MAP } from "#/components/layout/nav-config";
import type { MenuTreeNode } from "#/components/layout/nav-menu";
import { SortableTree } from "#/components/modules/shared/sortable-tree";
import { ActionIconButton } from "#/components/ui/action-button";
import { Tag } from "#/components/ui/tag";
import { useTreePrefs } from "#/hooks/use-para-prefs";
import { recordIdFromMenuDetailPath } from "#/lib/menu-detail-path";
import { MENU_TYPE } from "#/lib/menu-spec";

/**
 * 菜单树 —— 交互(拖拽 / 折叠 / 选中 / 键盘)全在 `shared/sortable-tree.tsx`,
 * 这里只负责**这一行长什么样**:图标 + 名称 + 参数化/隐藏徽章 + 路径;
 * 行尾操作(新增子菜单 / 删除)交给 `SortableTree` 的 `renderActions`,悬停才显形。
 * 两个回调都是可选的 —— 没有权限就不传,对应动作不渲染;按钮节点不显示「新增子菜单」。
 *
 * 隐藏项(`visible = 0`)照常显示,只是带一个「隐藏」徽标 —— 管理页要能看见它们。
 */
export function SettingsMenusTree({
	tree,
	selectedId,
	dragDisabled,
	draggable = true,
	onSelect,
	onReorder,
	onAddChild,
	onDelete,
}: {
	tree: MenuTreeNode[];
	selectedId: string | null;
	/** 有未保存的修改时禁止重排(否则顺序与详情对不上) */
	dragDisabled?: boolean;
	/** 无排序权限时关闭拖拽把手与键盘换序 */
	draggable?: boolean;
	onSelect: (node: MenuTreeNode) => void;
	/** 把"拖动的节点"落到"目标节点"的前 / 后 */
	onReorder: (draggedId: string, targetId: string, position: "before" | "after") => void;
	/**
	 * 行尾快捷操作(悬停显形、不会顺带选中该行 —— 由 `SortableTree` 统一处理)。
	 * **只有新增 / 删除**:点节点右侧就是编辑面板,行上再放一个「编辑」是冗余的。
	 * 可选:无 `sys:menu:add` / `sys:menu:remove` 时调用方不传。
	 */
	onAddChild?: (node: MenuTreeNode) => void;
	onDelete?: (node: MenuTreeNode) => void;
}) {
	/** 展开态记在参数管理的 `page.tree` 里,下次打开还是这套 */
	const { initialExpandedIds, persist: persistTree } = useTreePrefs("settings.menus");

	return (
		<SortableTree
			initialExpandedIds={initialExpandedIds}
			onExpandedChange={persistTree}
			nodes={tree}
			selectedId={selectedId}
			dragDisabled={dragDisabled}
			draggable={draggable}
			ariaLabel="菜单树"
			searchPlaceholder="搜索菜单名 / 路径 / 权限…"
			searchText={(node) => `${node.name} ${node.path ?? ""} ${node.perm ?? ""}`}
			onSelect={onSelect}
			onReorder={onReorder}
			renderRow={(node) => {
				const Icon = NAV_ICON_MAP[node.icon as keyof typeof NAV_ICON_MAP];
				return (
					<>
						{Icon ? <Icon className="size-3.5 shrink-0 text-muted-foreground" /> : null}
						<span className="min-w-0 flex-1 truncate text-sm">{node.name}</span>
						{Number(node.type) !== MENU_TYPE.BUTTON && recordIdFromMenuDetailPath(node.path) ? (
							<Tag variant="outline" className="px-1.5 text-xs text-primary">
								参数化
							</Tag>
						) : null}
						{Number(node.type) === MENU_TYPE.BUTTON ? (
							<Tag variant="outline" className="px-1.5 text-xs text-hue-violet-fg">
								按钮
							</Tag>
						) : null}
						{Number(node.type) === MENU_TYPE.BUTTON && node.perm ? (
							<span className="max-w-40 truncate font-mono text-xs text-muted-foreground">{node.perm}</span>
						) : null}
						{node.visible === 0 ? (
							<Tag variant="outline" className="gap-1 px-1.5 text-xs text-muted-foreground">
								<EyeOff className="size-3" />
								隐藏
							</Tag>
						) : null}
						{/*
						  ⚠️ 按钮行**不显示 `path`**:按钮的 `path` 是 `#perm/<权限码>` —— 那只是为了让
						  `path`(非空唯一键)有值用的**占位**,给人看毫无意义;而右侧还要放权限码,
						  两个 `max-w-40 truncate` 并排会把名字挤得看不见(实测踩到)。
						  所以:按钮只给「权限码」,不再重复一份 `#perm/…`。
						*/}
						{Number(node.type) === MENU_TYPE.BUTTON ? null : node.path ? (
							<span className="max-w-40 truncate font-mono text-xs text-muted-foreground">{node.path}</span>
						) : (
							<span className="text-xs text-muted-foreground">分组</span>
						)}
					</>
				);
			}}
			renderActions={
				onAddChild || onDelete
					? (node) => {
							const canAddChild = Boolean(onAddChild) && Number(node.type) !== MENU_TYPE.BUTTON;
							if (!canAddChild && !onDelete) return null;
							return (
								<>
									{canAddChild && onAddChild ? (
										<ActionIconButton label={`在「${node.name}」下新增子菜单`} onClick={() => onAddChild(node)}>
											<Plus className="size-3.5" />
										</ActionIconButton>
									) : null}
									{onDelete ? (
										<ActionIconButton tone="danger" label={`删除「${node.name}」`} onClick={() => onDelete(node)}>
											<Trash2 className="size-3.5" />
										</ActionIconButton>
									) : null}
								</>
							);
						}
					: undefined
			}
		/>
	);
}

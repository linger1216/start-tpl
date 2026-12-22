import { Save, Undo2 } from "lucide-react";
import { useEffect, useMemo, useState } from "react";

import type { MenuTreeNode } from "#/components/layout/nav-menu";
import { DetailMeta } from "#/components/modules/shared/detail-dialog";
import { IconPicker } from "#/components/modules/shared/icon-picker";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Switch } from "#/components/ui/switch";
import { recordIdFromMenuDetailPath } from "#/lib/menu-detail-path";
import { asMenuType, MENU_TYPE, MENU_TYPE_META, MENU_TYPES, type MenuType } from "#/lib/menu-spec";
import { PERM_FORMAT } from "#/lib/perm-code";

/** 详情表单的值 */
export type MenuFormValues = {
	name: string;
	path: string;
	icon: string | null;
	visible: boolean;
	/** 1 目录 / 2 菜单 / 3 按钮 */
	type: MenuType;
	/** 权限标识;按钮必填 */
	perm: string;
};

export function menuFormValues(node: MenuTreeNode): MenuFormValues {
	return {
		name: node.name,
		path: node.path ?? "",
		icon: node.icon,
		visible: node.visible !== 0,
		type: asMenuType(node.type),
		perm: node.perm ?? "",
	};
}

type MenuFormErrors = Partial<Record<"name" | "path" | "perm" | "type", string>>;

/** 表单校验(与服务端 validateMenuFields / Update 的约束对齐),返回字段级错误。 */
function validateMenuForm(values: MenuFormValues, childCount: number): MenuFormErrors {
	const errors: MenuFormErrors = {};
	const name = values.name.trim();
	if (!name) errors.name = "菜单名不能为空";
	else if ([...name].length > 128) errors.name = "菜单名不能超过 128 个字符";

	const path = values.path.trim();
	if (!path) errors.path = "路径不能为空:页面填路由,分组可填占位路径如 #group/demo";
	else if ([...path].length > 255) errors.path = "路径不能超过 255 个字符";

	const perm = values.perm.trim();
	if (perm) {
		if ([...perm].length > 64) errors.perm = "权限标识不能超过 64 个字符";
		else if (!PERM_FORMAT.test(perm))
			errors.perm = "权限标识格式不正确,应为 域:资源:动作(如 sys:role:edit 或 sys:role:*)";
	} else if (values.type === MENU_TYPE.BUTTON) {
		errors.perm = "按钮必须填写权限标识,如 sys:role:edit 或 sys:role:*";
	}

	if (values.type === MENU_TYPE.BUTTON && childCount > 0) {
		errors.type = "有子菜单的菜单不能改为按钮";
	}
	return errors;
}

function FieldError({ message }: { message?: string }) {
	if (!message) return null;
	return (
		<p role="alert" className="mt-1 text-xs text-destructive">
			{message}
		</p>
	);
}

/**
 * 右侧「菜单详情」——直接编辑选中节点(名称 / 路径 / 图标 / 是否显示)。
 *
 * 为什么带显式「保存」而不是失焦即存:菜单是全局导航,改一半就想撤回是常态;
 * 显式保存 + `未保存` 徒标,改动范围一目了然。
 *
 * 权限:无 `sys:menu:edit` 时全字段只读并隐藏保存 / 还原;新增类动作按 `sys:menu:add`、
 * 删除按 `sys:menu:remove` 各自控制。
 */
export function SettingsMenusForm({
	node,
	values,
	dirty,
	pending,
	canEdit,
	canAdd,
	canRemove,
	onChange,
	onSave,
	onReset,
	onDelete,
	onAddChild,
	onAddSibling,
}: {
	node: MenuTreeNode | null;
	values: MenuFormValues;
	dirty: boolean;
	pending: boolean;
	canEdit: boolean;
	canAdd: boolean;
	canRemove: boolean;
	onChange: (next: MenuFormValues) => void;
	onSave: () => void;
	onReset: () => void;
	onDelete: () => void;
	onAddChild: () => void;
	onAddSibling: () => void;
}) {
	/** 参数化菜单(path = <前缀>/<记录 id>)→ 关联的记录 id(仅展示用,这里不改) */
	const detailRecordId = recordIdFromMenuDetailPath(node?.path);

	/**
	 * 类型下拉的 `{ value, label }` 列表 —— **同一份**同时喂给 `<Select items>` 和 `<SelectItem>`。
	 *
	 * ⚠️ `items` 不能省:Base UI **不会**从 `<SelectItem>` 子元素收集 label(Radix / shadcn 才会),
	 * 没有 `items` 时触发器兜底画**原始 value**(实测这里画的是 `"2"` 而不是"菜单")。
	 */
	const typeItems = MENU_TYPES.map((code) => ({ value: String(code), label: MENU_TYPE_META[code].label }));

	// 选中节点变了 → 让浏览器把输入框内部状态跟着重置(受控值来自 props,这里只是保持表单"干净")
	const [key, setKey] = useState(node?.id ?? "");
	useEffect(() => {
		setKey(node?.id ?? "");
	}, [node?.id]);

	const errors = useMemo(() => (node ? validateMenuForm(values, node.children.length) : {}), [values, node]);
	const hasErrors = Object.keys(errors).length > 0;

	if (!node) {
		return (
			<div className="flex h-full min-h-40 items-center justify-center rounded-md border border-dashed border-border text-sm text-muted-foreground">
				左侧选一个菜单,这里直接改它的名称 / 路径 / 图标
			</div>
		);
	}

	return (
		<div key={key} className="space-y-3">
			<div className="flex items-center justify-between gap-2">
				<div className="min-w-0">
					<div className="truncate text-sm font-medium text-foreground">{node.name}</div>
				</div>
				<div className="flex shrink-0 items-center gap-2">
					{!canEdit ? <span className="text-xs text-muted-foreground">只读</span> : null}
					{dirty ? <span className="text-xs text-warn-fg">未保存</span> : null}
				</div>
			</div>

			{!canEdit ? <Alert variant="info">当前账号只有查看权限,不能修改菜单配置。</Alert> : null}

			<DetailRow label="名称">
				<Input
					value={values.name}
					aria-label="菜单名称"
					aria-invalid={Boolean(errors.name)}
					disabled={!canEdit}
					className="h-8 text-sm"
					onChange={(event) => onChange({ ...values, name: event.target.value })}
				/>
				<FieldError message={errors.name} />
			</DetailRow>

			<DetailRow label="类型">
				<Select
					items={typeItems}
					value={String(values.type)}
					disabled={!canEdit}
					onValueChange={(next) => onChange({ ...values, type: asMenuType(next) })}
				>
					<SelectTrigger className="h-8 text-sm" aria-label="菜单类型" aria-invalid={Boolean(errors.type)}>
						<SelectValue />
					</SelectTrigger>
					<SelectContent>
						{typeItems.map((item) => (
							<SelectItem key={item.value} value={item.value}>
								{item.label}
							</SelectItem>
						))}
					</SelectContent>
				</Select>
				<FieldError message={errors.type} />
				<p className="text-xs mt-2 text-muted-foreground">{MENU_TYPE_META[values.type].hint}</p>
			</DetailRow>

			<DetailRow label="权限标识">
				<Input
					value={values.perm}
					aria-label="权限标识"
					aria-invalid={Boolean(errors.perm)}
					disabled={!canEdit}
					placeholder="如 sys:role:edit"
					className="h-8 font-mono text-xs"
					onChange={(event) => onChange({ ...values, perm: event.target.value })}
				/>
				<FieldError message={errors.perm} />
				<p className="text-xs mt-2 text-muted-foreground">
					格式为 <code className="font-mono">域:资源:动作</code>,三段小写(如{" "}
					<code className="font-mono">sys:role:edit</code>),支持整段 <code className="font-mono">*</code> 通配(如{" "}
					<code className="font-mono">sys:role:*</code>)。按钮必须填写,目录 / 菜单可空。
				</p>
			</DetailRow>

			{detailRecordId ? (
				<div className="rounded-md border border-primary/30 bg-primary/5 px-2.5 py-2 text-xs text-muted-foreground">
					这是<span className="mx-0.5 font-medium text-primary">参数化菜单</span>:点它会打开记录
					<span className="mx-0.5 font-mono text-foreground">{detailRecordId}</span>
					的明细页。关联由对应的业务页维护,这里只展示。
				</div>
			) : null}

			<DetailRow label="路径">
				<Input
					value={values.path}
					aria-label="菜单路径"
					aria-invalid={Boolean(errors.path)}
					disabled={!canEdit}
					placeholder="页面填路由如 /archive/cases;分组可填占位路径如 #group/demo"
					className="h-8 font-mono text-xs"
					onChange={(event) => onChange({ ...values, path: event.target.value })}
				/>
				<FieldError message={errors.path} />
				<p className="text-xs mt-2 text-muted-foreground">
					路径必填且全局唯一:页面填路由如 <code className="font-mono">/archive/cases</code>
					,分组可填占位路径如 <code className="font-mono">#group/demo</code>。
				</p>
			</DetailRow>

			<DetailRow label="图标">
				<IconPicker
					value={values.icon}
					onChange={(next) => onChange({ ...values, icon: next })}
					disabled={!canEdit}
					className="h-8"
				/>
			</DetailRow>

			<DetailRow label="在侧边栏显示">
				<Switch
					aria-label="在侧边栏显示"
					checked={values.visible}
					disabled={!canEdit}
					onCheckedChange={(next) => onChange({ ...values, visible: next })}
				/>
			</DetailRow>

			{node ? <DetailMeta meta={{ createdAt: node.createdAt, updatedAt: node.updatedAt, id: node.id }} /> : null}

			{/* 动作行(三棵树统一):左 = 新增类,右 = 保存 / 还原 / 删除 —— 保存下面不再有别的东西 */}
			{canAdd || canEdit || canRemove ? (
				<div className="flex flex-wrap items-center justify-between gap-2 pt-1">
					<div className="flex flex-wrap items-center gap-2">
						{canAdd ? (
							<>
								<ActionButton disabled={pending} onClick={onAddSibling}>
									新增同级
								</ActionButton>
								{node.type !== MENU_TYPE.BUTTON ? (
									<ActionButton disabled={pending} onClick={onAddChild}>
										新增子节点
									</ActionButton>
								) : null}
							</>
						) : null}
					</div>
					<div className="flex flex-wrap items-center gap-2">
						{canEdit ? (
							<>
								<Button
									size="sm"
									disabled={pending || !dirty}
									onClick={() => {
										if (hasErrors) return;
										onSave();
									}}
								>
									<Save className="size-3.5" />
									{pending ? "保存中…" : "保存"}
								</Button>
								<Button variant="outline" size="sm" disabled={pending || !dirty} onClick={onReset}>
									<Undo2 className="size-3.5" />
									还原
								</Button>
							</>
						) : null}
						{/* 删除这种"记录级"危险动作推到最右、离保存远一点 */}
						{canRemove ? (
							<ActionButton tone="danger" disabled={pending} onClick={onDelete}>
								删除
							</ActionButton>
						) : null}
					</div>
				</div>
			) : null}
		</div>
	);
}

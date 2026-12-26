import { useEffect, useState } from "react";

import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import {
	DIALOG_FIT,
	Dialog,
	DialogBody,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Label } from "#/components/ui/label";
import type { QualityCategoryItem } from "#/lib/api/quality";

export function QualityRunDialog({
	open,
	onOpenChange,
	categories,
	pending,
	onConfirm,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	categories: QualityCategoryItem[];
	pending: boolean;
	onConfirm: (categories: string[]) => void;
}) {
	const [selected, setSelected] = useState<Set<string>>(() => new Set());

	useEffect(() => {
		if (!open) return;
		setSelected(new Set(categories.map((category) => category.category)));
	}, [open, categories]);

	const allSelected = categories.length > 0 && selected.size === categories.length;

	function toggleAll(checked: boolean) {
		setSelected(checked ? new Set(categories.map((category) => category.category)) : new Set());
	}

	function toggleCategory(key: string, checked: boolean) {
		setSelected((prev) => {
			const next = new Set(prev);
			if (checked) next.add(key);
			else next.delete(key);
			return next;
		});
	}

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (!pending) onOpenChange(next);
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-lg`}>
				<DialogHeader>
					<DialogTitle>运行测试</DialogTitle>
					<DialogDescription>
						按类别运行对应的测试用例与质量检查项；全量约需 1 分钟，运行期间可关闭弹窗，结果保存在运行记录里。
					</DialogDescription>
				</DialogHeader>
				<DialogBody className="space-y-2">
					<div className="flex items-center gap-2 rounded-md border border-border px-3 py-2">
						<Checkbox
							id="quality-run-all"
							checked={allSelected}
							onCheckedChange={(checked) => toggleAll(checked === true)}
						/>
						<Label htmlFor="quality-run-all" className="text-sm font-medium">
							全部类别
						</Label>
					</div>
					{categories.map((category) => {
						const id = `quality-run-${category.category}`;
						return (
							<div key={category.category} className="flex items-start gap-2 rounded-md border border-border px-3 py-2">
								<Checkbox
									id={id}
									checked={selected.has(category.category)}
									onCheckedChange={(checked) => toggleCategory(category.category, checked === true)}
								/>
								<div className="min-w-0">
									<Label htmlFor={id} className="text-sm font-medium">
										{category.name}（{category.inventoryTotal ?? 0} 条测试用例）
									</Label>
									<p className="text-xs leading-5 text-muted-foreground">
										标准：{category.standard} · 含 {category.total} 项质量检查项
									</p>
								</div>
							</div>
						);
					})}
				</DialogBody>
				<DialogFooter>
					<Button variant="outline" onClick={() => onOpenChange(false)} disabled={pending}>
						取消
					</Button>
					<Button disabled={pending || selected.size === 0} onClick={() => onConfirm(Array.from(selected))}>
						{pending ? "启动中…" : "开始运行"}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}

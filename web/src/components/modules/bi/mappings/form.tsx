import { type FormEvent, useMemo, useState } from "react";

import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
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
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
import { useStableKeys } from "#/hooks/use-stable-keys";
import type { GroupMappingInput, GroupMappingRow, GroupMappingRule } from "#/lib/api/bi";
import { MappingExtractPanel } from "./extract-panel";

type MappingRuleDraft = {
	source: string;
	target: string;
};

type MappingFormValues = {
	name: string;
	share: boolean;
	status: boolean;
	rules: MappingRuleDraft[];
};

function emptyMappingForm(): MappingFormValues {
	return { name: "", share: false, status: true, rules: [{ source: "", target: "" }] };
}

function mappingToForm(row: GroupMappingRow): MappingFormValues {
	return {
		name: row.name,
		share: row.share === 1,
		status: row.status === 1,
		rules:
			row.config.length > 0
				? row.config.map((rule) => ({ source: rule.source, target: rule.target }))
				: [{ source: "", target: "" }],
	};
}

type TargetGroupPreview = {
	target: string;
	sources: string[];
};

function groupRulesByTarget(rules: MappingRuleDraft[]): TargetGroupPreview[] {
	const groups = new Map<string, { target: string; sources: string[]; seen: Set<string> }>();
	for (const rule of rules) {
		const target = rule.target.trim();
		const source = rule.source.trim();
		if (!target || !source) continue;
		let group = groups.get(target);
		if (!group) {
			group = { target, sources: [], seen: new Set() };
			groups.set(target, group);
		}
		if (!group.seen.has(source)) {
			group.seen.add(source);
			group.sources.push(source);
		}
	}
	return Array.from(groups.values()).map(({ target, sources }) => ({ target, sources }));
}

/** 分组映射新建 / 编辑弹窗:可从数据源字段提取去重值批量填入规则,并按目标值分组预览。 */
export function BiGroupMappingForm({
	editing,
	pending,
	error,
	onCancel,
	onSubmit,
}: {
	editing: GroupMappingRow | null;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSubmit: (input: GroupMappingInput) => void;
}) {
	const [values, setValues] = useState<MappingFormValues>(() =>
		editing ? mappingToForm(editing) : emptyMappingForm(),
	);
	const [localError, setLocalError] = useState<string | null>(null);
	const ruleKeys = useStableKeys(values.rules.length, "bi-mapping-rule");

	const existingSources = useMemo(
		() => new Set(values.rules.map((rule) => rule.source.trim()).filter(Boolean)),
		[values.rules],
	);

	/** 提取面板回填规则:首条规则还是空行时直接替换，否则追加到末尾。 */
	function applyExtractedRules(rules: MappingRuleDraft[]) {
		if (rules.length === 0) return;
		setLocalError(null);
		setValues((previous) => {
			const onlyBlankRule =
				previous.rules.length === 1 && !previous.rules[0].source.trim() && !previous.rules[0].target.trim();
			return {
				...previous,
				rules: onlyBlankRule ? rules : [...previous.rules, ...rules],
			};
		});
	}

	function updateRule(index: number, patch: Partial<MappingRuleDraft>) {
		setLocalError(null);
		setValues((previous) => ({
			...previous,
			rules: previous.rules.map((rule, ruleIndex) => (ruleIndex === index ? { ...rule, ...patch } : rule)),
		}));
	}

	function submit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (pending) return;
		setLocalError(null);
		const name = values.name.trim();
		if (!name) {
			setLocalError("请填写分组映射名称");
			return;
		}
		const config: GroupMappingRule[] = [];
		for (const [index, rule] of values.rules.entries()) {
			const source = rule.source.trim();
			const target = rule.target.trim();
			if (!source) {
				setLocalError(`第 ${index + 1} 条映射的源值不能为空`);
				return;
			}
			if (!target) {
				setLocalError(`第 ${index + 1} 条映射的目标值不能为空`);
				return;
			}
			config.push({ source, target });
		}
		onSubmit({ name, config, share: values.share ? 1 : 0, status: values.status ? 1 : 0 });
	}

	const grouped = useMemo(() => groupRulesByTarget(values.rules), [values.rules]);
	const displayError = localError ?? error;

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !pending) onCancel();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-3xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">
						{editing ? `编辑分组映射 · ${editing.name}` : "新增分组映射"}
					</DialogTitle>
					<DialogDescription>
						把分组字段里的原始取值(source)归并到统一目标值(target),指标按此映射汇总;同目标值的源值会归到一行。
					</DialogDescription>
				</DialogHeader>

				<form className="contents" onSubmit={submit}>
					<DialogBody className="flex flex-col gap-2 pr-1">
						<DetailRow label="名称" htmlFor="bi-mapping-name" align="center">
							<Input
								id="bi-mapping-name"
								value={values.name}
								className="h-8 text-sm"
								placeholder="如 区域归并…"
								autoComplete="off"
								maxLength={128}
								onChange={(event) => {
									setLocalError(null);
									setValues((previous) => ({ ...previous, name: event.target.value }));
								}}
							/>
						</DetailRow>
						<DetailRow label="共享" align="center" hint="共享后其他有权限的用户可在指标配置中引用该映射。">
							<Switch
								aria-label="共享分组映射"
								checked={values.share}
								label={values.share ? "已共享" : "私有"}
								onCheckedChange={(next) => setValues((previous) => ({ ...previous, share: next }))}
							/>
						</DetailRow>
						<DetailRow label="状态" align="center" hint="停用后不再作为新指标配置的候选。">
							<Switch
								aria-label="启用分组映射"
								checked={values.status}
								label={values.status ? "启用" : "停用"}
								onCheckedChange={(next) => setValues((previous) => ({ ...previous, status: next }))}
							/>
						</DetailRow>

						<MappingExtractPanel existingSources={existingSources} onFillRules={applyExtractedRules} />

						<div className="space-y-2">
							<div className="flex flex-wrap items-center justify-between gap-2">
								<Label className="text-xs">映射规则（源值 → 目标值）</Label>
								<ActionButton
									onClick={() => {
										setLocalError(null);
										setValues((previous) => ({ ...previous, rules: [...previous.rules, { source: "", target: "" }] }));
									}}
								>
									新增规则
								</ActionButton>
							</div>

							{values.rules.length === 0 ? (
								<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
									还没有映射规则。可以保存为空映射,之后再补。
								</p>
							) : (
								<div className="space-y-1.5">
									{values.rules.map((rule, index) => (
										<div key={ruleKeys[index]} className="flex flex-wrap items-center gap-1.5">
											<Input
												aria-label={`第 ${index + 1} 条映射的源值`}
												value={rule.source}
												placeholder="源值…"
												className="h-8 min-w-0 flex-1 text-sm"
												maxLength={191}
												onChange={(event) => updateRule(index, { source: event.target.value })}
											/>
											<span aria-hidden="true" className="text-xs text-muted-foreground">
												→
											</span>
											<Input
												aria-label={`第 ${index + 1} 条映射的目标值`}
												value={rule.target}
												placeholder="目标值…"
												className="h-8 min-w-0 flex-1 text-sm"
												maxLength={191}
												onChange={(event) => updateRule(index, { target: event.target.value })}
											/>
											<ActionButton
												tone="danger"
												aria-label={`删除第 ${index + 1} 条映射`}
												onClick={() => {
													setLocalError(null);
													setValues((previous) => ({
														...previous,
														rules: previous.rules.filter((_, ruleIndex) => ruleIndex !== index),
													}));
												}}
											>
												删除
											</ActionButton>
										</div>
									))}
								</div>
							)}
						</div>

						<div className="space-y-2 rounded-md border border-border bg-muted/25 p-2.5">
							<div className="flex flex-wrap items-center justify-between gap-2">
								<span className="text-xs font-medium text-muted-foreground">按目标分组预览</span>
								<span className="text-xs tabular-nums text-muted-foreground">{grouped.length} 个目标</span>
							</div>
							{grouped.length === 0 ? (
								<p className="text-xs text-muted-foreground">同时填写源值与目标值后,这里按目标值汇总展示。</p>
							) : (
								<div className="space-y-1.5">
									{grouped.map((group) => (
										<div key={group.target} className="flex flex-wrap items-center gap-1.5">
											<Tag variant="random" hashKey={group.target} className="font-medium">
												{group.target}
											</Tag>
											<span aria-hidden="true" className="text-xs text-muted-foreground">
												←
											</span>
											{group.sources.map((source) => (
												<Tag key={`${group.target}-${source}`} variant="outline">
													{source}
												</Tag>
											))}
										</div>
									))}
								</div>
							)}
						</div>
					</DialogBody>

					{displayError ? (
						<Alert variant="danger" title={localError ? "请先补全映射规则" : "保存失败"} className="mx-1 shrink-0">
							{displayError}
						</Alert>
					) : null}

					<DialogFooter>
						<Button type="button" variant="ghost" disabled={pending} onClick={onCancel}>
							取消
						</Button>
						<Button type="submit" loading={pending}>
							{editing ? "保存" : "创建"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}

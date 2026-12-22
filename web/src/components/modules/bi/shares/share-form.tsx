import { useQuery } from "@tanstack/react-query";
import { type FormEvent, useMemo, useState } from "react";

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
import { MultiSelect, type MultiSelectOption } from "#/components/ui/multi-select";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { sessionQueryOptions } from "#/lib/api/auth";
import { biApi, type CreateShareInput, type SharePermission, type ShareRow, type ShareTargetType } from "#/lib/api/bi";
import { apiTables } from "#/lib/api/trpc-compat";
import {
	isShareTargetType,
	SHARE_PERMISSION_OPTIONS,
	SHARE_TARGET_TYPE_OPTIONS,
	sharePermissionHint,
	shareTargetTypeLabel,
	shareUserLabel,
} from "./model";
import { ShareTargetTypeTag } from "./shared";

type ManagedResourceOption = { value: string; label: string };

function managedResourceOptions(
	rows: Array<{ id: string; name: string; canManage: boolean; status: number }> | undefined,
): ManagedResourceOption[] {
	return (rows ?? [])
		.filter((row) => row.canManage && row.status === 1)
		.map((row) => ({ value: row.id, label: row.name }));
}

/**
 * 发起分享 / 继续转发弹窗。
 *
 * - 新建:选目标类型 → 选自己有管理权且已启用的资源 → 选接收人 → 定转发权限;
 * - 转发(`parent` 非空):目标由父分享固定,只需选接收人与权限,`parentShareId` 随提交带上。
 */
export function BiShareForm({
	parent,
	pending,
	error,
	onResetError,
	onCancel,
	onSubmit,
}: {
	/** 继续转发时的父分享(收到的分享行);为空表示新建分享 */
	parent: ShareRow | null;
	pending: boolean;
	error: string | null;
	onResetError?: () => void;
	onCancel: () => void;
	onSubmit: (input: CreateShareInput) => void;
}) {
	const parentType = parent && isShareTargetType(parent.targetType) ? parent.targetType : null;
	const [targetType, setTargetType] = useState<ShareTargetType>(() => parentType ?? "METRIC");
	const [targetId, setTargetId] = useState("");
	const [toUserIds, setToUserIds] = useState<string[]>([]);
	const [permission, setPermission] = useState<SharePermission>("ALLOW");
	const [localError, setLocalError] = useState<string | null>(null);

	const sessionQuery = useQuery(sessionQueryOptions());
	const meId = sessionQuery.data?.id ?? null;
	const usersQuery = useQuery(apiTables.user.list.queryOptions());
	const metricsQuery = useQuery({
		...biApi.metrics.all.queryOptions({ scope: "all" }),
		enabled: !parent && targetType === "METRIC",
	});
	const sheetsQuery = useQuery({
		...biApi.sheets.all.queryOptions({ scope: "all" }),
		enabled: !parent && targetType === "SHEET",
	});
	const reportsQuery = useQuery({
		...biApi.reports.all.queryOptions({ scope: "all" }),
		enabled: !parent && targetType === "REPORT",
	});

	const userOptions: MultiSelectOption[] = useMemo(
		() =>
			(usersQuery.data ?? [])
				.filter((user) => user.status === 1 && user.id !== meId)
				.map((user) => {
					const label = user.name?.trim() || user.email || "未命名用户";
					const email = user.email?.trim() ?? "";
					return {
						value: user.id,
						label,
						hint: email && email !== label ? email : undefined,
					};
				}),
		[usersQuery.data, meId],
	);

	const resourceOptions = useMemo(() => {
		const rows =
			targetType === "SHEET" ? sheetsQuery.data : targetType === "REPORT" ? reportsQuery.data : metricsQuery.data;
		return managedResourceOptions(rows);
	}, [targetType, metricsQuery.data, sheetsQuery.data, reportsQuery.data]);
	const resourcePending =
		targetType === "SHEET"
			? sheetsQuery.isPending
			: targetType === "REPORT"
				? reportsQuery.isPending
				: metricsQuery.isPending;
	const resourceError =
		targetType === "SHEET"
			? sheetsQuery.isError
			: targetType === "REPORT"
				? reportsQuery.isError
				: metricsQuery.isError;

	const selectedResource = resourceOptions.find((option) => option.value === targetId);
	const resourceTypeLabel = shareTargetTypeLabel(targetType);

	function changeShareTargetType(next: unknown) {
		if (!isShareTargetType(String(next))) return;
		setTargetType(next as ShareTargetType);
		setTargetId("");
		setLocalError(null);
		onResetError?.();
	}

	function resourceHintText(): string {
		if (resourceError) return `读取可分享的${resourceTypeLabel}失败，请稍后重试。`;
		if (resourcePending) return `正在读取可分享的${resourceTypeLabel}…`;
		if (resourceOptions.length === 0) return `还没有可分享的${resourceTypeLabel}：先创建并启用，且需由你管理。`;
		return `仅列出由你管理且已启用的${resourceTypeLabel}。`;
	}

	function resourceTriggerText(): string {
		if (selectedResource) return selectedResource.label;
		if (targetId) return `未找到资源（${targetId.slice(0, 8)}…）`;
		return `选择${resourceTypeLabel}`;
	}

	function submitShareForm(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (pending) return;
		setLocalError(null);
		if (!parent) {
			if (!isShareTargetType(targetType)) {
				setLocalError("请选择目标类型");
				return;
			}
			if (!targetId) {
				setLocalError(`请选择要分享的${resourceTypeLabel}`);
				return;
			}
		} else if (!isShareTargetType(parent.targetType) || !parent.targetId) {
			setLocalError("父分享的目标资源不可用，无法继续转发");
			return;
		}
		if (toUserIds.length === 0) {
			setLocalError("请至少选择一位接收人");
			return;
		}
		onSubmit({
			targetType: parent ? (parent.targetType as ShareTargetType) : targetType,
			targetId: parent ? parent.targetId : targetId,
			toUserIds,
			permission,
			...(parent ? { parentShareId: parent.id } : {}),
		});
	}

	const displayError = localError ?? error;

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !pending) onCancel();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">
						{parent ? `转发「${parent.targetName.trim() || "资源"}」` : "发起分享"}
					</DialogTitle>
					<DialogDescription>
						{parent
							? "把这条收到的分享继续转发给其他同事；仅当分享人允许二次转发时可操作。"
							: "把指标、报表或报告按指定权限分享给同事，对方会收到站内通知。"}
					</DialogDescription>
				</DialogHeader>

				<form className="contents" onSubmit={submitShareForm}>
					<DialogBody className="flex flex-col gap-1 pr-1">
						{parent ? (
							<>
								<DetailRow label="目标类型" align="center">
									<ShareTargetTypeTag value={parent.targetType} />
								</DetailRow>
								<DetailRow label="目标名称" align="center">
									<span className="block truncate text-sm font-medium text-foreground">
										{parent.targetName.trim() || "资源已删除"}
									</span>
								</DetailRow>
								<DetailRow label="转发来源" align="center">
									<span className="text-sm text-foreground">
										{shareUserLabel(parent.fromUser) || "分享人"}
										<span className="ml-2 text-xs text-muted-foreground">
											原分享{parent.permission === "ALLOW" ? "允许" : "不允许"}二次转发
										</span>
									</span>
								</DetailRow>
							</>
						) : (
							<>
								<DetailRow label="目标类型" htmlFor="bi-share-target-type" align="center">
									<Select value={targetType} onValueChange={changeShareTargetType}>
										<SelectTrigger id="bi-share-target-type" className="h-8 w-full min-w-0">
											<SelectValue>{shareTargetTypeLabel(targetType)}</SelectValue>
										</SelectTrigger>
										<SelectContent alignItemWithTrigger={false} align="start">
											{SHARE_TARGET_TYPE_OPTIONS.map((option) => (
												<SelectItem key={option.value} value={option.value}>
													{option.label}
												</SelectItem>
											))}
										</SelectContent>
									</Select>
								</DetailRow>
								<DetailRow label="目标资源" htmlFor="bi-share-target-id" align="center" hint={resourceHintText()}>
									<Select
										value={targetId}
										onValueChange={(next) => {
											setTargetId(String(next ?? ""));
											setLocalError(null);
											onResetError?.();
										}}
									>
										<SelectTrigger
											id="bi-share-target-id"
											className="h-8 w-full min-w-0"
											disabled={resourcePending || resourceError || resourceOptions.length === 0}
										>
											<SelectValue>{resourceTriggerText()}</SelectValue>
										</SelectTrigger>
										<SelectContent alignItemWithTrigger={false} align="start">
											{resourceOptions.map((option) => (
												<SelectItem key={option.value} value={option.value}>
													{option.label}
												</SelectItem>
											))}
										</SelectContent>
									</Select>
								</DetailRow>
							</>
						)}

						<DetailRow
							label="接收人（可多选）"
							hint={
								usersQuery.isPending
									? "正在读取用户列表…"
									: usersQuery.isError
										? "读取用户列表失败，请关闭弹窗后重试。"
										: "可搜索姓名或邮箱；同一资源已分享过的接收人会跳过。"
							}
						>
							<div className="flex h-56 flex-col">
								<MultiSelect
									options={userOptions}
									value={toUserIds}
									onChange={(next) => {
										setToUserIds(next);
										setLocalError(null);
										onResetError?.();
									}}
									fill
									placeholder="搜索姓名 / 邮箱…"
									emptyText={usersQuery.isError ? "用户列表读取失败" : "没有匹配的用户"}
								/>
							</div>
						</DetailRow>

						<DetailRow
							label="转发权限"
							htmlFor="bi-share-permission"
							align="center"
							hint={sharePermissionHint(permission)}
						>
							<Select
								value={permission}
								onValueChange={(next) => {
									const value = String(next ?? "");
									if (value === "ALLOW" || value === "DENY") setPermission(value);
								}}
							>
								<SelectTrigger id="bi-share-permission" className="h-8 w-full min-w-0">
									<SelectValue>
										{SHARE_PERMISSION_OPTIONS.find((option) => option.value === permission)?.label ?? "允许二次转发"}
									</SelectValue>
								</SelectTrigger>
								<SelectContent alignItemWithTrigger={false} align="start">
									{SHARE_PERMISSION_OPTIONS.map((option) => (
										<SelectItem key={option.value} value={option.value}>
											{option.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</DetailRow>
					</DialogBody>

					{displayError ? (
						<Alert variant="danger" title="无法完成分享" className="mx-1 shrink-0">
							{displayError}
						</Alert>
					) : null}

					<DialogFooter>
						<Button type="button" variant="ghost" disabled={pending} onClick={onCancel}>
							取消
						</Button>
						<Button type="submit" loading={pending}>
							{parent ? "继续转发" : "发起分享"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}

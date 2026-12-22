import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";

import { PasswordInput } from "#/components/modules/shared/password-input";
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
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
import { biApi, type DataSourceRow, type DataSourceUpdateInput, type ExternalDataSourceType } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import {
	DATA_SOURCE_TYPE_OPTIONS,
	isInternalDataSourceType,
	isSourceRefInvalid,
	sourceRefSummary,
	sourceTypeLabel,
} from "../shared";

export type DataSourceFormValues = {
	name: string;
	sourceType: ExternalDataSourceType;
	host: string;
	port: string;
	database: string;
	username: string;
	password: string;
	share: boolean;
	status: boolean;
};

function emptyDataSourceForm(): DataSourceFormValues {
	return {
		name: "",
		sourceType: "mysql",
		host: "",
		port: "3306",
		database: "",
		username: "",
		password: "",
		share: false,
		status: true,
	};
}

function dataSourceToForm(row: DataSourceRow): DataSourceFormValues {
	return {
		name: row.name,
		sourceType: row.sourceType === "postgresql" ? "postgresql" : "mysql",
		host: row.connection.host,
		port: String(row.connection.port),
		database: row.connection.database,
		username: row.connection.username,
		password: "",
		share: row.share === 1,
		status: row.status === 1,
	};
}

function validateConnection(values: DataSourceFormValues): string | null {
	if (!values.host.trim()) return "请填写主机地址";
	const portText = values.port.trim();
	if (!/^\d+$/.test(portText)) return "端口需为 1–65535 的整数";
	const port = Number(portText);
	if (!Number.isInteger(port) || port < 1 || port > 65535) return "端口需为 1–65535 的整数";
	if (!values.database.trim()) return "请填写数据库名";
	if (!values.username.trim()) return "请填写用户名";
	return null;
}

/**
 * BI 数据源新建 / 编辑弹窗。
 *
 * 编辑时密码留空表示沿用已保存的密码;弹窗内可直接「测试连接」,
 * 把后端返回的具体失败原因与排查提示展示在按钮下方,不必先保存再试。
 */
export function BiDataSourceForm({
	editing,
	pending,
	error,
	onCancel,
	onSubmit,
}: {
	editing: DataSourceRow | null;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSubmit: (input: DataSourceUpdateInput) => void;
}) {
	const isReferenced = Boolean(editing?.refId);
	const [values, setValues] = useState<DataSourceFormValues>(() =>
		editing ? dataSourceToForm(editing) : emptyDataSourceForm(),
	);
	const [localError, setLocalError] = useState<string | null>(null);
	const [testError, setTestError] = useState<string | null>(null);
	const probeMutation = useMutation(biApi.dataSources.probe.mutationOptions());

	function updateConnection(patch: Partial<DataSourceFormValues>) {
		setValues((previous) => ({ ...previous, ...patch }));
		setLocalError(null);
		setTestError(null);
		probeMutation.reset();
	}

	function updateMeta(patch: Partial<DataSourceFormValues>) {
		setValues((previous) => ({ ...previous, ...patch }));
		setLocalError(null);
	}

	function changeSourceType(next: ExternalDataSourceType) {
		const previousDefault = values.sourceType === "mysql" ? "3306" : "5432";
		const nextDefault = next === "mysql" ? "3306" : "5432";
		const port = values.port.trim();
		updateConnection({
			sourceType: next,
			port: port === "" || port === previousDefault ? nextDefault : values.port,
		});
	}

	function runProbe() {
		if (isReferenced || probeMutation.isPending) return;
		setTestError(null);
		const connectionError = validateConnection(values);
		if (connectionError) {
			setTestError(connectionError);
			return;
		}
		probeMutation.mutate({
			id: editing?.id,
			sourceType: values.sourceType,
			connection: {
				host: values.host.trim(),
				port: Number(values.port.trim()),
				database: values.database.trim(),
				username: values.username.trim(),
				password: values.password,
			},
		});
	}

	function submit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (pending) return;
		setLocalError(null);
		const name = values.name.trim();
		if (!name) {
			setLocalError("请填写数据源名称");
			return;
		}
		if (isReferenced && editing) {
			onSubmit({
				name,
				sourceType: editing.sourceType,
				share: values.share ? 1 : 0,
				status: values.status ? 1 : 0,
			});
			return;
		}
		const connectionError = validateConnection(values);
		if (connectionError) {
			setLocalError(connectionError);
			return;
		}
		onSubmit({
			name,
			sourceType: values.sourceType,
			connection: {
				host: values.host.trim(),
				port: Number(values.port.trim()),
				database: values.database.trim(),
				username: values.username.trim(),
				password: values.password,
			},
			share: values.share ? 1 : 0,
			status: values.status ? 1 : 0,
		});
	}

	const displayError = localError ?? error;
	const probeFailure = testError ?? (probeMutation.isError ? toApiError(probeMutation.error).message : null);
	const probeResult = probeMutation.data;
	const refInvalid = editing ? isSourceRefInvalid(editing.refName) : false;
	const description =
		isReferenced && editing
			? isInternalDataSourceType(editing.sourceType)
				? "该数据源为数据系统的内置数据集，仅可修改名称、共享与状态；字段与来源由数据系统统一维护。"
				: "该数据源引用数据系统的数据库连接，仅可修改名称、共享与状态；真实连接由数据系统统一维护。"
			: "配置外部 MySQL / PostgreSQL 数据库连接。凭据仅用于服务端读取表结构与查询数据，接口不回显已保存的密码。";

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !pending) onCancel();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">{editing ? `编辑数据源 · ${editing.name}` : "新增数据源"}</DialogTitle>
					<DialogDescription>{description}</DialogDescription>
				</DialogHeader>

				<form className="contents" onSubmit={submit}>
					<DialogBody className="flex flex-col gap-1 pr-1">
						<DetailRow label="名称" htmlFor="bi-source-name" align="center">
							<Input
								id="bi-source-name"
								value={values.name}
								className="h-8 text-sm"
								placeholder="如 订单业务库…"
								autoComplete="off"
								maxLength={128}
								onChange={(event) => updateMeta({ name: event.target.value })}
							/>
						</DetailRow>
						{isReferenced && editing ? (
							<>
								<DetailRow label="引用来源">
									<span className="flex flex-wrap items-center gap-1.5">
										<span className={refInvalid ? "text-xs font-medium text-warn-fg" : "text-sm text-foreground"}>
											{sourceRefSummary(editing.refName)}
										</span>
										<Tag variant="outline" className="text-xs">
											{sourceTypeLabel(editing.sourceType)}
										</Tag>
									</span>
								</DetailRow>
								{refInvalid ? (
									<Alert variant="warn" title="引用已失效" className="mb-1">
										引用的数据系统资源已不存在，该数据源无法读取字段；请删除后重新从数据系统导入。
									</Alert>
								) : null}
							</>
						) : null}
						{!isReferenced ? (
							<>
								<DetailRow label="类型" htmlFor="bi-source-type" align="center">
									<Select
										value={values.sourceType}
										onValueChange={(next) => changeSourceType(next === "postgresql" ? "postgresql" : "mysql")}
									>
										<SelectTrigger id="bi-source-type" className="h-8 w-full min-w-0">
											<SelectValue>{sourceTypeLabel(values.sourceType)}</SelectValue>
										</SelectTrigger>
										<SelectContent alignItemWithTrigger={false} align="start">
											{DATA_SOURCE_TYPE_OPTIONS.map((option) => (
												<SelectItem key={option.value} value={option.value}>
													{option.label}
												</SelectItem>
											))}
										</SelectContent>
									</Select>
								</DetailRow>
								<DetailRow label="主机" htmlFor="bi-source-host" align="center">
									<Input
										id="bi-source-host"
										value={values.host}
										className="h-8 font-mono text-xs"
										placeholder="如 10.0.0.12 或 db.example.com"
										autoComplete="off"
										translate="no"
										spellCheck={false}
										maxLength={255}
										onChange={(event) => updateConnection({ host: event.target.value })}
									/>
								</DetailRow>
								<DetailRow label="端口" htmlFor="bi-source-port" align="center">
									<Input
										id="bi-source-port"
										type="number"
										inputMode="numeric"
										min={1}
										max={65535}
										value={values.port}
										className="h-8 max-w-40 text-sm tabular-nums"
										onChange={(event) => updateConnection({ port: event.target.value })}
									/>
								</DetailRow>
								<DetailRow label="数据库" htmlFor="bi-source-database" align="center">
									<Input
										id="bi-source-database"
										value={values.database}
										className="h-8 font-mono text-xs"
										placeholder="数据库名…"
										autoComplete="off"
										translate="no"
										spellCheck={false}
										maxLength={128}
										onChange={(event) => updateConnection({ database: event.target.value })}
									/>
								</DetailRow>
								<DetailRow label="用户名" htmlFor="bi-source-username" align="center">
									<Input
										id="bi-source-username"
										value={values.username}
										className="h-8 font-mono text-xs"
										placeholder="只读账号…"
										autoComplete="off"
										translate="no"
										spellCheck={false}
										maxLength={128}
										onChange={(event) => updateConnection({ username: event.target.value })}
									/>
								</DetailRow>
								<DetailRow
									label="密码"
									htmlFor="bi-source-password"
									align="center"
									hint={
										editing ? "留空表示不修改;接口不会回显已保存的密码。" : "接口不会回显密码;数据库无密码时可留空。"
									}
								>
									<PasswordInput
										id="bi-source-password"
										value={values.password}
										className="h-8 text-sm"
										placeholder={editing ? "留空表示不修改" : "数据库密码"}
										autoComplete="new-password"
										maxLength={255}
										onChange={(event) => updateConnection({ password: event.target.value })}
									/>
								</DetailRow>
							</>
						) : null}
						<DetailRow label="共享" align="center" hint="共享后其他有权限的用户可在数据源列表与指标配置中引用它。">
							<Switch
								aria-label="共享数据源"
								checked={values.share}
								label={values.share ? "已共享" : "私有"}
								onCheckedChange={(next) => updateMeta({ share: next })}
							/>
						</DetailRow>
						<DetailRow label="状态" align="center" hint="停用后不再作为新配置的候选,已有配置不受影响。">
							<Switch
								aria-label="启用数据源"
								checked={values.status}
								label={values.status ? "启用" : "停用"}
								onCheckedChange={(next) => updateMeta({ status: next })}
							/>
						</DetailRow>

						{!isReferenced ? (
							<>
								<div className="mt-1 flex flex-wrap items-center gap-2 rounded-md border border-border bg-muted/25 px-3 py-2">
									<Button
										type="button"
										variant="outline"
										size="sm"
										loading={probeMutation.isPending}
										onClick={runProbe}
									>
										测试连接
									</Button>
									<span className="text-xs text-muted-foreground">
										{editing
											? "使用当前表单内容测试；密码留空时沿用已保存的密码。"
											: "保存前先验证主机、端口、账号与密码是否可用。"}
									</span>
								</div>

								{probeFailure ? (
									<Alert variant="danger" title="测试连接失败">
										{probeFailure}
									</Alert>
								) : null}
								{probeResult ? (
									probeResult.ok ? (
										<Alert variant="success" title={`连接成功 · ${probeResult.elapsedMs} ms`}>
											{probeResult.message || "数据库可正常连接。"}
										</Alert>
									) : (
										<Alert variant="danger" title={`连接失败 · ${probeResult.elapsedMs} ms`}>
											{probeResult.message || "无法连接数据库。"}
											<span className="mt-1 block text-xs text-muted-foreground">
												请检查主机、端口、数据库名、用户名与密码,并确认当前服务所在网络可访问该数据库。
											</span>
										</Alert>
									)
								) : null}
							</>
						) : null}
					</DialogBody>

					{displayError ? (
						<Alert variant="danger" title="保存失败" className="mx-1 shrink-0">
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

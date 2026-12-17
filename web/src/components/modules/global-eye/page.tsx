import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Play, Video } from "lucide-react";
import { useMemo, useState } from "react";

import { EmptyState } from "#/components/layout/empty-state";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { GlobalEyePlayer } from "#/components/modules/global-eye/player";
import { findGlobalEyeNode, GlobalEyeTree, type GlobalEyeTreeNode } from "#/components/modules/global-eye/tree";
import { Button } from "#/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "#/components/ui/card";
import { DetailRow } from "#/components/ui/detail-row";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Spinner } from "#/components/ui/spinner";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { toApiError, toastApiError } from "#/lib/api/error";
import { useTRPC } from "#/lib/api/trpc-compat";

/** 数据局页签的固定标识,避免与全球眼账户用户名冲突。 */
const DATA_BUREAU_TAB = "__data_bureau__";

/** 常见字段的中文名;没登记的字段直接显示原始 key */
const FIELD_LABELS: Record<string, string> = {
	channelName: "通道名称",
	name: "名称",
	resourceId: "资源编号",
	channelId: "通道 ID",
	isOnline: "在线状态",
	status: "状态",
	gbId: "国标编号",
	channelType: "通道类型",
	ptzType: "云台类型",
	orgName: "所属组织",
	orgCode: "组织编码",
	deviceName: "所属设备",
	deviceCode: "设备编码",
	deviceId: "设备 ID",
	address: "安装地址",
	longitude: "经度",
	latitude: "纬度",
	nodeType: "节点类型",
	parentId: "上级 ID",
	id: "ID",
	createTime: "创建时间",
	updateTime: "更新时间",
};

/** 展示顺序:重要的在前,其余按平台原顺序 */
const FIELD_ORDER = [
	"channelName",
	"name",
	"resourceId",
	"channelId",
	"isOnline",
	"status",
	"gbId",
	"channelType",
	"ptzType",
	"orgName",
	"orgCode",
	"deviceName",
	"deviceCode",
	"deviceId",
	"address",
	"longitude",
	"latitude",
	"nodeType",
	"parentId",
	"id",
	"createTime",
	"updateTime",
];

const KIND_LABEL = { org: "组织", device: "设备", channel: "通道" } as const;

/** 取有内容的字段,按展示顺序排好 */
function describeFields(raw: Record<string, unknown>) {
	const keys = Object.keys(raw);
	const ordered = [...FIELD_ORDER.filter((key) => key in raw), ...keys.filter((key) => !FIELD_ORDER.includes(key))];
	return ordered
		.filter((key) => {
			const value = raw[key];
			if (value === null || value === undefined || value === "") return false;
			if (Array.isArray(value) && value.length === 0) return false;
			if (typeof value === "object" && value && Object.keys(value).length === 0) return false;
			return true;
		})
		.map((key) => ({ key, label: FIELD_LABELS[key] ?? key, value: raw[key] }));
}

function FieldValue({ name, value }: { name: string; value: unknown }) {
	if (name === "isOnline") {
		const online = value === true || value === 1 || value === "1" || String(value).toLowerCase() === "true";
		return online ? (
			<Tag className="border-transparent bg-hue-teal-soft text-hue-teal-fg">在线</Tag>
		) : (
			<Tag variant="outline" className="text-muted-foreground">
				离线
			</Tag>
		);
	}
	if (typeof value === "boolean") return <>{value ? "是" : "否"}</>;
	if (typeof value === "object") return <span className="break-all font-mono text-xs">{JSON.stringify(value)}</span>;
	const text = String(value);
	return <span className={/(id|code)$/i.test(name) ? "break-all font-mono text-xs" : "break-all"}>{text}</span>;
}

/**
 * 全球眼 / 数据局视频 —— 页签切换账户或数据局点位,左侧选通道/点位,右侧看信息并播放。
 * 全球眼树重建较慢,服务端有缓存;页头「刷新」会绕过缓存并重新登录。
 */
export function GlobalEyeVideoPage() {
	const trpc = useTRPC();
	const queryClient = useQueryClient();
	const accountsQuery = useQuery(trpc.globalEye.accounts.queryOptions({}, { retry: 0 }));
	const accounts = useMemo(() => accountsQuery.data ?? [], [accountsQuery.data]);
	const [tabState, setTabState] = useState("");
	const activeTab =
		tabState === DATA_BUREAU_TAB || accounts.some((item) => item.username === tabState)
			? tabState
			: (accounts[0]?.username ?? DATA_BUREAU_TAB);
	const isDataBureau = activeTab === DATA_BUREAU_TAB;

	const accountTreeQuery = useQuery(
		trpc.globalEye.channelTree.queryOptions(
			{ account: activeTab },
			{ enabled: !isDataBureau && activeTab !== "", retry: 0, staleTime: 30_000 },
		),
	);
	const tree = useMemo<GlobalEyeTreeNode[]>(() => accountTreeQuery.data ?? [], [accountTreeQuery.data]);

	const bureauResourcesQuery = useQuery(
		trpc.dataBureau.resources.queryOptions({}, { enabled: isDataBureau, retry: 0, staleTime: 30_000 }),
	);
	const bureauNodes = useMemo<GlobalEyeTreeNode[]>(
		() =>
			(bureauResourcesQuery.data ?? []).map((item, index) => ({
				id: item.id,
				parentId: null,
				name: item.name,
				sort: index,
				kind: "channel",
				online: null,
				raw: { name: item.name, resourceId: item.id },
				depth: 0,
				children: [],
			})),
		[bureauResourcesQuery.data],
	);
	const displayTree = isDataBureau ? bureauNodes : tree;

	const [refreshing, setRefreshing] = useState(false);
	const [selectedId, setSelectedId] = useState<string | null>(null);
	const [playing, setPlaying] = useState(false);
	const selected = selectedId ? findGlobalEyeNode(displayTree, selectedId) : null;
	const isChannel = selected?.kind === "channel";
	const fields = useMemo(() => (selected ? describeFields(selected.raw) : []), [selected]);

	const streamScheme = typeof window !== "undefined" && window.location.protocol === "https:" ? "HLS_HTTPS" : "HLS";
	const accountStreamQuery = useQuery(
		trpc.globalEye.streamUrl.queryOptions(
			{ account: activeTab, channelId: selected?.id ?? "", scheme: streamScheme },
			{ enabled: !isDataBureau && playing && isChannel, retry: 0 },
		),
	);
	const bureauStreamQuery = useQuery(
		trpc.dataBureau.streamUrl.queryOptions(
			{ resourceId: selected?.id ?? "" },
			{ enabled: isDataBureau && playing && isChannel, retry: 0 },
		),
	);
	const streamQuery = isDataBureau ? bureauStreamQuery : accountStreamQuery;
	const activeTreeIsPending = isDataBureau ? bureauResourcesQuery.isPending : accountTreeQuery.isPending;
	const activeTreeIsError = isDataBureau ? bureauResourcesQuery.isError : accountTreeQuery.isError;
	const activeTreeError = isDataBureau ? bureauResourcesQuery.error : accountTreeQuery.error;

	async function refresh() {
		setRefreshing(true);
		try {
			if (isDataBureau) {
				await bureauResourcesQuery.refetch();
				return;
			}
			if (!activeTab) return;
			const data = await queryClient.fetchQuery(
				trpc.globalEye.channelTree.queryOptions({ account: activeTab, refresh: true }),
			);
			queryClient.setQueryData(trpc.globalEye.channelTree.queryOptions({ account: activeTab }).queryKey, data);
		} catch (error) {
			toastApiError(error);
		} finally {
			setRefreshing(false);
		}
	}

	function switchTab(next: string) {
		setTabState(next);
		setSelectedId(null);
		setPlaying(false);
	}

	return (
		<PageFrame>
			<PageHeader
				title="全球眼视频"
				description="按页签切换全球眼账户与数据局点位;选择通道后在右侧看信息并播放。"
				actions={<RefreshButton busy={refreshing} onClick={() => void refresh()} />}
			/>

			{accountsQuery.isPending ? (
				<div className="flex flex-1 flex-col items-center justify-center gap-3 text-center">
					<Spinner size="lg" />
					<p className="text-xs text-muted-foreground">正在加载账户…</p>
				</div>
			) : (
				<>
					{accountsQuery.isError ? (
						<div className="flex flex-col items-start gap-3 rounded-md border border-destructive/40 bg-destructive/5 px-3 py-4">
							<p className="text-sm text-destructive">{toApiError(accountsQuery.error).message}</p>
							<Button size="sm" variant="outline" onClick={() => void accountsQuery.refetch()}>
								重试
							</Button>
						</div>
					) : null}
					<Tabs value={activeTab} onValueChange={switchTab} className="flex min-h-0 flex-1 flex-col">
						<TabsList className="shrink-0">
							{accounts.map((item) => (
								<TabsTrigger key={item.username} value={item.username}>
									{item.username}
								</TabsTrigger>
							))}
							<TabsTrigger value={DATA_BUREAU_TAB}>数据局</TabsTrigger>
						</TabsList>
						<TabsContent value={activeTab} className="flex min-h-0 flex-1 flex-col">
							<div className="grid min-h-96 flex-1 gap-4 lg:grid-cols-[30rem_minmax(0,1fr)]">
								<Card className="flex min-h-0 flex-col gap-3">
									<CardHeader className="flex-row items-center justify-between gap-2">
										<CardTitle className="flex items-center gap-2">
											<Video className="size-4 text-muted-foreground" />
											{isDataBureau ? "数据局点位" : "通道树"}
										</CardTitle>
									</CardHeader>
									<CardContent className="flex min-h-0 flex-1 flex-col gap-2">
										{activeTreeIsPending ? (
											<div className="flex flex-1 flex-col items-center justify-center gap-3 text-center">
												<Spinner size="lg" />
												<p className="text-xs text-muted-foreground">
													{isDataBureau ? "正在加载数据局点位…" : "正在加载通道树…(首次较慢,请稍候)"}
												</p>
											</div>
										) : activeTreeIsError ? (
											<div className="flex flex-col items-start gap-3 rounded-md border border-destructive/40 bg-destructive/5 px-3 py-4">
												<p className="text-sm text-destructive">{toApiError(activeTreeError).message}</p>
												<Button size="sm" variant="outline" disabled={refreshing} onClick={() => void refresh()}>
													强制刷新
												</Button>
											</div>
										) : isDataBureau && bureauNodes.length === 0 ? (
											<EmptyState
												bare
												icon={<Video className="size-5" />}
												title="没有配置数据局点位"
												description="请在 .env.local 的 DATA_BUREAU_RESOURCES 中配置 名称:编号,多个点位用逗号分隔。"
											/>
										) : (
											<GlobalEyeTree
												nodes={displayTree}
												selectedId={selectedId}
												showStatus={!isDataBureau}
												onSelect={(node) => {
													setSelectedId(node.id);
													setPlaying(false);
												}}
											/>
										)}
									</CardContent>
								</Card>

								<Card className="flex min-h-0 flex-col">
									<CardHeader className="flex-row items-center justify-between gap-3 border-b border-border">
										<div className="min-w-0">
											<CardTitle className="truncate text-base">
												{selected ? selected.name : isDataBureau ? "点位信息" : "通道信息"}
											</CardTitle>
											<p className="mt-0.5 truncate font-mono text-xs text-muted-foreground">
												{selected
													? `${isDataBureau ? "点位" : KIND_LABEL[selected.kind]} · ${selected.id}`
													: isDataBureau
														? "从左侧选择一个点位"
														: "从左侧选择一个通道"}
											</p>
										</div>
										{isChannel ? (
											<div className="flex shrink-0 items-center gap-2">
												{!isDataBureau ? (
													selected?.online ? (
														<Tag className="border-transparent bg-hue-teal-soft text-hue-teal-fg">在线</Tag>
													) : (
														<Tag variant="outline" className="text-muted-foreground">
															离线
														</Tag>
													)
												) : null}
												{playing ? (
													<Button variant="outline" size="sm" onClick={() => setPlaying(false)}>
														停止
													</Button>
												) : (
													<Button size="sm" onClick={() => setPlaying(true)}>
														<Play className="size-3.5" />
														播放
													</Button>
												)}
											</div>
										) : null}
									</CardHeader>

									<CardContent className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto pt-4">
										{playing && isChannel ? (
											<div className="aspect-video shrink-0 overflow-hidden rounded-md border border-border bg-black">
												{streamQuery.isPending ? (
													<div className="grid h-full place-items-center text-sm text-muted-foreground">正在取流…</div>
												) : streamQuery.isError ? (
													<div className="flex h-full flex-col items-center justify-center gap-3 px-4 text-center">
														<p className="text-sm text-destructive">{toApiError(streamQuery.error).message}</p>
														<Button size="sm" variant="outline" onClick={() => void streamQuery.refetch()}>
															重试
														</Button>
													</div>
												) : streamQuery.data ? (
													<GlobalEyePlayer
														url={streamQuery.data.url}
														httpPlayerUrl={isDataBureau ? null : (accountStreamQuery.data?.httpPlayerUrl ?? null)}
														onRetry={() => void streamQuery.refetch()}
													/>
												) : null}
											</div>
										) : null}

										{selected ? (
											<div className="overflow-hidden rounded-md border border-border">
												{fields.map((field, index) => (
													<DetailRow
														key={field.key}
														label={field.label}
														className={index > 0 ? "border-t border-border px-3" : "px-3"}
													>
														<FieldValue name={field.key} value={field.value} />
													</DetailRow>
												))}
											</div>
										) : (
											<EmptyState
												bare
												icon={<Video className="size-5" />}
												title={isDataBureau ? "选择一个点位" : "选择一个通道"}
												description={
													isDataBureau
														? "在左侧列表点一个点位即可查看信息并播放。"
														: "在左侧展开组织与设备,点一个通道即可查看信息并播放。"
												}
											/>
										)}
									</CardContent>
								</Card>
							</div>
						</TabsContent>
					</Tabs>
				</>
			)}
		</PageFrame>
	);
}

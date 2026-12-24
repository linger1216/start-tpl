import { useMutation, useQuery } from "@tanstack/react-query";
import { MapPin, Pencil, RefreshCw, Trash2, X } from "lucide-react";
import { type ReactNode, useEffect, useState } from "react";
import { toast } from "sonner";

import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { ActionButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { SkeletonDetail } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { Textarea } from "#/components/ui/textarea";
import { useHasPerm } from "#/hooks/use-perms";
import { toApiError } from "#/lib/api/error";
import {
	GIS_KIND_LABEL,
	type GisBuilding,
	type GisCommunity,
	type GisDetail,
	type GisGrid,
	type GisKind,
	type GisPoi,
	type GisVillage,
	gisApi,
} from "#/lib/api/gis";
import { formatCoordinate, parseBoundaryPolygons } from "#/lib/geo";
import { formatLocalDateTime } from "#/lib/time";
import { cn } from "#/lib/utils";
import type { GisDetailTarget, GisMapEditState } from "./types";

type Draft = {
	name: string;
	regionXq: string;
	jiedao: string;
	typeName: string;
	source: string;
	addressesText: string;
	aliasText: string;
	gridName: string;
	gridCode: string;
	regionJw: string;
	kind: string;
	level: string;
	code: string;
	parentCode: string;
	ztype: string;
	areaMeters: string;
	uid: string;
	buildingNo: string;
	communityName: string;
	villageName: string;
	exttype: string;
};

function lines(value: string) {
	return value
		.split(/\r?\n/)
		.map((item) => item.trim())
		.filter(Boolean);
}

function text(value: string | null | undefined) {
	return value ?? "";
}

function joinList(values: string[] | null | undefined) {
	if (!values || values.length === 0) return "—";
	return values.join("、");
}

function effectiveGridKind(row: GisGrid) {
	if (row.kind === "消防网格") return "消防网格";
	return row.level === 1 || row.kind === "片区网格" ? "片区网格" : "责任网格";
}

function effectiveGridLevel(row: GisGrid) {
	if (row.kind === "消防网格") return 2;
	return row.level === 1 || row.kind === "片区网格" ? 1 : 2;
}

function coordinate(lng: number | null | undefined, lat: number | null | undefined) {
	if (lng == null || lat == null) return "—";
	return `${formatCoordinate(lng)}, ${formatCoordinate(lat)}`;
}

function buildDraft(item: GisDetail, kind: GisKind): Draft {
	const base: Draft = {
		name: "",
		regionXq: "",
		jiedao: "",
		typeName: "",
		source: "",
		addressesText: "",
		aliasText: "",
		gridName: "",
		gridCode: "",
		regionJw: "",
		kind: "",
		level: "",
		code: "",
		parentCode: "",
		ztype: "",
		areaMeters: "",
		uid: "",
		buildingNo: "",
		communityName: "",
		villageName: "",
		exttype: "",
	};
	if (kind === "grid") {
		const row = item as GisGrid;
		return {
			...base,
			name: text(row.name),
			kind: effectiveGridKind(row),
			level: String(effectiveGridLevel(row)),
			code: text(row.code),
			parentCode: text(row.parentCode),
			jiedao: text(row.jiedao),
			ztype: text(row.ztype),
			areaMeters: row.areaMeters == null ? "" : String(row.areaMeters),
		};
	}
	if (kind === "community") {
		const row = item as GisCommunity;
		return {
			...base,
			name: text(row.name),
			regionXq: text(row.regionXq),
			jiedao: text(row.jiedao),
			typeName: text(row.typeName),
			source: text(row.source),
			addressesText: (row.addresses ?? []).join("\n"),
			aliasText: (row.alias ?? []).join("\n"),
			gridName: text(row.gridName),
			gridCode: text(row.gridCode),
			regionJw: text(row.regionJw),
		};
	}
	if (kind === "building") {
		const row = item as GisBuilding;
		return {
			...base,
			uid: text(row.uid),
			buildingNo: text(row.buildingNo),
			typeName: text(row.typeName),
			gridName: text(row.gridName),
			gridCode: text(row.gridCode),
			communityName: text(row.communityName),
			villageName: text(row.villageName),
			name: text(row.buildingNo) || text(row.uid),
		};
	}
	if (kind === "poi") {
		const row = item as GisPoi;
		return {
			...base,
			name: text(row.name),
			typeName: text(row.typeName),
			exttype: text(row.exttype),
			jiedao: text(row.jiedao),
			regionJw: text(row.regionJw),
			gridName: text(row.gridName),
			gridCode: text(row.gridCode),
			addressesText: (row.addresses ?? []).join("\n"),
			aliasText: (row.alias ?? []).join("\n"),
		};
	}
	const row = item as GisVillage;
	return {
		...base,
		name: text(row.name),
		jiedao: text(row.jiedao),
		typeName: text(row.typeName),
		source: text(row.source),
		addressesText: (row.addresses ?? []).join("\n"),
		aliasText: (row.alias ?? []).join("\n"),
		gridName: text(row.gridName),
		gridCode: text(row.gridCode),
		regionJw: text(row.regionJw),
	};
}

function buildPayload(
	kind: GisKind,
	draft: Draft,
	detail: GisDetail,
	mapEdit: GisMapEditState | null,
): Record<string, unknown> {
	const geometry = mapEdit?.geometry ?? "";
	const lng = mapEdit?.lng ?? undefined;
	const lat = mapEdit?.lat ?? undefined;
	const geometryFields = kind === "poi" ? {} : { geometry };
	if (kind === "grid") {
		const area = draft.areaMeters.trim() === "" ? undefined : Number(draft.areaMeters);
		return {
			kind: draft.kind,
			level: Number(draft.level) || 1,
			code: draft.code,
			name: draft.name.trim(),
			parentCode: draft.parentCode,
			jiedao: draft.jiedao,
			ztype: draft.ztype,
			areaMeters: Number.isFinite(area) ? area : undefined,
			centerLng: lng,
			centerLat: lat,
			attrs: (detail as GisGrid).attrs ?? undefined,
			...geometryFields,
		};
	}
	if (kind === "community") {
		return {
			name: draft.name.trim(),
			regionXq: draft.regionXq,
			jiedao: draft.jiedao,
			typeName: draft.typeName.trim() || "community",
			source: draft.source,
			addresses: lines(draft.addressesText),
			alias: lines(draft.aliasText),
			gridName: draft.gridName,
			gridCode: draft.gridCode,
			regionJw: draft.regionJw,
			centerLng: lng,
			centerLat: lat,
			...geometryFields,
		};
	}
	if (kind === "building") {
		return {
			uid: draft.uid.trim(),
			buildingNo: draft.buildingNo,
			typeName: draft.typeName.trim() || "building",
			gridName: draft.gridName,
			gridCode: draft.gridCode,
			communityName: draft.communityName,
			villageName: draft.villageName,
			centerLng: lng,
			centerLat: lat,
			...geometryFields,
		};
	}
	if (kind === "poi") {
		return {
			name: draft.name,
			typeName: draft.typeName,
			exttype: draft.exttype,
			jiedao: draft.jiedao,
			regionJw: draft.regionJw,
			gridName: draft.gridName,
			gridCode: draft.gridCode,
			addresses: lines(draft.addressesText),
			alias: lines(draft.aliasText),
			lng,
			lat,
			pointX: (detail as GisPoi).pointX ?? undefined,
			pointY: (detail as GisPoi).pointY ?? undefined,
		};
	}
	return {
		name: draft.name.trim(),
		jiedao: draft.jiedao,
		typeName: draft.typeName.trim() || "village",
		source: draft.source,
		addresses: lines(draft.addressesText),
		alias: lines(draft.aliasText),
		gridName: draft.gridName,
		gridCode: draft.gridCode,
		regionJw: draft.regionJw,
		centerLng: lng,
		centerLat: lat,
		...geometryFields,
	};
}

type EditField = { field: keyof Draft; label: string; type?: "number"; min?: number; max?: number };

const EDIT_FIELDS: Record<GisKind, EditField[]> = {
	grid: [
		{ field: "name", label: "名称" },
		{ field: "code", label: "编码" },
		{ field: "jiedao", label: "街镇" },
		{ field: "kind", label: "网格类型" },
		{ field: "level", label: "层级", type: "number", min: 1, max: 3 },
		{ field: "parentCode", label: "上级编码" },
		{ field: "ztype", label: "细分类型" },
		{ field: "areaMeters", label: "面积(平方米)" },
	],
	community: [
		{ field: "name", label: "名称" },
		{ field: "regionXq", label: "接口小区名" },
		{ field: "jiedao", label: "街镇" },
		{ field: "typeName", label: "类型" },
		{ field: "source", label: "来源" },
		{ field: "gridName", label: "网格名称" },
		{ field: "gridCode", label: "网格编码" },
		{ field: "regionJw", label: "居委会" },
	],
	building: [
		{ field: "uid", label: "UID" },
		{ field: "buildingNo", label: "楼栋编号" },
		{ field: "typeName", label: "类型" },
		{ field: "communityName", label: "所属小区" },
		{ field: "villageName", label: "所属村" },
		{ field: "gridName", label: "网格名称" },
		{ field: "gridCode", label: "网格编码" },
	],
	poi: [
		{ field: "name", label: "名称" },
		{ field: "typeName", label: "分类" },
		{ field: "exttype", label: "要素类型" },
		{ field: "jiedao", label: "街镇" },
		{ field: "regionJw", label: "居委会" },
		{ field: "gridName", label: "网格名称" },
		{ field: "gridCode", label: "网格编码" },
	],
	village: [
		{ field: "name", label: "名称" },
		{ field: "jiedao", label: "街镇" },
		{ field: "typeName", label: "类型" },
		{ field: "source", label: "来源" },
		{ field: "gridName", label: "网格名称" },
		{ field: "gridCode", label: "网格编码" },
		{ field: "regionJw", label: "村委会" },
	],
};

const EDIT_TEXTAREAS: Record<GisKind, Array<{ field: keyof Draft; label: string }>> = {
	grid: [],
	community: [
		{ field: "addressesText", label: "地址" },
		{ field: "aliasText", label: "别名" },
	],
	building: [],
	poi: [
		{ field: "addressesText", label: "地址" },
		{ field: "aliasText", label: "别名" },
	],
	village: [
		{ field: "addressesText", label: "地址" },
		{ field: "aliasText", label: "别名" },
	],
};

function orDash(value: string | null | undefined) {
	return value || "—";
}

function geometryText(hasGeometry: boolean) {
	return hasGeometry ? "已有面数据" : "无面数据";
}

function updatedText(value: string) {
	return formatLocalDateTime(value) || "—";
}

function detailFields(kind: GisKind, detail: GisDetail): Array<{ label: string; value: ReactNode }> {
	if (kind === "grid") {
		const row = detail as GisGrid;
		return [
			{ label: "类型", value: effectiveGridKind(row) },
			{ label: "层级", value: `${effectiveGridLevel(row)} 级` },
			{ label: "编码", value: row.code },
			{ label: "街镇", value: orDash(row.jiedao) },
			{ label: "细分类型", value: orDash(row.ztype) },
			{ label: "上级编码", value: orDash(row.parentCode) },
			{
				label: "面积",
				value: row.areaMeters == null ? "—" : `${Math.round(row.areaMeters).toLocaleString()} ㎡`,
			},
			{ label: "中心坐标", value: coordinate(row.centerLng, row.centerLat) },
			{ label: "几何面", value: geometryText(row.hasGeometry) },
		];
	}
	if (kind === "community") {
		const row = detail as GisCommunity;
		return [
			{ label: "街镇", value: orDash(row.jiedao) },
			{ label: "接口小区名", value: orDash(row.regionXq) },
			{ label: "网格", value: orDash(row.gridName) },
			{ label: "网格编码", value: orDash(row.gridCode) },
			{ label: "居委会", value: orDash(row.regionJw) },
			{ label: "地址", value: joinList(row.addresses) },
			{ label: "别名", value: joinList(row.alias) },
			{ label: "中心坐标", value: coordinate(row.centerLng, row.centerLat) },
			{ label: "几何面", value: geometryText(row.hasGeometry) },
			{ label: "楼栋 / POI", value: `${row.buildingCount} 栋 · ${row.poiCount} 个 POI` },
			{ label: "更新时间", value: updatedText(row.updatedAt) },
		];
	}
	if (kind === "building") {
		const row = detail as GisBuilding;
		return [
			{ label: "楼栋编号", value: orDash(row.buildingNo) },
			{ label: "UID", value: <span className="break-all font-mono text-xs">{row.uid}</span> },
			{ label: "所属小区", value: orDash(row.communityName) },
			{ label: "所属村", value: orDash(row.villageName) },
			{ label: "网格", value: orDash(row.gridName) },
			{ label: "网格编码", value: orDash(row.gridCode) },
			{ label: "类型", value: row.typeName },
			{ label: "中心坐标", value: coordinate(row.centerLng, row.centerLat) },
			{ label: "几何面", value: geometryText(row.hasGeometry) },
			{ label: "更新时间", value: updatedText(row.updatedAt) },
		];
	}
	if (kind === "poi") {
		const row = detail as GisPoi;
		return [
			{ label: "名称", value: orDash(row.name) },
			{ label: "分类", value: orDash(row.typeName) },
			{ label: "要素类型", value: orDash(row.exttype) },
			{ label: "街镇", value: orDash(row.jiedao) },
			{ label: "居委会", value: orDash(row.regionJw) },
			{ label: "网格", value: orDash(row.gridName) },
			{ label: "网格编码", value: orDash(row.gridCode) },
			{ label: "小区", value: orDash(row.communityName) },
			{ label: "村", value: orDash(row.villageName) },
			{ label: "地址", value: joinList(row.addresses) },
			{ label: "别名", value: joinList(row.alias) },
			{ label: "坐标", value: coordinate(row.lng, row.lat) },
			{ label: "平面坐标", value: coordinate(row.pointX, row.pointY) },
			{ label: "UID", value: <span className="break-all font-mono text-xs">{row.uid}</span> },
			{ label: "更新时间", value: updatedText(row.updatedAt) },
		];
	}
	const row = detail as GisVillage;
	return [
		{ label: "街镇", value: orDash(row.jiedao) },
		{ label: "村委会", value: orDash(row.regionJw) },
		{ label: "网格", value: orDash(row.gridName) },
		{ label: "网格编码", value: orDash(row.gridCode) },
		{ label: "地址", value: joinList(row.addresses) },
		{ label: "别名", value: joinList(row.alias) },
		{ label: "中心坐标", value: coordinate(row.centerLng, row.centerLat) },
		{ label: "几何面", value: geometryText(row.hasGeometry) },
		{ label: "POI 数", value: row.poiCount },
		{ label: "更新时间", value: updatedText(row.updatedAt) },
	];
}

type GisDetailPanelProps = {
	target: GisDetailTarget;
	mapEdit: GisMapEditState | null;
	onStartEdit: (detail: GisDetail) => void;
	onStopEdit: () => void;
	onMapEditChange: (patch: Partial<GisMapEditState>) => void;
	onStartPolygon: (useExisting: boolean) => void;
	onStartNewPolygon: () => void;
	onSelectEditPart: (index: number) => void;
	onDeletePart: () => void;
	onFinishPolygon: () => void;
	onUndoRing: () => void;
	onClearGeometry: () => void;
	onLocate: (target: GisDetailTarget) => void;
	onDeleted: (target: GisDetailTarget) => void;
	onSaved: () => void;
	onClose: () => void;
};

export function GisDetailPanel({
	target,
	mapEdit,
	onStartEdit,
	onStopEdit,
	onMapEditChange,
	onStartPolygon,
	onStartNewPolygon,
	onSelectEditPart,
	onDeletePart,
	onFinishPolygon,
	onUndoRing,
	onClearGeometry,
	onLocate,
	onDeleted,
	onSaved,
	onClose,
}: GisDetailPanelProps) {
	const query = useQuery(gisApi.detail.queryOptions(target.kind, target.id));
	const detail = query.data;
	const canEdit = useHasPerm("sys:gis:edit");
	const canCollect = useHasPerm("sys:gis:collect");
	const canRemove = useHasPerm("sys:gis:remove");
	const [editing, setEditing] = useState(false);
	const [draft, setDraft] = useState<Draft | null>(null);
	const [deleting, setDeleting] = useState(false);

	useEffect(() => {
		if (!editing || !detail) return;
		setDraft((previous) => previous ?? buildDraft(detail, target.kind));
	}, [editing, detail, target.kind]);

	const save = useMutation({
		...gisApi.update.mutationOptions(),
		onSuccess: () => {
			toast.success("已保存");
			setEditing(false);
			setDraft(null);
			onStopEdit();
			onSaved();
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	const collect = useMutation({
		...gisApi.collect.mutationOptions(),
		onSuccess: (result) => {
			if (result.ok) toast.success(result.message);
			else toast.warning(result.message);
			onSaved();
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	const remove = useMutation({
		...gisApi.remove.mutationOptions(),
		onSuccess: () => {
			toast.success("已删除");
			setDeleting(false);
			onStopEdit();
			onDeleted(target);
			onSaved();
		},
		onError: (error) => toast.error(toApiError(error).message),
	});

	function startEditing() {
		if (!detail) return;
		setDraft(buildDraft(detail, target.kind));
		setEditing(true);
		onStartEdit(detail);
	}

	function cancelEditing() {
		setEditing(false);
		setDraft(null);
		onStopEdit();
	}

	function submitEdit() {
		if (!detail || !draft) return;
		if (target.kind !== "poi" && target.kind !== "building" && !draft.name.trim()) {
			toast.error("名称不能为空");
			return;
		}
		save.mutate({
			kind: target.kind,
			id: target.id,
			input: buildPayload(target.kind, draft, detail, mapEdit),
		});
	}

	const nameOf = (item: GisDetail) => {
		if (target.kind === "grid") return (item as GisGrid).name;
		if (target.kind === "community") return (item as GisCommunity).name;
		if (target.kind === "building") {
			const row = item as GisBuilding;
			return `${row.communityName ?? ""}${row.buildingNo ?? row.uid}`;
		}
		if (target.kind === "poi") return (item as GisPoi).name || (item as GisPoi).uid;
		return (item as GisVillage).name;
	};

	const coordinateEditor = (labels: [string, string]) =>
		mapEdit ? (
			<>
				<DetailRow label={labels[0]} align="center">
					<Input
						type="number"
						step="0.000001"
						value={mapEdit.lng ?? ""}
						onChange={(event) =>
							onMapEditChange({
								lng: event.target.value === "" ? null : Number(event.target.value),
							})
						}
						className="h-8 text-xs"
					/>
				</DetailRow>
				<DetailRow label={labels[1]} align="center">
					<Input
						type="number"
						step="0.000001"
						value={mapEdit.lat ?? ""}
						onChange={(event) =>
							onMapEditChange({
								lat: event.target.value === "" ? null : Number(event.target.value),
							})
						}
						className="h-8 text-xs"
					/>
				</DetailRow>
			</>
		) : null;

	const editParts = mapEdit && target.kind !== "poi" ? parseBoundaryPolygons(mapEdit.geometry) : [];
	const activePart = mapEdit?.partIndex ?? 0;
	const activePartExists = activePart < editParts.length;

	const mapEditingControls = mapEdit ? (
		<div className="space-y-2 rounded-md border border-border bg-secondary/40 p-2.5">
			<div className="flex flex-wrap items-center gap-2">
				<Button
					type="button"
					size="xs"
					variant={mapEdit.mode === "point" ? "default" : "outline"}
					onClick={() => onMapEditChange({ mode: mapEdit.mode === "point" ? "view" : "point" })}
				>
					<MapPin className="size-3.5" />
					{mapEdit.mode === "point" ? "结束选点" : target.kind === "poi" ? "地图选点" : "地图选中心点"}
				</Button>
				{target.kind !== "poi" ? (
					mapEdit.mode === "polygon" ? (
						<>
							<Button type="button" size="xs" disabled={mapEdit.ring.length < 3} onClick={onFinishPolygon}>
								完成面
							</Button>
							<ActionButton disabled={mapEdit.ring.length === 0} onClick={onUndoRing}>
								撤销上一点
							</ActionButton>
							<ActionButton onClick={() => onMapEditChange({ mode: "view", ring: [] })}>取消画面</ActionButton>
						</>
					) : (
						<>
							<Button type="button" size="xs" variant="outline" onClick={onStartNewPolygon}>
								新增面
							</Button>
							{editParts.length > 0 ? (
								<>
									<Button type="button" size="xs" variant="outline" onClick={() => onStartPolygon(true)}>
										编辑当前面
									</Button>
									<Button type="button" size="xs" variant="outline" onClick={() => onStartPolygon(false)}>
										重画当前面
									</Button>
									<ActionButton tone="danger" onClick={onDeletePart}>
										删除当前面
									</ActionButton>
								</>
							) : null}
							{mapEdit.geometry.trim() ? (
								<ActionButton tone="danger" onClick={onClearGeometry}>
									清除全部面
								</ActionButton>
							) : null}
						</>
					)
				) : null}
			</div>
			{target.kind !== "poi" && mapEdit.mode !== "polygon" && editParts.length > 0 ? (
				<div className="flex flex-wrap items-center gap-1.5">
					<span className="text-[11px] text-muted-foreground">选择要改的面</span>
					{editParts.map((part, index) => (
						<button
							key={`${part.outer[0]?.[0] ?? 0}:${part.outer[0]?.[1] ?? 0}:${part.outer.length}`}
							type="button"
							aria-pressed={index === activePart}
							onClick={() => onSelectEditPart(index)}
							className={cn(
								"rounded-full border px-2 py-0.5 text-[11px] transition-colors",
								index === activePart
									? "border-primary/30 bg-primary font-medium text-primary-foreground"
									: "border-border bg-card text-muted-foreground hover:bg-secondary hover:text-foreground",
							)}
						>
							面 {index + 1}
						</button>
					))}
				</div>
			) : null}
			<p className="text-[11px] leading-4 text-muted-foreground">
				{mapEdit.mode === "point"
					? "点击地图落点，坐标会写回左侧字段。"
					: mapEdit.mode === "polygon"
						? activePartExists
							? `正在编辑面 ${activePart + 1}：点击地图继续加点，拖动圆点可微调顶点；至少 3 个点后点「完成面」。`
							: "正在新增面：点击地图加点，拖动圆点可微调顶点；至少 3 个点后点「完成面」。"
						: target.kind === "poi"
							? "可点「地图选点」后在地图上重新定位。"
							: editParts.length > 1
								? `共有 ${editParts.length} 个面：点上方面序号或直接点击地图上的面切换，再编辑当前面；修改保存前不会写库。`
								: "可点「编辑当前面」拖动原有顶点/补点，或「新增面」「清空重画」；修改保存前不会写库。"}
			</p>
		</div>
	) : null;
	const body = (() => {
		if (query.isLoading) return <SkeletonDetail />;
		if (query.isError) {
			return (
				<div className="space-y-2 p-4 text-xs text-destructive">
					<p>{toApiError(query.error).message}</p>
					<Button type="button" size="xs" variant="outline" onClick={() => void query.refetch()}>
						重试
					</Button>
				</div>
			);
		}
		if (!detail) return <div className="p-4 text-xs text-muted-foreground">没有找到记录。</div>;

		if (editing && draft) {
			const coordinateLabels: [string, string] = target.kind === "poi" ? ["经度", "纬度"] : ["中心经度", "中心纬度"];
			return (
				<div className="space-y-1">
					{mapEditingControls}
					{EDIT_FIELDS[target.kind].map((item) => (
						<DetailRow key={item.field} label={item.label} align="center">
							<Input
								type={item.type}
								min={item.min}
								max={item.max}
								value={draft[item.field]}
								onChange={(event) => setDraft({ ...draft, [item.field]: event.target.value })}
								className="h-8 text-xs"
							/>
						</DetailRow>
					))}
					{EDIT_TEXTAREAS[target.kind].map((item) => (
						<DetailRow key={item.field} label={item.label} hint="每行一条">
							<Textarea
								value={draft[item.field]}
								rows={3}
								onChange={(event) => setDraft({ ...draft, [item.field]: event.target.value })}
								className="min-h-16 text-xs"
							/>
						</DetailRow>
					))}
					{coordinateEditor(coordinateLabels)}
				</div>
			);
		}

		return (
			<div className="space-y-0.5">
				{detailFields(target.kind, detail).map((field) => (
					<DetailRow key={field.label} label={field.label}>
						{field.value}
					</DetailRow>
				))}
			</div>
		);
	})();
	return (
		<div className="flex min-h-0 flex-1 flex-col">
			<div className="flex items-start justify-between gap-2 border-b border-border p-3">
				<div className="min-w-0 space-y-1">
					<div className="flex items-center gap-2">
						<Tag variant="secondary">{GIS_KIND_LABEL[target.kind]}</Tag>
						<span className="text-[11px] text-muted-foreground">#{target.id}</span>
					</div>
					<div className="truncate text-sm font-medium text-foreground">{detail ? nameOf(detail) : "加载中…"}</div>
				</div>
				<Button type="button" size="icon-sm" variant="ghost" aria-label="关闭详情" onClick={onClose}>
					<X className="size-4" />
				</Button>
			</div>

			<div className="flex flex-wrap items-center gap-2 border-b border-border px-3 py-2">
				{!editing ? (
					<Button type="button" size="xs" variant="outline" onClick={() => onLocate(target)} disabled={!detail}>
						<MapPin className="size-3.5" /> 定位
					</Button>
				) : null}
				{!editing && canCollect && target.kind !== "grid" ? (
					<Button
						type="button"
						size="xs"
						variant="outline"
						disabled={collect.isPending || !detail}
						onClick={() => collect.mutate({ kind: target.kind, id: target.id })}
					>
						<RefreshCw className={collect.isPending ? "size-3.5 animate-spin" : "size-3.5"} />
						{collect.isPending ? "采集中…" : "重新采集"}
					</Button>
				) : null}
				{!editing && canEdit && detail ? (
					<Button type="button" size="xs" variant="outline" onClick={startEditing}>
						<Pencil className="size-3.5" /> 编辑
					</Button>
				) : null}
				{!editing && canRemove && detail ? (
					<Button type="button" size="xs" variant="outline" onClick={() => setDeleting(true)}>
						<Trash2 className="size-3.5" /> 删除
					</Button>
				) : null}
				{editing ? (
					<>
						<Button type="button" size="xs" disabled={save.isPending} onClick={submitEdit}>
							{save.isPending ? "保存中…" : "保存"}
						</Button>
						<ActionButton onClick={cancelEditing} disabled={save.isPending}>
							取消
						</ActionButton>
					</>
				) : null}
			</div>

			<div className="min-h-0 flex-1 overflow-y-auto px-3 py-2">{body}</div>

			{detail && target.kind === "grid" ? (
				<div className="border-t border-border px-3 py-2 text-[11px] leading-4 text-muted-foreground">
					网格几何来自一张图网格数据，不支持自动重新采集；可在编辑里手工调整面。
				</div>
			) : null}

			<ConfirmDialog
				open={deleting}
				onOpenChange={setDeleting}
				title={`删除${GIS_KIND_LABEL[target.kind]}`}
				description="删除后记录将从 gis_ 表移除；关联的楼栋/POI 归属会被解除，业务数据不会级联删除。"
				isPending={remove.isPending}
				onConfirm={() => remove.mutate({ kind: target.kind, id: target.id })}
			/>
		</div>
	);
}

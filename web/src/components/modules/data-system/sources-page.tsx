import { Database } from "lucide-react";
import { useState } from "react";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Switch } from "#/components/ui/switch";
import { type DataSource, type DataSourceInput, dataApi, type SourceField } from "#/lib/api/data-system";
import { ConfigBasics, DataEditorDialog, RuleRows, requiredText, ruleRow, uniqueText } from "./editor-kit";
import { type DataEditorProps, DataResourcePage, DataStatus } from "./resource-page";

const emptyField = (): SourceField => ({ key: "", header: "", required: false });

function SourceEditor({ initial, onSave, ...dialog }: DataEditorProps<DataSource, DataSourceInput>) {
	const [config, setConfig] = useState(() => ({
		name: initial?.name ?? "",
		share: initial?.share ?? 0,
		status: initial?.status ?? 1,
		sheet: initial?.config.sheet ?? "",
		headerRow: initial?.config.headerRow ?? 1,
		dataStartRow: initial?.config.dataStartRow ?? 2,
	}));
	const [fields, setFields] = useState(() => (initial?.config.fields ?? [emptyField()]).map(ruleRow));

	function saveSource() {
		const name = requiredText(config.name, "名称");
		const sheet = requiredText(config.sheet, "工作表名称");
		if (!Number.isInteger(config.headerRow) || config.headerRow < 1) throw new Error("表头行必须为正整数");
		if (!Number.isInteger(config.dataStartRow) || config.dataStartRow <= config.headerRow) {
			throw new Error("数据起始行要在表头行之后");
		}
		if (!fields.length) throw new Error("请添加至少一列有效字段");
		const sourceFields = fields.map(({ data }) => ({
			key: requiredText(data.key, "业务键"),
			header: requiredText(data.header, "Excel 表头"),
			required: data.required,
		}));
		uniqueText(
			sourceFields.map(({ key }) => key),
			"业务键",
		);
		uniqueText(
			sourceFields.map(({ header }) => header),
			"Excel 表头",
		);
		onSave({
			name,
			sourceType: "excel",
			status: config.status,
			share: config.share,
			config: { sheet, headerRow: config.headerRow, dataStartRow: config.dataStartRow, fields: sourceFields },
		});
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑数据源" : "新建数据源"}
			description="按 Excel 表头配置要读取的列。业务键供治理规则引用，可以使用中文。"
			onSubmit={saveSource}
		>
			<ConfigBasics
				name={config.name}
				onName={(name) => setConfig({ ...config, name })}
				status={config.status}
				onStatus={(status) => setConfig({ ...config, status })}
				shared={config.share}
				onShared={(share) => setConfig({ ...config, share })}
			/>
			<DetailRow label="工作表" htmlFor="data-source-sheet">
				<Input
					id="data-source-sheet"
					value={config.sheet}
					placeholder="如 房屋"
					maxLength={31}
					onChange={(event) => setConfig({ ...config, sheet: event.target.value })}
				/>
			</DetailRow>
			<DetailRow label="表头行" htmlFor="data-source-header-row">
				<Input
					id="data-source-header-row"
					type="number"
					min={1}
					max={10000}
					value={config.headerRow || ""}
					onChange={(event) => setConfig({ ...config, headerRow: Number(event.target.value) })}
				/>
			</DetailRow>
			<DetailRow label="数据起始行" htmlFor="data-source-data-row">
				<Input
					id="data-source-data-row"
					type="number"
					min={2}
					max={10000}
					value={config.dataStartRow || ""}
					onChange={(event) => setConfig({ ...config, dataStartRow: Number(event.target.value) })}
				/>
			</DetailRow>
			<RuleRows
				label="有效列"
				itemLabel="字段"
				rows={fields}
				create={emptyField}
				onChange={setFields}
				render={(field, set, id) => (
					<>
						<DetailRow label="Excel 表头" htmlFor={`${id}-header`}>
							<Input
								id={`${id}-header`}
								value={field.header}
								placeholder="如 现门牌"
								onChange={(event) => set({ ...field, header: event.target.value })}
							/>
						</DetailRow>
						<DetailRow label="业务键" htmlFor={`${id}-key`}>
							<Input
								id={`${id}-key`}
								value={field.key}
								placeholder="如 门牌号原文"
								onChange={(event) => set({ ...field, key: event.target.value })}
							/>
						</DetailRow>
						<DetailRow label="必填">
							<Switch
								aria-label="字段必填"
								checked={field.required ?? false}
								onCheckedChange={(required) => set({ ...field, required })}
							/>
						</DetailRow>
					</>
				)}
			/>
		</DataEditorDialog>
	);
}

function SourceDetails({ record }: { record: DataSource }) {
	return (
		<div>
			<DetailRow label="状态">
				<DataStatus value={record.status} />
			</DetailRow>
			<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
			<DetailRow label="工作表">{record.config.sheet}</DetailRow>
			<DetailRow label="表头行">{record.config.headerRow}</DetailRow>
			<DetailRow label="数据起始行">{record.config.dataStartRow}</DetailRow>
			{record.config.fields.map(({ key, header, required }) => (
				<DetailRow key={key} label={key}>
					{header}
					{required ? "（必填）" : ""}
				</DetailRow>
			))}
		</div>
	);
}

export function DataSourcesPage() {
	return (
		<DataResourcePage
			title="数据源"
			description="配置 Excel 工作表、表头和要读取的有效列。"
			Icon={Database}
			permission="data_source"
			resource={dataApi.sources}
			getName={(row) => row.name}
			columns={[
				{ key: "sheet", label: "工作表", render: (row) => row.config.sheet },
				{ key: "fields", label: "有效列", render: (row) => row.config.fields.length },
				{ key: "share", label: "共享", render: (row) => (row.share === 1 ? "已共享" : "私有") },
			]}
			Editor={SourceEditor}
			Details={SourceDetails}
		/>
	);
}

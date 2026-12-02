import assert from "node:assert/strict";
import { test } from "node:test";
import JSZip from "jszip";
import * as XLSX from "xlsx";
import { mergeTaskExcelWorkbooks } from "../web/src/lib/task/report-excel";

test("Excel 汇总保留模板文件及数据行格式", async () => {
	const book = XLSX.utils.book_new();
	XLSX.utils.book_append_sheet(
		book,
		XLSX.utils.aoa_to_sheet([
			["名称", "数量"],
			["样例", 1],
		]),
		"填报",
	);
	XLSX.utils.book_append_sheet(book, XLSX.utils.aoa_to_sheet([["说明"]]), "说明");
	const raw = XLSX.write(book, { type: "buffer", bookType: "xlsx" }) as Buffer;
	const templateZip = await JSZip.loadAsync(raw);
	const originalSheet = await templateZip.file("xl/worksheets/sheet1.xml")?.async("string");
	assert.ok(originalSheet);
	templateZip.file(
		"xl/worksheets/sheet1.xml",
		originalSheet
			.replace('<row r="2">', '<row r="2" ht="25" customHeight="1">')
			.replace('<c r="A2"', '<c r="A2" s="1"'),
	);
	const template = await templateZip.generateAsync({ type: "nodebuffer" });
	const child = XLSX.utils.book_new();
	XLSX.utils.book_append_sheet(
		child,
		XLSX.utils.aoa_to_sheet([
			["名称", "数量"],
			["甲", 0],
			["乙", 3],
		]),
		"填报",
	);
	const result = await mergeTaskExcelWorkbooks(
		template,
		[XLSX.write(child, { type: "buffer", bookType: "xlsx" }) as Buffer],
		"填报",
		2,
	);
	const outputZip = await JSZip.loadAsync(result);
	const outputSheet = await outputZip.file("xl/worksheets/sheet1.xml")?.async("string");
	assert.match(outputSheet ?? "", /r="A3" s="1"/);
	assert.match(outputSheet ?? "", /r="3" ht="25" customHeight="1"/);
	assert.equal(
		await outputZip.file("xl/worksheets/sheet2.xml")?.async("string"),
		await templateZip.file("xl/worksheets/sheet2.xml")?.async("string"),
	);
	const parsed = XLSX.read(result, { type: "buffer" });
	assert.deepEqual(XLSX.utils.sheet_to_json(parsed.Sheets.填报, { header: 1 }), [
		["名称", "数量"],
		["甲", 0],
		["乙", 3],
	]);
});

test("Excel 汇总校验模板和子文件，并按数据起始行比较表头", async () => {
	const workbook = (rows: (string | number)[][]) => {
		const book = XLSX.utils.book_new();
		XLSX.utils.book_append_sheet(book, XLSX.utils.aoa_to_sheet(rows), "填报");
		return XLSX.write(book, { type: "buffer", bookType: "xlsx" }) as Buffer;
	};
	const template = workbook([["标题"], ["名称"], ["样例"]]);
	const matching = workbook([["标题"], ["名称"], ["甲"]]);
	const different = workbook([["标题"], ["其他"], ["甲"]]);
	const broken = Buffer.from("bad");

	await assert.rejects(mergeTaskExcelWorkbooks(broken, [], "填报", 3), /文件大小无效/);
	await assert.rejects(mergeTaskExcelWorkbooks(template, [broken], "填报", 3), /文件大小无效/);
	await assert.rejects(mergeTaskExcelWorkbooks(template, [different], "填报", 3), /工作表结构与模板不一致/);
	const macroZip = await JSZip.loadAsync(matching);
	macroZip.file("xl/vbaProject.bin", "invalid");
	const macro = await macroZip.generateAsync({ type: "nodebuffer" });
	await assert.rejects(mergeTaskExcelWorkbooks(macro, [], "填报", 3), /不允许/);
	await assert.rejects(mergeTaskExcelWorkbooks(template, [macro], "填报", 3), /不允许/);
	const result = await mergeTaskExcelWorkbooks(template, [matching], "填报", 3);
	const output = XLSX.read(result, { type: "buffer" });
	assert.deepEqual(XLSX.utils.sheet_to_json(output.Sheets.填报, { header: 1 }), [["标题"], ["名称"], ["甲"]]);

	const noHeader = await mergeTaskExcelWorkbooks(workbook([["模板"]]), [workbook([["数据"]])], "填报", 1);
	const noHeaderOutput = XLSX.read(noHeader, { type: "buffer" });
	assert.deepEqual(XLSX.utils.sheet_to_json(noHeaderOutput.Sheets.填报, { header: 1 }), [["数据"]]);
});

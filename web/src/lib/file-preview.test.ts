import assert from "node:assert/strict";
import test from "node:test";
import { filePreviewKind } from "./file-preview.ts";

test("按 MIME 优先识别图片、PDF 与文本", () => {
	assert.equal(filePreviewKind({ contentType: "IMAGE/PNG" }), "image");
	assert.equal(filePreviewKind({ contentType: "image/svg+xml" }), "image");
	assert.equal(filePreviewKind({ contentType: "application/pdf" }), "pdf");
	assert.equal(filePreviewKind({ contentType: "text/plain" }), "text");
	assert.equal(filePreviewKind({ contentType: "application/json" }), "text");
	assert.equal(filePreviewKind({ contentType: "application/x-ndjson" }), "text");
});

test("MIME 缺失或被报成 octet-stream 时按后缀兜底", () => {
	assert.equal(filePreviewKind({ contentType: "application/octet-stream", ext: ".SQL" }), "text");
	assert.equal(filePreviewKind({ contentType: null, ext: "pdf" }), "pdf");
	assert.equal(filePreviewKind({ ext: "  .Json  " }), "text");
	assert.equal(filePreviewKind({ contentType: "application/pdf", ext: "bin" }), "pdf");
});

test("不支持的二进制类型归为 none", () => {
	assert.equal(filePreviewKind({ contentType: "application/vnd.ms-excel", ext: "xls" }), "none");
	assert.equal(filePreviewKind({ contentType: "application/octet-stream", ext: "bin" }), "none");
	assert.equal(filePreviewKind({}), "none");
});

/** 纸张尺寸标准 (96dpi CSS 像素 + mm) —— 编辑画布 / 预览分页 / 导出共用同一数据源。 */

export type Orientation = "landscape" | "portrait";
export type PaperValue = "A3" | "A4" | "A5";

export interface PaperSize {
	value: PaperValue;
	label: string;
	/** 纵向基准: 短边(width) / 长边(height) @96dpi */
	w: number;
	h: number;
	/** [widthMM, heightMM] 纵向 */
	mm: [number, number];
}

export const PAPER_SIZES: readonly PaperSize[] = [
	{ value: "A3", label: "A3", w: 1123, h: 1587, mm: [297, 420] },
	{ value: "A4", label: "A4", w: 794, h: 1123, mm: [210, 297] },
	{ value: "A5", label: "A5", w: 559, h: 794, mm: [148, 210] },
];

export const PAPER_SIZE_OPTIONS = PAPER_SIZES.map((paper) => ({
	value: paper.value,
	label: paper.label,
	w: paper.w,
	h: paper.h,
	mm: paper.mm,
}));

function findPaper(value: PaperValue): PaperSize {
	const paper = PAPER_SIZES.find((item) => item.value === value);
	if (!paper) throw new Error(`未知纸张: ${value}`);
	return paper;
}

/** 纸张某方向的 CSS 像素 {width, height} */
export function paperPx(value: PaperValue, orientation: Orientation): { width: number; height: number } {
	const paper = findPaper(value);
	return orientation === "portrait" ? { width: paper.w, height: paper.h } : { width: paper.h, height: paper.w };
}

/** 纸张某方向的 mm [widthMM, heightMM] */
export function paperMm(value: PaperValue, orientation: Orientation): [number, number] {
	const paper = findPaper(value);
	return orientation === "portrait" ? paper.mm : [paper.mm[1], paper.mm[0]];
}

/** 由画布 width/height 反推方向 (宽>=高 视为横向) */
export function orientationFromSize(width: number, height: number): Orientation {
	return width >= height ? "landscape" : "portrait";
}

export type A4Orientation = Orientation;

/** A4 CSS 像素 (96dpi), 横/竖 —— 预览分页与打印共用。 */
export const A4_PX: Record<A4Orientation, { width: number; height: number }> = {
	landscape: paperPx("A4", "landscape"),
	portrait: paperPx("A4", "portrait"),
};

import { lazy, Suspense } from "react";

import { Skeleton } from "#/components/ui/skeleton";

/** 与任务闭环附件预览使用同一个本地文件预览器；按需加载并固定 Worker / WASM 资源路径。 */
const FileViewer = lazy(async () => {
	const mod = await import("@file-viewer/react-full");
	mod.setDefaultFullAssetBaseUrl("/file-viewer/");
	return { default: mod.FileViewer };
});

// 预览器会把 options 的新引用当作换文件，主题选项必须保持引用稳定。
const LIGHT_OPTIONS = { theme: "light", toolbar: { download: false } } as const;
const DARK_OPTIONS = { theme: "dark", toolbar: { download: false } } as const;

/** 直接用浏览器本地 File 预览原始 Excel，不经过服务端渲染。 */
export function AttachmentFileViewer({ file }: { file: File }) {
	const options =
		typeof document !== "undefined" && document.documentElement.classList.contains("dark")
			? DARK_OPTIONS
			: LIGHT_OPTIONS;
	return (
		<Suspense fallback={<Skeleton className="h-full min-h-64 w-full rounded-card" />}>
			<FileViewer
				key={`${file.name}-${file.size}-${file.lastModified}`}
				file={file}
				name={file.name}
				style={{ height: "100%", width: "100%" }}
				options={options}
			/>
		</Suspense>
	);
}

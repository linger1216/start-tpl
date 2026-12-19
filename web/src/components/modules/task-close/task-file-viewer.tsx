import { lazy, Suspense } from "react";
import { Skeleton } from "#/components/ui/skeleton";

/** 预览器体积较大，按需加载并指定 Worker / WASM 的固定路径。 */
const FileViewer = lazy(async () => {
	const mod = await import("@file-viewer/react-full");
	mod.setDefaultFullAssetBaseUrl("/file-viewer/");
	return { default: mod.FileViewer };
});

// 预览器会把 options 的新引用当作换文件，因此主题选项必须保持引用稳定。
const LIGHT_OPTIONS = { theme: "light", toolbar: { download: false } } as const;
const DARK_OPTIONS = { theme: "dark", toolbar: { download: false } } as const;

export function TaskFileViewer({ fileId, url, name }: { fileId: string; url: string; name: string }) {
	const options =
		typeof document !== "undefined" && document.documentElement.classList.contains("dark")
			? DARK_OPTIONS
			: LIGHT_OPTIONS;
	return (
		<Suspense fallback={<Skeleton className="h-full min-h-64 w-full rounded-card" />}>
			<FileViewer key={fileId} url={url} name={name} style={{ height: "100%" }} options={options} />
		</Suspense>
	);
}

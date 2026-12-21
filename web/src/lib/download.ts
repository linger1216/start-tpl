/** 保存服务端生成的 xlsx（Base64），不通过额外 HTTP 端点。 */
export function downloadXlsxBase64(fileBase64: string, name: string) {
	const raw = atob(fileBase64);
	const bytes = Uint8Array.from(raw, (char) => char.charCodeAt(0));
	const url = URL.createObjectURL(
		new Blob([bytes], { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" }),
	);
	const link = document.createElement("a");
	link.href = url;
	link.download = name;
	document.body.appendChild(link);
	link.click();
	link.remove();
	// 延迟释放：Safari/Firefox 在 click 同步返回后才真正开始下载。
	window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

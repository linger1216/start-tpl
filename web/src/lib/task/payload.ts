/** 单个任务的附件上限 —— 与后端校验、上传组件计数同口径 */
export const MAX_ATTACHMENTS = 20;

/**
 * 任务**链接块** —— `tc_task.payload` 的内容区形状(与后端 Go 校验的字段一致)。
 *
 * 一块 = 一个 URL(没有标题 / 说明等附加字段,填起来就一个输入框)。
 * 站内还是站外**不存库**:渲染时按 host 判定(见 `isInternalUrl`)—— 相对路径算站内,
 * 绝对 URL 的 host(含端口)与当前页面一致也算站内。
 *
 * 后端入参由 Go 的 `v:` 标签校验。
 */
export type TaskLinkBlock = {
	kind: "link";
	/** 站内路径(`/settings/users?q=x`)或外部网址(`https://…`) */
	url: string;
};

/** 链接区上限 —— 界面计数共用 */
export const MAX_LINKS = 30;

/** 客户端可提交的**内容区**(links / attachments) */
export type TaskContent = { links?: TaskLinkBlock[]; attachments?: string[] };

/**
 * 附件(服务端 join `sys_file` 后的形状)。
 * 编辑态刚上传、尚未回查文件行时 `size` 可能缺省,所以展示层不能假设它一定有值。
 */
export type TaskAttachment = { id: string; name: string; size: number; contentType?: string | null };

/** 链接的站内/站外口径(图标由调用方选,这里只给判据与文案)—— 编辑区与详情区共用 */
export function linkTargetOf(url: string): { internal: boolean; label: "站内" | "站外" } {
	const internal = isInternalUrl(url);
	return { internal, label: internal ? "站内" : "站外" };
}

/**
 * 站内链接判定:相对路径(以 `/` 开头),或绝对 URL 的 `host`(含端口)与当前页面一致。
 *
 * `//host/path` 是协议相对地址,不属于站内相对路径,必须先排除;
 * `typeof window` 守卫用于纯函数测试环境,SPA 运行时 window 始终存在。
 */
export function isInternalUrl(url: string): boolean {
	// `//host/path` 是协议相对地址，不能当站内相对路径。
	if (url.startsWith("//")) return false;
	if (url.startsWith("/")) return true;
	try {
		const target = new URL(url);
		return typeof window !== "undefined" && target.host === window.location.host;
	} catch {
		return false;
	}
}

/** 与后端 `usableLinkURL` 同口径：站内路径或 http/https 绝对地址，排除协议相对地址。 */
export function usableLinkUrl(value: string): boolean {
	const url = value.trim();
	if (!url || url.startsWith("//")) return false;
	return url.startsWith("/") || /^https?:\/\//i.test(url);
}

/** 新加一块的初始值 */
export function blankBlock(): TaskLinkBlock {
	return { kind: "link", url: "" };
}

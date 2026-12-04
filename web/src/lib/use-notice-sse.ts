/**
 * 客户端订阅通知 SSE 的 hook。
 *
 * - 挂载时建 EventSource('/api/v1/notices/stream');卸载时关闭;
 * - `notice.new` 是本进程刚写入的真事件:失效通知列表;
 * - `notice.refresh` 是每 25 秒一次的心跳,表示「数据库可能有别的进程写入」,
 *   同样只失效通知列表;
 * - 网络中断时由浏览器按 EventSource 规则重连。
 */
import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";

import { useTRPC } from "#/lib/api/trpc-compat";

export function useNoticeSse(): void {
	const trpc = useTRPC();
	const queryClient = useQueryClient();

	useEffect(() => {
		if (typeof window === "undefined" || typeof EventSource === "undefined") return;

		const es = new EventSource("/api/v1/notices/stream", { withCredentials: true });
		const onNotice = () => {
			void queryClient.invalidateQueries(trpc.notice.pathFilter());
		};
		const onRefresh = () => {
			void queryClient.invalidateQueries(trpc.notice.pathFilter());
		};
		es.addEventListener("notice.new", onNotice);
		es.addEventListener("notice.refresh", onRefresh);

		return () => {
			es.removeEventListener("notice.new", onNotice);
			es.removeEventListener("notice.refresh", onRefresh);
			es.close();
		};
	}, [queryClient, trpc]);
}

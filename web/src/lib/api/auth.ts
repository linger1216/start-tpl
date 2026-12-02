import { mutationOptions, queryOptions } from "@tanstack/react-query";
import { ApiError, apiRequest } from "./client";

export type SessionUser = { id: string; name: string; email: string };

export const sessionQueryKey = ["auth", "session"] as const;

/** 当前会话;未登录返回 null(不抛错,守卫用)。 */
export const sessionQueryOptions = () =>
	queryOptions({
		queryKey: sessionQueryKey,
		queryFn: async (): Promise<SessionUser | null> => {
			try {
				const data = await apiRequest<SessionUser>("GET", "/auth/session");
				return data;
			} catch (error) {
				// 401 = 未登录;5xx = 后端没起/挂了 —— 都按「没有会话」处理,让登录页正常渲染,
				// 提交登录时再把真实错误 toast 出来,不至于整页掉进错误边界。
				if (error instanceof ApiError && (error.status === 401 || error.status >= 500)) return null;
				throw error;
			}
		},
		staleTime: 30_000,
	});

export type CaptchaData = {
	enabled: boolean;
	captchaId: string;
	image: string;
	thumb: string;
	thumbX: number;
	thumbY: number;
	thumbWidth: number;
	thumbHeight: number;
};

export const captchaQueryOptions = () =>
	queryOptions({
		queryKey: ["auth", "captcha"],
		queryFn: () => apiRequest<CaptchaData>("GET", "/auth/captcha"),
		staleTime: 0,
		gcTime: 0,
	});

export const loginMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: {
			email: string;
			password: string;
			captchaId?: string;
			captchaX?: number;
			captchaY?: number;
		}) => apiRequest<{ user: SessionUser; expiresAt: string }>("POST", "/auth/login", { body: input }),
	});

export const logoutMutationOptions = () =>
	mutationOptions({
		mutationFn: () => apiRequest("POST", "/auth/logout", { body: {} }),
	});

export const accessQueryOptions = (path: string) =>
	queryOptions({
		queryKey: ["auth", "access", path],
		queryFn: () =>
			apiRequest<{ allowed: boolean; pageName: string | null }>("GET", "/auth/access", {
				query: { path },
			}),
		staleTime: 30_000,
	});

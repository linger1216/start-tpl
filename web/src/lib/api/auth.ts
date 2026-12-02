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
				const data = await apiRequest<{ user: SessionUser }>("GET", "/auth/me");
				return data.user;
			} catch (error) {
				if (error instanceof ApiError && error.status === 401) return null;
				throw error;
			}
		},
		staleTime: 30_000,
	});

export const loginMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { email: string; password: string }) =>
			apiRequest<{ user: SessionUser; expiresAt: string }>("POST", "/auth/login", { body: input }),
	});

export const logoutMutationOptions = () =>
	mutationOptions({
		mutationFn: () => apiRequest("POST", "/auth/logout", { body: {} }),
	});

export const accessQueryOptions = (path: string) =>
	queryOptions({
		queryKey: ["auth", "access", path],
		queryFn: () =>
			apiRequest<{ allowed: boolean; pageName: string | null }>("GET", "/auth/access", { query: { path } }),
		staleTime: 30_000,
	});

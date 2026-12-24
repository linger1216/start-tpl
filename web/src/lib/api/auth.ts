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
			captchaProof?: string;
		}) => apiRequest<{ user: SessionUser; expiresAt: string }>("POST", "/auth/login", { body: input }),
	});

export const captchaVerifyMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { captchaId: string; captchaX: number; captchaY: number }) =>
			apiRequest<{ verified: boolean; proof: string }>("POST", "/auth/captcha/verify", { body: input }),
	});

export const logoutMutationOptions = () =>
	mutationOptions({
		mutationFn: () => apiRequest("DELETE", "/auth/session"),
	});

export type ProfileRef = { id: string; name: string };

export type ProfileInfo = {
	id: string;
	name: string;
	email: string;
	phone: string | null;
	image: string | null;
	emailVerified: boolean;
	isAdmin: boolean;
	roles: ProfileRef[];
	departments: ProfileRef[];
	createdAt: string | null;
	updatedAt: string | null;
};

export const profileQueryOptions = () =>
	queryOptions({
		queryKey: ["auth", "profile"],
		queryFn: () => apiRequest<ProfileInfo>("GET", "/auth/profile"),
	});

export const updateProfileMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { name: string }) => apiRequest<ProfileInfo>("PUT", "/auth/profile", { body: input }),
	});

export const updateAvatarMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { image: string }) =>
			apiRequest<{ success: boolean }>("PUT", "/auth/profile/avatar", { body: input }),
	});

export const sendEmailVerificationMutationOptions = () =>
	mutationOptions({
		mutationFn: () => apiRequest<{ sent: boolean }>("POST", "/auth/email/verification", { body: {} }),
	});

export const changeEmailMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { email: string; password: string }) =>
			apiRequest<{ sent: boolean }>("POST", "/auth/email/change", { body: input }),
	});

export const forgotPasswordMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { email: string }) => apiRequest("POST", "/auth/password/forgot", { body: input }),
	});

export const resetPasswordMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { token: string; newPassword: string }) =>
			apiRequest("POST", "/auth/password/reset", { body: input }),
	});

export const verifyEmailMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { token: string }) =>
			apiRequest<{ verified: boolean; email: string }>("POST", "/auth/email/verify", { body: input }),
	});

export type SessionDevice = {
	id: string;
	ip: string;
	userAgent: string;
	createdAt: string | null;
	expiresAt: string | null;
	current: boolean;
};

export const sessionsQueryOptions = () =>
	queryOptions({
		queryKey: ["auth", "sessions"],
		queryFn: async () => (await apiRequest<{ rows: SessionDevice[] }>("GET", "/auth/sessions")).rows,
	});

export const revokeSessionMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { id: string }) =>
			apiRequest<{ success: boolean; current: boolean }>("DELETE", `/auth/sessions/${input.id}`),
	});

export const revokeOtherSessionsMutationOptions = () =>
	mutationOptions({
		mutationFn: () => apiRequest<{ success: boolean }>("DELETE", "/auth/sessions/others"),
	});

export const changePasswordMutationOptions = () =>
	mutationOptions({
		mutationFn: (input: { oldPassword: string; newPassword: string }) =>
			apiRequest("POST", "/auth/password", { body: input }),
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

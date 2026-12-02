import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, redirect } from "@tanstack/react-router";
import GoCaptcha from "go-captcha-react";
import "go-captcha-react/dist/go-captcha-react.cjs.development.css";
import { useState } from "react";
import { toast } from "sonner";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { captchaQueryOptions, loginMutationOptions, sessionQueryKey, sessionQueryOptions } from "#/lib/api/auth";
import { toastApiError } from "#/lib/api/error";
import { APP_TITLE } from "#/lib/app-meta";

export const Route = createFileRoute("/login")({
	beforeLoad: async ({ context }) => {
		const user = await context.queryClient.ensureQueryData(sessionQueryOptions());
		if (user) throw redirect({ to: "/" });
	},
	validateSearch: (search: Record<string, unknown>) => ({
		redirect: typeof search.redirect === "string" ? search.redirect : undefined,
	}),
	component: LoginPage,
});

function safeRedirect(target: string | undefined): string {
	if (!target) return "/";
	try {
		const url = new URL(target, window.location.origin);
		if (url.origin !== window.location.origin) return "/";
		return `${url.pathname}${url.search}${url.hash}`;
	} catch {
		return "/";
	}
}

function LoginPage() {
	const queryClient = useQueryClient();
	const search = Route.useSearch();
	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [captchaOpen, setCaptchaOpen] = useState(false);
	const [point, setPoint] = useState<{ x: number; y: number } | null>(null);

	const captchaQuery = useQuery(captchaQueryOptions());
	const captcha = captchaQuery.data;
	const needsCaptcha = captcha?.enabled === true;
	const login = useMutation(loginMutationOptions());

	const submit = (event: React.FormEvent) => {
		event.preventDefault();
		if (needsCaptcha && !point) {
			toast.error("请先完成滑块验证");
			setCaptchaOpen(true);
			return;
		}
		login.mutate(
			{
				email: email.trim(),
				password,
				captchaId: captcha?.captchaId,
				captchaX: point?.x,
				captchaY: point?.y,
			},
			{
				onSuccess: ({ user }) => {
					queryClient.setQueryData(sessionQueryKey, user);
					window.location.assign(safeRedirect(search.redirect));
				},
				onError: (error) => {
					// 验证码一次性:登录失败后换一张
					setPoint(null);
					void captchaQuery.refetch();
					toastApiError(error);
				},
			},
		);
	};

	return (
		<div className="grid min-h-screen place-items-center bg-background p-6">
			<form onSubmit={submit} className="grid w-full max-w-sm gap-5 rounded-lg border border-border bg-card p-8">
				<div className="grid gap-1">
					<h1 className="font-heading text-2xl font-semibold">{APP_TITLE}</h1>
					<p className="text-sm text-muted-foreground">使用邮箱和密码登录</p>
				</div>
				<label htmlFor="login-email" className="grid gap-1.5 text-sm">
					<span className="font-medium">邮箱</span>
					<Input
						id="login-email"
						type="email"
						autoComplete="username"
						required
						value={email}
						onChange={(event) => setEmail(event.target.value)}
					/>
				</label>
				<label htmlFor="login-password" className="grid gap-1.5 text-sm">
					<span className="font-medium">密码</span>
					<Input
						id="login-password"
						type="password"
						autoComplete="current-password"
						required
						value={password}
						onChange={(event) => setPassword(event.target.value)}
					/>
				</label>
				{needsCaptcha ? (
					<div className="flex items-center justify-between gap-3 rounded-md border border-border px-3 py-2 text-sm">
						<span className={point ? "text-primary" : "text-muted-foreground"}>
							{point ? "滑块验证已完成" : "请完成滑块验证"}
						</span>
						<Button
							type="button"
							variant="outline"
							size="sm"
							onClick={() => {
								if (!captchaQuery.isFetching) setCaptchaOpen(true);
							}}
						>
							{point ? "重新验证" : "开始验证"}
						</Button>
					</div>
				) : null}
				<Button type="submit" disabled={login.isPending || (needsCaptcha && !point)}>
					{login.isPending ? "登录中…" : "登录"}
				</Button>
			</form>

			{captchaOpen && captcha?.enabled ? (
				<div className="fixed inset-0 z-50 grid place-items-center bg-black/50 p-4">
					<GoCaptcha.Slide
						data={{
							thumbX: captcha.thumbX,
							thumbY: captcha.thumbY,
							thumbWidth: captcha.thumbWidth,
							thumbHeight: captcha.thumbHeight,
							image: captcha.image,
							thumb: captcha.thumb,
						}}
						config={{
							width: 300,
							height: 220,
							thumbWidth: captcha.thumbWidth,
							thumbHeight: captcha.thumbHeight,
							showTheme: true,
						}}
						events={{
							confirm: (value) => {
								setPoint({ x: Math.round(value.x), y: Math.round(value.y) });
								setCaptchaOpen(false);
							},
							close: () => setCaptchaOpen(false),
							refresh: () => {
								setPoint(null);
								void captchaQuery.refetch();
							},
						}}
					/>
				</div>
			) : null}
		</div>
	);
}

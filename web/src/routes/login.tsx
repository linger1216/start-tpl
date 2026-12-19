import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import GoCaptcha from "go-captcha-react";
import "go-captcha-react/dist/go-captcha-react.cjs.development.css";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { z } from "zod";
import { PasswordInput } from "#/components/modules/shared/password-input";
import { Button } from "#/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { Skeleton } from "#/components/ui/skeleton";
import { clearAccessToken } from "#/lib/access-token";
import {
	captchaQueryOptions,
	captchaVerifyMutationOptions,
	loginMutationOptions,
	sessionQueryKey,
	sessionQueryOptions,
} from "#/lib/api/auth";
import { toastApiError } from "#/lib/api/error";
import { APP_TITLE } from "#/lib/app-meta";

export const Route = createFileRoute("/login")({
	beforeLoad: async ({ context }) => {
		const user = await context.queryClient.ensureQueryData(sessionQueryOptions());
		if (user) throw redirect({ to: "/" });
	},
	validateSearch: z.object({ redirect: z.string().optional() }),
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
	const [proof, setProof] = useState("");

	useEffect(() => {
		document.title = `登录 · ${APP_TITLE}`;
	}, []);

	const captchaQuery = useQuery(captchaQueryOptions());
	const captcha = captchaQuery.data;
	const needsCaptcha = captcha?.enabled === true;
	const login = useMutation(loginMutationOptions());

	function submitLogin(captchaProof: string) {
		login.mutate(
			{
				email: email.trim(),
				password,
				captchaProof,
			},
			{
				onSuccess: ({ user }) => {
					clearAccessToken();
					queryClient.setQueryData(sessionQueryKey, user);
					window.location.assign(safeRedirect(search.redirect));
				},
				onError: (error) => {
					// 凭证一次性:登录失败后换一张
					setProof("");
					void captchaQuery.refetch();
					toastApiError(error);
				},
			},
		);
	}

	const verifyCaptcha = useMutation({
		...captchaVerifyMutationOptions(),
		onSuccess: (data) => {
			setProof(data.proof);
			setCaptchaOpen(false);
			// 验证通过后直接完成登录,不用再点一次「登录」。
			submitLogin(data.proof);
		},
		onError: (error) => {
			toastApiError(error);
			setProof("");
			void captchaQuery.refetch();
		},
	});

	const submit = (event: React.FormEvent) => {
		event.preventDefault();
		if (captchaQuery.isLoading) {
			toast.error("安全验证加载中,请稍后再试");
			return;
		}
		if (captchaQuery.isError) {
			toast.error("安全验证加载失败,请重试");
			void captchaQuery.refetch();
			return;
		}
		if (needsCaptcha && !proof) {
			setCaptchaOpen(true);
			return;
		}
		submitLogin(proof);
	};

	return (
		<div className="grid min-h-screen place-items-center bg-background p-6">
			<form onSubmit={submit} className="grid w-full max-w-sm gap-5 rounded-card border border-border bg-card p-8">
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
				<div className="grid gap-1.5 text-sm">
					<div className="flex items-center justify-between">
						<label htmlFor="login-password" className="font-medium">
							密码
						</label>
						<Link to="/forgot-password" className="text-xs font-normal text-primary hover:underline">
							忘记密码?
						</Link>
					</div>
					<PasswordInput
						id="login-password"
						autoComplete="current-password"
						required
						value={password}
						onChange={(event) => setPassword(event.target.value)}
					/>
				</div>
				<Button type="submit" disabled={login.isPending}>
					{login.isPending ? "登录中…" : "登录"}
				</Button>
			</form>

			<Dialog
				open={captchaOpen && captcha?.enabled === true}
				onOpenChange={(next) => {
					if (!next) setCaptchaOpen(false);
				}}
			>
				<DialogContent
					showCloseButton={false}
					className="w-auto max-w-[calc(100vw-2rem)] gap-0 rounded-xl bg-card p-1.5 shadow-raise-3 sm:max-w-none"
				>
					<DialogTitle className="sr-only">安全验证</DialogTitle>
					<DialogDescription className="sr-only">
						拖动滑块完成拼图验证。当前验证码仅支持拖拽操作,如无法完成请联系管理员。
					</DialogDescription>
					<div className="flex items-center justify-center">
						{captcha ? (
							<GoCaptcha.Slide
								data={{
									thumbX: captcha.thumbX,
									thumbY: captcha.thumbY,
									thumbWidth: captcha.thumbWidth,
									thumbHeight: captcha.thumbHeight,
									image: captcha.image,
									thumb: captcha.thumb,
								}}
								config={{ thumbWidth: captcha.thumbWidth, thumbHeight: captcha.thumbHeight }}
								events={{
									confirm: (value) => {
										verifyCaptcha.mutate({
											captchaId: captcha.captchaId,
											captchaX: Math.round(value.x),
											captchaY: Math.round(value.y),
										});
									},
									close: () => setCaptchaOpen(false),
									refresh: () => {
										setProof("");
										void captchaQuery.refetch();
									},
								}}
							/>
						) : (
							<Skeleton className="h-24 w-full rounded-md" />
						)}
					</div>
				</DialogContent>
			</Dialog>
		</div>
	);
}

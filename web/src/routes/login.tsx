import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { loginMutationOptions, sessionQueryKey, sessionQueryOptions } from "#/lib/api/auth";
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
	const login = useMutation(loginMutationOptions());

	const submit = (event: React.FormEvent) => {
		event.preventDefault();
		login.mutate(
			{ email: email.trim(), password },
			{
				onSuccess: ({ user }) => {
					queryClient.setQueryData(sessionQueryKey, user);
					window.location.assign(safeRedirect(search.redirect));
				},
				onError: toastApiError,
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
				<Button type="submit" disabled={login.isPending}>
					{login.isPending ? "登录中…" : "登录"}
				</Button>
			</form>
		</div>
	);
}

import { useMutation } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { forgotPasswordMutationOptions } from "#/lib/api/auth";
import { toastApiError } from "#/lib/api/error";
import { APP_TITLE } from "#/lib/app-meta";

export const Route = createFileRoute("/forgot-password")({
	component: ForgotPasswordPage,
});

function ForgotPasswordPage() {
	const [email, setEmail] = useState("");

	useEffect(() => {
		document.title = `找回密码 · ${APP_TITLE}`;
	}, []);
	const forgot = useMutation({
		...forgotPasswordMutationOptions(),
		onSuccess: () => {
			toast.success("如果该邮箱存在,重置邮件已发送", { description: "请查收邮件并点击链接设置新密码" });
			setEmail("");
		},
		onError: toastApiError,
	});

	return (
		<div className="grid min-h-screen place-items-center bg-background p-6">
			<form
				onSubmit={(event) => {
					event.preventDefault();
					forgot.mutate({ email: email.trim() });
				}}
				className="grid w-full max-w-sm gap-5 rounded-card border border-border bg-card p-8"
			>
				<div className="grid gap-1">
					<h1 className="font-heading text-2xl font-semibold">{APP_TITLE}</h1>
					<p className="text-sm text-muted-foreground">输入登录邮箱,我们会发送重置密码链接。</p>
				</div>
				<label htmlFor="forgot-email" className="grid gap-1.5 text-sm">
					<span className="font-medium">邮箱</span>
					<Input
						id="forgot-email"
						type="email"
						autoComplete="username"
						required
						value={email}
						onChange={(event) => setEmail(event.target.value)}
					/>
				</label>
				<Button type="submit" disabled={forgot.isPending || !email.trim()}>
					{forgot.isPending ? "发送中…" : "发送重置邮件"}
				</Button>
				<Link to="/login" className="text-center text-sm text-muted-foreground hover:text-foreground">
					返回登录
				</Link>
			</form>
		</div>
	);
}

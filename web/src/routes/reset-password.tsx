import { useMutation } from "@tanstack/react-query";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { z } from "zod";
import { PasswordInput } from "#/components/modules/shared/password-input";
import { Button } from "#/components/ui/button";
import { resetPasswordMutationOptions } from "#/lib/api/auth";
import { toastApiError } from "#/lib/api/error";
import { APP_TITLE } from "#/lib/app-meta";

export const Route = createFileRoute("/reset-password")({
	validateSearch: z.object({ token: z.string().optional() }),
	component: ResetPasswordPage,
});

function ResetPasswordPage() {
	const { token } = Route.useSearch();
	const navigate = useNavigate();
	const [newPassword, setNewPassword] = useState("");
	const [confirmPassword, setConfirmPassword] = useState("");

	useEffect(() => {
		document.title = `重置密码 · ${APP_TITLE}`;
	}, []);

	const reset = useMutation({
		...resetPasswordMutationOptions(),
		onSuccess: () => {
			toast.success("密码已重置,请重新登录");
			navigate({ to: "/login", replace: true });
		},
		onError: toastApiError,
	});

	if (!token) {
		return (
			<div className="grid min-h-screen place-items-center bg-background p-6">
				<div className="grid w-full max-w-sm gap-4 rounded-card border border-border bg-card p-8 text-center">
					<p className="text-sm text-muted-foreground">重置链接缺少令牌,请重新申请。</p>
					<Link to="/forgot-password" className="text-sm text-primary hover:underline">
						重新发送
					</Link>
				</div>
			</div>
		);
	}

	return (
		<div className="grid min-h-screen place-items-center bg-background p-6">
			<form
				onSubmit={(event) => {
					event.preventDefault();
					if (newPassword.length < 8) {
						toast.error("新密码至少 8 位");
						return;
					}
					if (newPassword !== confirmPassword) {
						toast.error("两次输入的新密码不一致");
						return;
					}
					reset.mutate({ token, newPassword });
				}}
				className="grid w-full max-w-sm gap-5 rounded-card border border-border bg-card p-8"
			>
				<div className="grid gap-1">
					<h1 className="font-heading text-2xl font-semibold">{APP_TITLE}</h1>
					<p className="text-sm text-muted-foreground">设置新密码,成功后需要重新登录。</p>
				</div>
				<label htmlFor="reset-password" className="grid gap-1.5 text-sm">
					<span className="font-medium">新密码</span>
					<PasswordInput
						id="reset-password"
						autoComplete="new-password"
						required
						value={newPassword}
						onChange={(event) => setNewPassword(event.target.value)}
					/>
				</label>
				<label htmlFor="reset-password-confirm" className="grid gap-1.5 text-sm">
					<span className="font-medium">确认新密码</span>
					<PasswordInput
						id="reset-password-confirm"
						autoComplete="new-password"
						required
						value={confirmPassword}
						onChange={(event) => setConfirmPassword(event.target.value)}
					/>
				</label>
				<Button type="submit" disabled={reset.isPending || !newPassword || !confirmPassword}>
					{reset.isPending ? "保存中…" : "重置密码"}
				</Button>
				<Link to="/login" className="text-center text-sm text-muted-foreground hover:text-foreground">
					返回登录
				</Link>
			</form>
		</div>
	);
}

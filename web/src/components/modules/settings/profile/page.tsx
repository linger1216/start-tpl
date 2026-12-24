import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { BadgeCheck, MailWarning } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { PasswordInput } from "#/components/modules/shared/password-input";
import { Avatar } from "#/components/ui/avatar";
import { Button } from "#/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "#/components/ui/card";
import { DetailRow } from "#/components/ui/detail-row";
import {
	DIALOG_FIT,
	Dialog,
	DialogBody,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { SkeletonForm, SkeletonList } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { useAvatarUpload } from "#/hooks/use-avatar-upload";
import {
	changeEmailMutationOptions,
	changePasswordMutationOptions,
	profileQueryOptions,
	revokeOtherSessionsMutationOptions,
	revokeSessionMutationOptions,
	sendEmailVerificationMutationOptions,
	sessionQueryKey,
	sessionsQueryOptions,
	updateAvatarMutationOptions,
	updateProfileMutationOptions,
	verifyEmailMutationOptions,
} from "#/lib/api/auth";
import { toastApiError } from "#/lib/api/error";
import { PLACEHOLDER_EMPTY } from "#/lib/constants";
import { formatLocalMinute } from "#/lib/time";

/**
 * 个人资料 —— 任何登录者都能进,入口在顶栏用户菜单。
 *
 * 只读本人数据(后端按会话取);姓名(非管理员)可自助修改,
 * 邮箱与密码通过文字按钮弹窗修改,邮箱、角色、部门仍由管理员在用户台账里维护。
 */
export function SettingsProfilePage({ verifyToken }: { verifyToken?: string }) {
	const queryClient = useQueryClient();
	const navigate = useNavigate();
	const handledToken = useRef<string | null>(null);
	const profileQuery = useQuery(profileQueryOptions());
	const profile = profileQuery.data;
	const sessionsQuery = useQuery(sessionsQueryOptions());
	const sessions = sessionsQuery.data ?? [];

	const [name, setName] = useState("");
	const [emailOpen, setEmailOpen] = useState(false);
	const [newEmail, setNewEmail] = useState("");
	const [emailPassword, setEmailPassword] = useState("");
	const [passwordOpen, setPasswordOpen] = useState(false);
	const { uploading: avatarUploading, percent: avatarPercent, uploadAvatar } = useAvatarUpload();
	const [currentPassword, setCurrentPassword] = useState("");
	const [newPassword, setNewPassword] = useState("");
	const [confirmPassword, setConfirmPassword] = useState("");

	useEffect(() => {
		if (profile) setName(profile.name);
	}, [profile]);

	const invalidate = async () => {
		await Promise.all([
			queryClient.invalidateQueries({ queryKey: ["auth", "profile"] }),
			queryClient.invalidateQueries({ queryKey: sessionQueryKey }),
		]);
	};

	const updateAvatar = useMutation({
		...updateAvatarMutationOptions(),
		onSuccess: async () => {
			await invalidate();
			toast.success("头像已更新");
		},
		onError: toastApiError,
	});

	const updateName = useMutation({
		...updateProfileMutationOptions(),
		onSuccess: async () => {
			await invalidate();
			toast.success("姓名已更新");
		},
		onError: toastApiError,
	});

	const changePassword = useMutation({
		...changePasswordMutationOptions(),
		onSuccess: () => {
			setCurrentPassword("");
			setNewPassword("");
			setConfirmPassword("");
			setPasswordOpen(false);
			toast.success("密码已修改", { description: "其它设备上的登录已失效" });
		},
		onError: toastApiError,
	});

	const sendVerification = useMutation({
		...sendEmailVerificationMutationOptions(),
		onSuccess: () => toast.success("验证邮件已发送", { description: "请到当前邮箱查收" }),
		onError: toastApiError,
	});

	const changeEmail = useMutation({
		...changeEmailMutationOptions(),
		onError: toastApiError,
	});

	const revokeSession = useMutation({
		...revokeSessionMutationOptions(),
		onSuccess: async () => {
			await queryClient.invalidateQueries({ queryKey: ["auth", "sessions"] });
			toast.success("已退出该设备");
		},
		onError: toastApiError,
	});

	const revokeOtherSessions = useMutation({
		...revokeOtherSessionsMutationOptions(),
		onSuccess: async () => {
			await queryClient.invalidateQueries({ queryKey: ["auth", "sessions"] });
			toast.success("其它设备已全部退出");
		},
		onError: toastApiError,
	});

	const verifyEmail = useMutation({
		...verifyEmailMutationOptions(),
		onSuccess: async (data) => {
			await invalidate();
			toast.success("邮箱已验证", { description: data.email });
			navigate({ to: "/settings/profile", search: {}, replace: true });
		},
		onError: (error) => {
			toastApiError(error);
			navigate({ to: "/settings/profile", search: {}, replace: true });
		},
	});

	// 邮件链接回来时消费一次性令牌;StrictMode 下只处理一次。
	useEffect(() => {
		if (!verifyToken || handledToken.current === verifyToken) return;
		handledToken.current = verifyToken;
		verifyEmail.mutate({ token: verifyToken });
	}, [verifyToken, verifyEmail]);

	async function changeAvatar(file: File | undefined) {
		if (!file) return;
		try {
			const url = await uploadAvatar(file);
			updateAvatar.mutate({ image: url });
		} catch (error) {
			toast.error(error instanceof Error ? error.message : "头像上传失败");
		}
	}

	function saveName() {
		const next = name.trim();
		if (!next) {
			toast.error("姓名不能为空");
			return;
		}
		updateName.mutate({ name: next });
	}

	function openEmailDialog() {
		setNewEmail("");
		setEmailPassword("");
		setEmailOpen(true);
	}

	function saveEmail() {
		const next = newEmail.trim();
		if (!next) {
			toast.error("请输入新邮箱");
			return;
		}
		if (!emailPassword) {
			toast.error("请输入当前密码");
			return;
		}
		changeEmail.mutate(
			{ email: next, password: emailPassword },
			{
				onSuccess: () => {
					setEmailOpen(false);
					setNewEmail("");
					setEmailPassword("");
					toast.success("确认邮件已发出", { description: `请到 ${next} 查收并点击链接` });
				},
			},
		);
	}

	function openPasswordDialog() {
		setCurrentPassword("");
		setNewPassword("");
		setConfirmPassword("");
		setPasswordOpen(true);
	}

	function savePassword() {
		if (newPassword.length < 8) {
			toast.error("新密码至少 8 位");
			return;
		}
		if (newPassword !== confirmPassword) {
			toast.error("两次输入的新密码不一致");
			return;
		}
		changePassword.mutate({ oldPassword: currentPassword, newPassword });
	}

	return (
		<PageFrame className="w-full max-w-3xl">
			<PageHeader title="个人资料" description="查看自己的账号信息,修改姓名、邮箱与密码。" />

			<Card>
				<CardHeader>
					<CardTitle>账号信息</CardTitle>
					<CardDescription>邮箱、角色与部门由管理员在用户台账里维护。</CardDescription>
				</CardHeader>
				<CardContent className="pt-0">
					{profileQuery.isPending ? (
						<SkeletonForm rows={4} />
					) : !profile ? (
						<div className="py-6 text-center text-sm text-muted-foreground">读不到账号信息</div>
					) : (
						<>
							<DetailRow label="头像">
								<div className="flex flex-wrap items-center gap-3">
									<Avatar name={profile.name || profile.email} src={profile.image} size="2xl" />
									<div className="flex flex-col gap-2">
										<label className="inline-flex h-8 cursor-pointer items-center rounded-md border border-border bg-background px-3 text-xs font-medium hover:border-border-strong">
											{avatarUploading ? `上传中 ${avatarPercent}%` : "上传头像"}
											<input
												type="file"
												accept="image/*"
												className="hidden"
												disabled={avatarUploading || updateAvatar.isPending}
												onChange={(event) => void changeAvatar(event.target.files?.[0])}
											/>
										</label>
										{profile.image ? (
											<button
												type="button"
												className="text-left text-xs text-muted-foreground hover:text-foreground hover:underline disabled:opacity-50"
												disabled={updateAvatar.isPending}
												onClick={() => updateAvatar.mutate({ image: "" })}
											>
												移除头像
											</button>
										) : (
											<span className="text-xs text-muted-foreground">支持 JPG / PNG / WebP</span>
										)}
									</div>
								</div>
							</DetailRow>
							<DetailRow label="姓名">{profile.name || "(未填姓名)"}</DetailRow>
							<DetailRow label="邮箱">
								<span className="mr-2">{profile.email}</span>
								{profile.emailVerified ? (
									<Tag variant="secondary" className="gap-1">
										<BadgeCheck className="size-3" />
										已验证
									</Tag>
								) : (
									<Tag variant="outline" className="gap-1 text-muted-foreground">
										<MailWarning className="size-3" />
										未验证
									</Tag>
								)}
								{profile.emailVerified ? null : (
									<Button
										variant="ghost"
										size="sm"
										className="ml-1 h-6 px-2 text-xs"
										disabled={sendVerification.isPending}
										onClick={() => sendVerification.mutate()}
									>
										发送验证邮件
									</Button>
								)}
							</DetailRow>
							<DetailRow label="角色">
								{profile.roles.length === 0 ? (
									<span className="text-muted-foreground">(没有角色)</span>
								) : (
									<span>{profile.roles.map((role) => role.name).join("、")}</span>
								)}
							</DetailRow>
							<DetailRow label="所属部门">
								{profile.departments.length === 0 ? (
									<span className="text-muted-foreground">(没有部门)</span>
								) : (
									<span>{profile.departments.map((dept) => dept.name).join("、")}</span>
								)}
							</DetailRow>
							<DetailRow label="创建时间">{formatLocalMinute(profile.createdAt) || PLACEHOLDER_EMPTY}</DetailRow>
							<div className="mt-4 flex flex-wrap gap-1 border-t border-border pt-3">
								<Button variant="ghost" size="sm" onClick={openEmailDialog}>
									更换邮箱
								</Button>
								<Button variant="ghost" size="sm" onClick={openPasswordDialog}>
									修改密码
								</Button>
							</div>
						</>
					)}
				</CardContent>
			</Card>

			{profile && !profile.isAdmin ? (
				<Card>
					<CardHeader>
						<CardTitle>修改姓名</CardTitle>
						<CardDescription>只改显示名;登录邮箱由管理员维护。</CardDescription>
					</CardHeader>
					<CardContent className="flex flex-col gap-3 pt-0 sm:flex-row sm:items-end">
						<Input
							aria-label="姓名"
							value={name}
							onChange={(event) => setName(event.target.value)}
							placeholder="输入姓名"
						/>
						<Button
							onClick={saveName}
							disabled={updateName.isPending || name.trim() === "" || name.trim() === profile.name}
						>
							{updateName.isPending ? "保存中…" : "保存"}
						</Button>
					</CardContent>
				</Card>
			) : null}

			<Card>
				<CardHeader>
					<CardTitle>登录设备</CardTitle>
					<CardDescription>当前账号的有效会话;退出后该设备需要重新登录。</CardDescription>
				</CardHeader>
				<CardContent className="flex flex-col gap-3 pt-0">
					{sessionsQuery.isPending ? (
						<SkeletonList rows={3} avatar={false} />
					) : sessions.length === 0 ? (
						<p className="text-sm text-muted-foreground">暂无有效会话</p>
					) : (
						sessions.map((device) => (
							<div
								key={device.id}
								className="flex items-start justify-between gap-3 rounded-md border border-border px-3 py-2"
							>
								<div className="min-w-0">
									<p className="text-sm font-medium">
										{device.ip || "未知 IP"}
										{device.current ? <span className="ml-2 text-xs text-primary">当前设备</span> : null}
									</p>
									<p className="truncate text-xs text-muted-foreground">{device.userAgent || "未知设备"}</p>
									<p className="text-xs text-muted-foreground">
										登录于 {formatLocalMinute(device.createdAt) || PLACEHOLDER_EMPTY}
									</p>
								</div>
								{device.current ? null : (
									<Button
										variant="ghost"
										size="sm"
										disabled={revokeSession.isPending}
										onClick={() => revokeSession.mutate({ id: device.id })}
									>
										退出
									</Button>
								)}
							</div>
						))
					)}
					{sessions.some((device) => !device.current) ? (
						<div>
							<Button
								variant="outline"
								size="sm"
								disabled={revokeOtherSessions.isPending}
								onClick={() => revokeOtherSessions.mutate()}
							>
								退出其它设备
							</Button>
						</div>
					) : null}
				</CardContent>
			</Card>

			<Dialog open={emailOpen} onOpenChange={(next) => (changeEmail.isPending ? undefined : setEmailOpen(next))}>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-md`}>
					<DialogHeader>
						<DialogTitle>更换邮箱</DialogTitle>
						<DialogDescription>需要当前密码确认;确认邮件会发到新邮箱,点开链接后才会真正换绑。</DialogDescription>
					</DialogHeader>
					<DialogBody className="flex flex-col gap-3">
						<Input
							type="email"
							aria-label="新邮箱"
							autoComplete="email"
							value={newEmail}
							onChange={(event) => setNewEmail(event.target.value)}
							placeholder="新邮箱,例如 you@example.com"
						/>
						<PasswordInput
							aria-label="当前密码"
							autoComplete="current-password"
							value={emailPassword}
							onChange={(event) => setEmailPassword(event.target.value)}
							placeholder="当前密码(安全确认)"
						/>
					</DialogBody>
					<DialogFooter>
						<Button variant="ghost" disabled={changeEmail.isPending} onClick={() => setEmailOpen(false)}>
							取消
						</Button>
						<Button onClick={saveEmail} disabled={changeEmail.isPending || !newEmail.trim() || !emailPassword}>
							{changeEmail.isPending ? "发送中…" : "发确认邮件"}
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>

			<Dialog
				open={passwordOpen}
				onOpenChange={(next) => (changePassword.isPending ? undefined : setPasswordOpen(next))}
			>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-md`}>
					<DialogHeader>
						<DialogTitle>修改密码</DialogTitle>
						<DialogDescription>需要先验证当前密码;改完其它设备上的登录会立刻失效。</DialogDescription>
					</DialogHeader>
					<DialogBody className="flex flex-col gap-3">
						<PasswordInput
							aria-label="当前密码"
							autoComplete="current-password"
							value={currentPassword}
							onChange={(event) => setCurrentPassword(event.target.value)}
							placeholder="当前密码"
						/>
						<PasswordInput
							aria-label="新密码"
							autoComplete="new-password"
							value={newPassword}
							onChange={(event) => setNewPassword(event.target.value)}
							placeholder="新密码(至少 8 位)"
						/>
						<PasswordInput
							aria-label="确认新密码"
							autoComplete="new-password"
							value={confirmPassword}
							onChange={(event) => setConfirmPassword(event.target.value)}
							placeholder="再输一次新密码"
						/>
					</DialogBody>
					<DialogFooter>
						<Button variant="ghost" disabled={changePassword.isPending} onClick={() => setPasswordOpen(false)}>
							取消
						</Button>
						<Button
							onClick={savePassword}
							disabled={changePassword.isPending || !currentPassword || !newPassword || !confirmPassword}
						>
							{changePassword.isPending ? "修改中…" : "修改密码"}
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
		</PageFrame>
	);
}

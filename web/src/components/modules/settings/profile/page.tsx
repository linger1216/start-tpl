import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { BadgeCheck, Camera, KeyRound, MailWarning, MonitorSmartphone, ShieldCheck, UserRound } from "lucide-react";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { PasswordInput } from "#/components/modules/shared/password-input";
import { Avatar } from "#/components/ui/avatar";
import { Button } from "#/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "#/components/ui/card";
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
import { Label } from "#/components/ui/label";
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
import { cn } from "#/lib/utils";

/**
 * 个人资料 —— 任何登录者都能进,入口在顶栏用户菜单。
 *
 * 版式参考 Finexy Account 页:左侧纵向分区导航(Person / Security / Devices),右侧是
 * 卡片化的个人信息与只读组织字段。只读本人数据(后端按会话取);姓名(非管理员)可自助修改,
 * 邮箱与密码通过文字按钮弹窗修改,邮箱、角色、部门、手机仍由管理员在用户台账里维护。
 */

type ProfileSection = "profile" | "security" | "sessions";

const SECTIONS = [
	{ key: "profile", label: "个人资料", Icon: UserRound },
	{ key: "security", label: "账号安全", Icon: ShieldCheck },
	{ key: "sessions", label: "登录设备", Icon: MonitorSmartphone },
] as const satisfies readonly { key: ProfileSection; label: string; Icon: typeof UserRound }[];

function EmailVerifiedTag({ verified }: { verified: boolean }) {
	return verified ? (
		<Tag variant="secondary" className="h-5 gap-1 px-2 text-xs">
			<BadgeCheck className="size-3" />
			已验证
		</Tag>
	) : (
		<Tag variant="outline" className="h-5 gap-1 px-2 text-xs text-muted-foreground">
			<MailWarning className="size-3" />
			未验证
		</Tag>
	);
}

function ProfileField({
	id,
	label,
	aside,
	hint,
	children,
}: {
	id: string;
	label: string;
	aside?: ReactNode;
	hint?: ReactNode;
	children: ReactNode;
}) {
	return (
		<div className="flex flex-col gap-1.5">
			<div className="flex items-center justify-between gap-2">
				<Label htmlFor={id}>{label}</Label>
				{aside}
			</div>
			{children}
			{hint ? <p className="text-xs text-muted-foreground">{hint}</p> : null}
		</div>
	);
}

export function SettingsProfilePage({ verifyToken }: { verifyToken?: string }) {
	const queryClient = useQueryClient();
	const navigate = useNavigate();
	const handledToken = useRef<string | null>(null);
	const profileQuery = useQuery(profileQueryOptions());
	const profile = profileQuery.data;
	const sessionsQuery = useQuery(sessionsQueryOptions());
	const sessions = sessionsQuery.data ?? [];

	const [section, setSection] = useState<ProfileSection>("profile");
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

	const orgLine = profile
		? [...profile.roles.map((role) => role.name), ...profile.departments.map((dept) => dept.name)].join(" · ")
		: "";
	const nameDirty = Boolean(profile) && name.trim() !== profile?.name && name.trim() !== "";

	return (
		<PageFrame className="w-full max-w-5xl">
			<PageHeader title="个人资料" description="管理你的个人资料、账号安全与登录设备。" descriptionInline />

			<div className="grid gap-4 md:grid-cols-[220px_minmax(0,1fr)]">
				<Card className="h-fit gap-1 p-2 md:sticky md:top-4">
					<nav aria-label="个人资料分区" className="flex gap-1 overflow-x-auto md:flex-col">
						{SECTIONS.map((item) => {
							const active = section === item.key;
							return (
								<button
									key={item.key}
									type="button"
									aria-current={active ? "page" : undefined}
									onClick={() => setSection(item.key)}
									className={cn(
										"flex shrink-0 items-center gap-2.5 rounded-full px-3.5 py-2 text-left text-sm font-medium transition-colors duration-150 ease-brand",
										active
											? "bg-primary text-primary-foreground"
											: "text-muted-foreground hover:bg-secondary hover:text-foreground",
									)}
								>
									<item.Icon className="size-4 shrink-0" aria-hidden />
									<span className="whitespace-nowrap">{item.label}</span>
								</button>
							);
						})}
					</nav>
				</Card>

				<div className="flex min-w-0 flex-col gap-4">
					{profileQuery.isPending ? (
						<Card>
							<CardHeader>
								<CardTitle>个人信息</CardTitle>
								<CardDescription>正在读取账号信息…</CardDescription>
							</CardHeader>
							<CardContent className="pt-0">
								<SkeletonForm rows={5} />
							</CardContent>
						</Card>
					) : !profile ? (
						<Card>
							<CardContent className="py-16 text-center text-sm text-muted-foreground">读不到账号信息</CardContent>
						</Card>
					) : section === "profile" ? (
						<>
							<Card>
								<CardHeader className="flex-row items-start justify-between gap-3">
									<div className="flex flex-col gap-1">
										<CardTitle>个人信息</CardTitle>
										<CardDescription>这是其他人在系统里看到的你。</CardDescription>
									</div>
									{profile.isAdmin ? null : (
										<Button size="sm" onClick={saveName} disabled={updateName.isPending || !nameDirty}>
											{updateName.isPending ? "保存中…" : "保存更改"}
										</Button>
									)}
								</CardHeader>
								<CardContent className="flex flex-col gap-6 pt-0">
									<div className="flex flex-wrap items-center gap-4">
										<div className="relative shrink-0">
											<Avatar name={profile.name || profile.email} src={profile.image} size="2xl" />
											<label
												className={cn(
													"absolute -right-1 -bottom-1 grid size-8 cursor-pointer place-items-center rounded-full border-2 border-card bg-secondary text-foreground shadow-soft transition-colors hover:bg-hover",
													(avatarUploading || updateAvatar.isPending) && "pointer-events-none opacity-60",
												)}
												title="上传头像"
											>
												<Camera className="size-3.5" aria-hidden />
												<span className="sr-only">上传头像</span>
												<input
													type="file"
													accept="image/*"
													className="hidden"
													disabled={avatarUploading || updateAvatar.isPending}
													onChange={(event) => void changeAvatar(event.target.files?.[0])}
												/>
											</label>
										</div>
										<div className="min-w-0">
											<p className="text-lg leading-snug font-semibold text-foreground">
												{profile.name || "(未填姓名)"}
											</p>
											<p className="mt-1 text-sm text-muted-foreground">{orgLine || profile.email}</p>
											<div className="mt-2 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
												{profile.isAdmin ? (
													<Tag variant="secondary" className="h-5 px-2 text-xs">
														管理员
													</Tag>
												) : null}
												{avatarUploading ? (
													<span>上传中 {avatarPercent}%</span>
												) : (
													<span>点击相机图标上传头像，支持 JPG / PNG / WebP</span>
												)}
												{profile.image ? (
													<button
														type="button"
														className="text-xs text-muted-foreground hover:text-foreground hover:underline disabled:opacity-50"
														disabled={updateAvatar.isPending}
														onClick={() => updateAvatar.mutate({ image: "" })}
													>
														移除头像
													</button>
												) : null}
											</div>
										</div>
									</div>

									<div className="grid gap-4 sm:grid-cols-2">
										<ProfileField
											id="profile-name"
											label="姓名"
											hint={profile.isAdmin ? "管理员账号的姓名由登录服务管理。" : "显示名，会出现在页头与记录里。"}
										>
											<Input
												id="profile-name"
												value={name}
												readOnly={profile.isAdmin}
												onChange={(event) => setName(event.target.value)}
												placeholder="输入姓名"
											/>
										</ProfileField>
										<ProfileField
											id="profile-email"
											label="邮箱"
											aside={<EmailVerifiedTag verified={profile.emailVerified} />}
											hint="用于登录与接收通知。"
										>
											<Input id="profile-email" value={profile.email} readOnly />
										</ProfileField>
										<ProfileField id="profile-phone" label="手机号" hint="由管理员在用户台账里维护。">
											<Input id="profile-phone" value={profile.phone ?? ""} placeholder="未填写" readOnly />
										</ProfileField>
									</div>
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>组织信息</CardTitle>
									<CardDescription>角色与所属部门由管理员在用户台账里维护。</CardDescription>
								</CardHeader>
								<CardContent className="pt-0">
									<div className="grid gap-4 sm:grid-cols-2">
										<ProfileField id="profile-roles" label="角色">
											<Input
												id="profile-roles"
												value={profile.roles.map((role) => role.name).join("、")}
												placeholder="(没有角色)"
												readOnly
											/>
										</ProfileField>
										<ProfileField id="profile-departments" label="所属部门">
											<Input
												id="profile-departments"
												value={profile.departments.map((dept) => dept.name).join("、")}
												placeholder="(没有部门)"
												readOnly
											/>
										</ProfileField>
									</div>
								</CardContent>
							</Card>
						</>
					) : section === "security" ? (
						<Card>
							<CardHeader>
								<CardTitle>账号安全</CardTitle>
								<CardDescription>管理登录邮箱与密码；敏感操作需要验证当前密码。</CardDescription>
							</CardHeader>
							<CardContent className="flex flex-col gap-5 pt-0">
								<div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
									<div className="flex min-w-0 flex-1 flex-col gap-1.5">
										<div className="flex items-center gap-2">
											<Label htmlFor="security-email">登录邮箱</Label>
											<EmailVerifiedTag verified={profile.emailVerified} />
										</div>
										<Input id="security-email" value={profile.email} readOnly />
										<p className="text-xs text-muted-foreground">
											{profile.emailVerified
												? "邮箱已验证，可用于找回密码与接收通知。"
												: "尚未验证，请到当前邮箱查收验证邮件。"}
										</p>
									</div>
									<div className="flex shrink-0 flex-wrap gap-2 sm:pt-6">
										{profile.emailVerified ? null : (
											<Button
												variant="outline"
												size="sm"
												disabled={sendVerification.isPending}
												onClick={() => sendVerification.mutate()}
											>
												{sendVerification.isPending ? "发送中…" : "发送验证邮件"}
											</Button>
										)}
										<Button variant="outline" size="sm" onClick={openEmailDialog}>
											更换邮箱
										</Button>
									</div>
								</div>

								<div className="flex flex-col gap-3 border-t border-border pt-5 sm:flex-row sm:items-start sm:justify-between">
									<div className="flex min-w-0 flex-1 flex-col gap-1.5">
										<Label>登录密码</Label>
										<div className="flex h-9 items-center rounded-md border border-border bg-secondary/40 px-3.5 text-sm text-muted-foreground">
											已设置 · 建议定期更换
										</div>
										<p className="text-xs text-muted-foreground">改完其它设备上的登录会立刻失效。</p>
									</div>
									<div className="shrink-0 sm:pt-6">
										<Button variant="outline" size="sm" onClick={openPasswordDialog}>
											<KeyRound className="size-3.5" />
											修改密码
										</Button>
									</div>
								</div>
							</CardContent>
						</Card>
					) : (
						<Card>
							<CardHeader>
								<CardTitle>登录设备</CardTitle>
								<CardDescription>当前账号的有效会话；退出后该设备需要重新登录。</CardDescription>
							</CardHeader>
							<CardContent className="flex flex-col gap-4 pt-0">
								{sessionsQuery.isPending ? (
									<SkeletonList rows={3} avatar={false} />
								) : sessions.length === 0 ? (
									<p className="py-6 text-center text-sm text-muted-foreground">暂无有效会话</p>
								) : (
									<div className="flex flex-col divide-y divide-border overflow-hidden rounded-xl border border-border">
										{sessions.map((device) => (
											<div key={device.id} className="flex items-start justify-between gap-3 px-3.5 py-3">
												<div className="flex min-w-0 items-start gap-3">
													<span className="mt-0.5 grid size-8 shrink-0 place-items-center rounded-lg bg-secondary text-muted-foreground">
														<MonitorSmartphone className="size-4" aria-hidden />
													</span>
													<div className="min-w-0">
														<p className="flex flex-wrap items-center gap-2 text-sm font-medium text-foreground">
															{device.ip || "未知 IP"}
															{device.current ? (
																<Tag variant="secondary" className="h-5 px-2 text-xs text-primary">
																	当前设备
																</Tag>
															) : null}
														</p>
														<p className="mt-0.5 truncate text-xs text-muted-foreground">
															{device.userAgent || "未知设备"}
														</p>
														<p className="mt-0.5 text-xs text-muted-foreground">
															登录于 {formatLocalMinute(device.createdAt) || PLACEHOLDER_EMPTY}
														</p>
													</div>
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
										))}
									</div>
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
					)}
				</div>
			</div>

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

import { ImagePlus } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import type { UserRow } from "#/components/modules/settings/users/table";
import { DetailMeta } from "#/components/modules/shared/detail-dialog";
import { FileDropzone } from "#/components/modules/shared/file-dropzone";
import { PasswordInput } from "#/components/modules/shared/password-input";
import { ActionButton } from "#/components/ui/action-button";
import { Avatar } from "#/components/ui/avatar";
import { Button } from "#/components/ui/button";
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
import { Label } from "#/components/ui/label";
import { MultiSelect, type MultiSelectOption } from "#/components/ui/multi-select";
import { Switch } from "#/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { useFileUpload } from "#/hooks/use-file-upload";

export type UserFormPayload = {
	name: string;
	email: string;
	phone: string;
	/** 新建时为初始密码;编辑时为管理员重置密码(留空表示不改) */
	password: string;
	image: string;
	status: number;
	emailVerified: boolean;
	roleIds: string[];
	departmentIds: string[];
};

/**
 * 用户表单(新建 / 编辑)—— **三个 tab**:基本信息 / 部门 / 角色。
 *
 * 版式规矩(编辑弹窗统一,见 `doc/界面约定.md`):
 *  - **宽度不动**(`sm:max-w-2xl`)—— 新建 / 编辑同一个宽度;
 *  - **高度随内容长、封顶 `max-h-[85vh]`**:弹窗本体不出滚动条,内容区(`DialogBody`)自己滚,header / footer 钉住;
 *  - **每个 tab 自己带 `[取消] [保存]`**;对话框页脚只放**创建·更新时间**;
 *  - **切 tab 不丢已填内容** —— 字段状态都在本组件里,与 tab 挂载无关(Base UI 只挂载当前面板,
 *    所以千万别把字段的 state 放进 tab 里)。
 *
 * 新建时**没有**「部门 / 角色」两个 tab:账号还没建出来,没什么可分配的
 * (`signUpEmail` 只能建账号;建完在「编辑」里分配)。说明文案里写清楚,免得人以为"建的时候漏了"。
 */
export function SettingsUsersForm({
	user,
	creating,
	open,
	pending,
	roles,
	departments,
	onOpenChange,
	onSubmit,
}: {
	/** 编辑哪一行(creating 时忽略) */
	user: UserRow | null;
	creating: boolean;
	open: boolean;
	pending: boolean;
	/** 可分配的全局角色(来自 `role.list`) */
	roles: MultiSelectOption[];
	/** 可加入的部门(来自 `department.tree`) */
	departments: MultiSelectOption[];
	onOpenChange: (next: boolean) => void;
	onSubmit: (payload: UserFormPayload) => void;
}) {
	const [name, setName] = useState("");
	const [email, setEmail] = useState("");
	const [phone, setPhone] = useState("");
	const [password, setPassword] = useState("");
	const [image, setImage] = useState("");
	const [status, setStatus] = useState(1);
	const [avatarUploading, setAvatarUploading] = useState(false);
	const [avatarPercent, setAvatarPercent] = useState(0);
	const { upload } = useFileUpload();

	async function handleAvatar(file: File) {
		setAvatarUploading(true);
		setAvatarPercent(0);
		const result = await upload(file, "public", setAvatarPercent);
		setAvatarUploading(false);
		if (!result.ok) {
			toast.error(result.message);
			return;
		}
		const url = result.row.thumbUrl;
		if (!url) {
			toast.error("上传成功,但没拿到可访问地址");
			return;
		}
		setImage(url);
		toast.success(result.instant ? "相同图片已存在,直接复用了" : "头像已上传", { description: "记得点「保存」" });
	}

	const [emailVerified, setEmailVerified] = useState(false);
	const [roleIds, setRoleIds] = useState<string[]>([]);
	const [departmentIds, setDepartmentIds] = useState<string[]>([]);
	const [tab, setTab] = useState("basic");

	// 打开时把当前值灌进来(关掉不清,免得关闭动画期间闪一下空值);顺便把 tab 复位 —— 免得上次停在"角色"上
	useEffect(() => {
		if (!open) return;
		setName(user?.name ?? "");
		setEmail(user?.email ?? "");
		setPhone(user?.phone ?? "");
		setPassword("");
		setImage(user?.image ?? "");
		setStatus(user?.status ?? 1);
		setEmailVerified(user?.emailVerified ?? false);
		setRoleIds(user?.roleIds ?? []);
		setDepartmentIds(user?.departmentIds ?? []);
		setTab("basic");
	}, [open, user]);

	const invalid =
		name.trim().length === 0 ||
		email.trim().length === 0 ||
		(creating ? password.length < 8 : password.length > 0 && password.length < 8);

	function submit() {
		onSubmit({
			name: name.trim(),
			email: email.trim(),
			phone: phone.trim(),
			password,
			image: image.trim(),
			status,
			emailVerified,
			roleIds,
			departmentIds,
		});
	}

	/** 每个 tab 底部都长这样:左「取消」、右该 tab 的动作(三个 tab 共用一个提交 —— 都是同一张表的字段) */
	const actions = (
		<div className="flex shrink-0 items-center justify-end gap-2 pt-3">
			<Button variant="ghost" disabled={pending} onClick={() => onOpenChange(false)}>
				取消
			</Button>
			<Button disabled={pending || invalid} onClick={submit}>
				{pending ? "保存中…" : creating ? "创建账号" : "保存"}
			</Button>
		</div>
	);

	return (
		<Dialog open={open} onOpenChange={(next) => (pending ? undefined : onOpenChange(next))}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle>{creating ? "新建用户" : `编辑用户 · ${user?.name ?? ""}`}</DialogTitle>
					<DialogDescription>
						{creating
							? "填写邮箱与初始密码;创建后把密码交给本人。"
							: "改姓名 / 邮箱 / 头像 / 邮箱验证状态 / 部门 / 角色。"}
					</DialogDescription>
				</DialogHeader>

				<Tabs variant="card" value={tab} onValueChange={setTab} className="flex min-h-0 flex-1 flex-col">
					<TabsList className="shrink-0">
						<TabsTrigger value="basic">基本信息</TabsTrigger>
						{creating ? null : (
							<TabsTrigger value="departments" count={departmentIds.length}>
								部门
							</TabsTrigger>
						)}
						{creating ? null : (
							<TabsTrigger value="roles" count={roleIds.length}>
								角色
							</TabsTrigger>
						)}
					</TabsList>

					{/* ── 基本信息 ─────────────────────────────────────────── */}
					<TabsContent value="basic" className="flex min-h-0 flex-1 flex-col">
						{/* 字段区自己滚(DialogBody):弹窗本体不出滚动条,高度随内容长、封顶 85vh */}
						<DialogBody className="flex flex-col pr-1">
							<DetailRow label="姓名" htmlFor="user-form-name">
								<Input
									id="user-form-name"
									value={name}
									placeholder="如:张三"
									className="h-8 text-sm"
									onChange={(event) => setName(event.target.value)}
								/>
							</DetailRow>
							{!creating ? (
								<DetailRow label="联系电话" htmlFor="user-form-phone">
									<Input
										id="user-form-phone"
										type="tel"
										value={phone}
										placeholder="用于短信通知"
										className="h-8 text-sm"
										onChange={(event) => setPhone(event.target.value)}
									/>
								</DetailRow>
							) : null}
							<DetailRow label="邮箱(登录名)" htmlFor="user-form-email">
								<Input
									id="user-form-email"
									type="email"
									value={email}
									placeholder="name@example.com"
									className="h-8 text-sm"
									onChange={(event) => setEmail(event.target.value)}
								/>
							</DetailRow>
							{creating ? (
								<DetailRow label="初始密码" htmlFor="user-form-password" hint="至少 8 位">
									<PasswordInput
										id="user-form-password"
										value={password}
										placeholder="交给本人后让他自己改"
										className="h-8 text-sm"
										onChange={(event) => setPassword(event.target.value)}
									/>
								</DetailRow>
							) : (
								<>
									<DetailRow label="头像">
										<div className="flex items-start gap-3">
											<Avatar name={name || "?"} src={image} size="2xl" />
											<div className="flex min-w-0 flex-1 flex-col gap-2">
												<FileDropzone
													accept=".jpg,.jpeg,.png,.gif,.webp"
													maxSizeMb={5}
													disabled={avatarUploading}
													icon={<ImagePlus className="size-4 text-muted-foreground" />}
													label={image ? "换一张头像" : "上传头像"}
													hint="png / jpg / webp,不超过 5MB;上传到公开桶,可直接访问"
													onFile={(file) => void handleAvatar(file)}
												/>
												{avatarUploading ? (
													<span className="text-xs text-muted-foreground">上传中 {avatarPercent}%</span>
												) : null}
												{image ? (
													<span className="flex items-center gap-2 text-xs text-muted-foreground">
														<span className="min-w-0 truncate font-mono">{image}</span>
														<ActionButton onClick={() => setImage("")}>移除</ActionButton>
													</span>
												) : null}
											</div>
										</div>
									</DetailRow>
									<DetailRow label="邮箱已验证" htmlFor="user-form-emailVerified">
										<Switch aria-label="邮箱已验证" checked={emailVerified} onCheckedChange={setEmailVerified} />
									</DetailRow>
									<DetailRow label="启用账号" htmlFor="user-form-status">
										<Switch
											aria-label="启用账号"
											checked={status === 1}
											onCheckedChange={(next) => setStatus(next ? 1 : 0)}
										/>
									</DetailRow>
									<DetailRow label="重置密码(留空不改)" htmlFor="user-form-password">
										<PasswordInput
											id="user-form-password"
											value={password}
											placeholder="至少 8 位,保存后该用户需重新登录"
											className="h-8 text-sm"
											onChange={(event) => setPassword(event.target.value)}
										/>
									</DetailRow>
								</>
							)}
						</DialogBody>
						{actions}
					</TabsContent>

					{/* ── 部门(组织架构,不影响权限)─────────────────────────── */}
					<TabsContent value="departments" className="flex min-h-0 flex-1 flex-col">
						<div className="flex min-h-0 flex-1 flex-col gap-1">
							<Label className="text-xs">
								部门
								<span className="ml-1 font-normal text-muted-foreground">
									组织架构,一个人可以同时属于多个部门(不影响权限)
								</span>
							</Label>
							<MultiSelect
								options={departments}
								value={departmentIds}
								onChange={setDepartmentIds}
								placeholder="搜索部门名…"
								emptyText="没有匹配的部门"
								maxRender={30}
								fill
							/>
						</div>
						{actions}
					</TabsContent>

					{/* ── 角色(全局,决定看得到哪些菜单)───────────────────── */}
					<TabsContent value="roles" className="flex min-h-0 flex-1 flex-col">
						<div className="flex min-h-0 flex-1 flex-col gap-1">
							<Label className="text-xs">
								角色(全局)
								<span className="ml-1 font-normal text-muted-foreground">决定能看见哪些菜单,多个角色取并集</span>
							</Label>
							<MultiSelect
								options={roles}
								value={roleIds}
								onChange={setRoleIds}
								placeholder="搜索角色名…"
								emptyText="还没有角色 —— 先去「角色管理」建一个"
								fill
							/>
						</div>
						{actions}
					</TabsContent>
				</Tabs>

				{/* 页脚只放时间行;**没有时间可显示就整条不渲染**(新建时它是空的,白占 70px) */}
				{user ? (
					<DialogFooter className="mt-0">
						<DetailMeta meta={{ id: user.id, createdAt: user.createdAt, updatedAt: user.updatedAt }} />
					</DialogFooter>
				) : null}
			</DialogContent>
		</Dialog>
	);
}

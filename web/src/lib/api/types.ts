/** 系统设置四个模块的出参形状(与旧 tRPC 契约一致)。 */

export type MenuRow = {
	id: string;
	parentId: string | null;
	name: string;
	path: string;
	icon: string | null;
	sort: number;
	visible: number;
	status: number;
	type: number;
	perm: string | null;
	createdAt: string | null;
	updatedAt: string | null;
};

export type MenuMine = { rows: MenuRow[] | null; perms: string[] | null };

export type DepartmentRow = {
	id: string;
	parentId: string | null;
	name: string;
	sort: number;
	status: number;
	remark: string | null;
	createdAt: string | null;
	updatedAt: string | null;
};

export type DepartmentMember = {
	id: string;
	userId: string;
	userName: string;
	userEmail: string;
	roleNames: string[];
};

export type RoleRow = {
	id: string;
	name: string;
	sort: number;
	status: number;
	remark: string | null;
	createdAt: string | null;
	updatedAt: string | null;
	memberCount: number;
};

export type RoleUser = {
	id: string;
	userId: string;
	userName: string;
	userEmail: string;
	departmentNames: string[];
};

export type UserRow = {
	id: string;
	name: string;
	email: string;
	phone: string | null;
	status: number;
	emailVerified: boolean;
	image: string | null;
	lockedUntil: string | null;
	createdAt: string | null;
	updatedAt: string | null;
	departmentIds: string[];
	departmentNames: string[];
	roleIds: string[];
	roleNames: string[];
};

export type UserPage = {
	rows: UserRow[];
	total: number;
	page: number;
	pageSize: number;
	stats: { total: number; assigned: number };
};

export type UserRoleRef = { roleId: string; roleName: string };

export type DictRowShape = {
	id: string;
	code: string;
	name: string;
	items: Array<{ label: string; value: string }>;
	remark: string | null;
	status: number;
	createTime: string | null;
	updateTime: string | null;
	createdAt?: string | null;
	updatedAt?: string | null;
};

export type ParaOptionShape = { label: string; value: string };
export type ParaOptionsShape = {
	source: "custom" | "dict" | "";
	values?: ParaOptionShape[];
	code?: string;
};

export type ParaRowShape = {
	id: string;
	key: string;
	value: string;
	type: number;
	group: string | null;
	remark: string | null;
	editable: boolean;
	status: number;
	options: ParaOptionsShape | null;
	createdAt: string | null;
	updatedAt: string | null;
};

export type DictOptionRef = { code: string; name: string };

export type TagRowShape = {
	id: string;
	parentId: string | null;
	label: string;
	value: string | null;
	desc: string | null;
	sort: number;
	createTime: string | null;
	updateTime: string | null;
	createdAt?: string | null;
	updatedAt?: string | null;
};

export type LogRowShape = {
	id: string;
	traceId: string;
	path: string;
	label: string | null;
	type: string | null;
	operatorId: string | null;
	operatorName: string | null;
	ip: string | null;
	target: string | null;
	status: number;
	errorCode: string | null;
	errorMessage: string | null;
	input: string | null;
	beforeData?: string | null;
	afterData?: string | null;
	durationMs: number;
	createTime: string | null;
	createdAt?: string | null;
};

export type DataScopeColumn = { column: string; label: string; dataType: string };
export type DataScopeResource = { table: string; label: string; pk: string | null; columns: DataScopeColumn[] };
export type DataScopePluginOption = {
	key: string;
	label: string;
	valueKeys: string[];
	builtin: boolean;
	impl: string;
	remark?: string;
};
export type DataScopeRow = {
	id: string;
	status: number;
	subject: string;
	subjectLabel: string;
	resource: string;
	resourceLabel: string;
	column: string | null;
	columnLabel: string | null;
	valueKey: string | null;
	pluginKey: string | null;
	pluginLabel: string | null;
	remark: string;
	createdAt: string | null;
	updatedAt: string | null;
};
export type DataPluginOutput = { key: string; value: string };
export type DataPluginRow = {
	id: string;
	pluginKey: string;
	label: string;
	outputValues: DataPluginOutput[];
	status: number;
	remark: string;
	createdAt: string | null;
	updatedAt: string | null;
};
export type DataPluginList = { builtin: DataScopePluginOption[]; custom: DataPluginRow[] };
export type PolicyNameMine = { name: string; mine: boolean };
export type DataScopeRuleAccount = {
	id: string;
	subject: string;
	matched: boolean;
	effect: "all" | "filter" | "empty" | "skipped" | "not-matched";
	detail: string;
	values: string[] | null;
};
export type DataScopeSQL = { text: string; params: Array<string | number | boolean | null> };
export type DataScopeTrial = {
	visible: number;
	total: number;
	condition: string;
	sample: string[];
	rules: DataScopeRuleAccount[];
	rows: Array<Record<string, unknown>>;
	warning?: string;
	sql?: { count: DataScopeSQL; rows: DataScopeSQL };
	userId: string;
	userName: string;
	isMe: boolean;
	roles: string[];
	ancestors: PolicyNameMine[];
	children: PolicyNameMine[];
	resourceLabel: string;
	trialRule: { id: string; status: number; subject: string; subjectLabel: string } | null;
};
export type DataPluginTest = {
	pluginKey: string;
	userName: string;
	isMe: boolean;
	roles: string[];
	ancestors: PolicyNameMine[];
	children: PolicyNameMine[];
	rows: Array<Record<string, string>>;
	message?: string;
};

export type ScheduledJob = {
	id: string;
	name: string;
	handler: string;
	enabled: boolean;
	intervalSeconds: number;
	cronExpression: string | null;
	timezone: string;
	timeoutSeconds: number;
	nextRunAt: string | null;
	lockedUntil: string | null;
};
export type JobExecution = {
	id: string;
	status: "running" | "success" | "failed";
	error: string | null;
	durationMs: number | null;
	startedAt: string;
	finishedAt: string | null;
};

export type DataBureauResource = {
	id: string;
	name: string;
};

export type GlobalEyeAccount = {
	username: string;
};

export type GlobalEyeNodeKind = "org" | "device" | "channel";
export type GlobalEyeNode = {
	id: string;
	parentId: string | null;
	name: string;
	sort: number;
	kind: GlobalEyeNodeKind;
	online: boolean | null;
	raw: Record<string, unknown>;
};
export type GlobalEyeTreeNode = GlobalEyeNode & {
	depth: number;
	children: GlobalEyeTreeNode[];
};

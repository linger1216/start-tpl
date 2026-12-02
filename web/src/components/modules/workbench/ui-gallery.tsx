/** 工作台组件示例：受控组件均可直接交互。 */

import { Building2, CalendarClock, Flag, KeyRound, Users } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { FileDropzone } from "#/components/modules/shared/file-dropzone";
import { FilterChipBar, type FilterChipGroup } from "#/components/modules/shared/filter-chips";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { Cell, Group } from "#/components/modules/workbench/ui-gallery-layout";
import { ModuleGallery } from "#/components/modules/workbench/ui-gallery-modules";
import { UiGalleryTable } from "#/components/modules/workbench/ui-gallery-table";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Avatar } from "#/components/ui/avatar";
import {
	Breadcrumb,
	BreadcrumbItem,
	BreadcrumbLink,
	BreadcrumbList,
	BreadcrumbPage,
	BreadcrumbSeparator,
} from "#/components/ui/breadcrumb";
import { Button, buttonVariants } from "#/components/ui/button";
import { ButtonGroup, ButtonGroupSeparator, ButtonGroupText } from "#/components/ui/button-group";
import { Calendar } from "#/components/ui/calendar";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "#/components/ui/card";
import { Checkbox } from "#/components/ui/checkbox";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "#/components/ui/collapsible";
import { DatePicker } from "#/components/ui/date-picker";
import { DateRangePicker } from "#/components/ui/date-range-picker";
import { DetailRow } from "#/components/ui/detail-row";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "#/components/ui/dialog";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuGroup,
	DropdownMenuItem,
	DropdownMenuLabel,
	DropdownMenuSeparator,
	DropdownMenuShortcut,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { Input } from "#/components/ui/input";
import { InputNumber } from "#/components/ui/input-number";
import { JsonBlock } from "#/components/ui/json-block";
import { Label } from "#/components/ui/label";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { Radio, RadioGroup } from "#/components/ui/radio-group";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Reveal } from "#/components/ui/reveal";
import { ScoreText } from "#/components/ui/score-text";
import { SearchSelect } from "#/components/ui/search-select";
import {
	Select,
	SelectContent,
	SelectGroup,
	SelectItem,
	SelectLabel,
	SelectTrigger,
	SelectValue,
} from "#/components/ui/select";
import { Separator } from "#/components/ui/separator";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle, SheetTrigger } from "#/components/ui/sheet";
import { Skeleton, SkeletonCards, SkeletonTable } from "#/components/ui/skeleton";
import { Slider } from "#/components/ui/slider";
import { Spinner } from "#/components/ui/spinner";
import { Switch } from "#/components/ui/switch";
import { Table, TableHead, TableHeader, TableRow } from "#/components/ui/table";
import { TableResizeHandle } from "#/components/ui/table-resize-handle";
import {
	TAB_VARIANT_META,
	TABS_VARIANTS,
	Tabs,
	TabsContent,
	TabsList,
	TabsTrigger,
	type TabVariant,
} from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { TagInput } from "#/components/ui/tag-input";
import { TagList } from "#/components/ui/tag-list";
import { Textarea } from "#/components/ui/textarea";
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "#/components/ui/tooltip";
import { DocDot, KpiValue, MetaRow, PageTitle } from "#/components/ui/typography";
import { PLACEHOLDER_EMPTY } from "#/lib/constants";

/**
 * `StatCards` 示例数据 —— 三种口径 + 三种色相,顺带展示 `unit` / `description` 的落位。
 * `Icon` 必须是 lucide 图标(`StatItem.Icon` 的类型是 `LucideIcon`)。
 */
const DEMO_STATS: StatItem[] = [
	{
		key: "users",
		label: "用户总数",
		value: 128,
		unit: "人",
		Icon: Users,
		tone: "bg-hue-blue-soft text-hue-blue-fg",
		description: "账号由登录服务管理",
	},
	{
		key: "depts",
		label: "部门数",
		value: 12,
		unit: "个",
		Icon: Building2,
		tone: "bg-hue-violet-soft text-hue-violet-fg",
	},
	{
		key: "roles",
		label: "角色数",
		value: 4,
		unit: "个",
		Icon: KeyRound,
		tone: "bg-hue-teal-soft text-hue-teal-fg",
		description: "全局定义",
	},
];

/** 画廊用的两组胶囊:一组多选(优先级)、一组单选(期限) */
const GALLERY_CHIP_GROUPS: readonly FilterChipGroup[] = [
	{
		key: "priority",
		label: "优先级",
		Icon: Flag,
		multiple: true,
		options: [
			{ value: "0", label: "P0 · 最高" },
			{ value: "1", label: "P1 · 高" },
			{ value: "2", label: "P2 · 普通" },
		],
	},
	{
		key: "deadline",
		label: "期限",
		Icon: CalendarClock,
		options: [
			{ value: "soon", label: "临期", activeClassName: "bg-warn-soft text-warn-fg" },
			{ value: "overdue", label: "超期", activeClassName: "bg-danger-soft text-danger-fg" },
		],
	},
];

export function UiGallery() {
	// 受控组件的状态集中在这里 —— 每个示例都给成"能直接抄走"的形态
	const [switchOn, setSwitchOn] = useState(true);
	const [checkOn, setCheckOn] = useState(false);
	const [sliderVal, setSliderVal] = useState(40);
	const [numVal, setNumVal] = useState(8);
	const [selectVal, setSelectVal] = useState("b");
	const [searchVal, setSearchVal] = useState<string | undefined>("sh");
	const [tags, setTags] = useState<Array<{ value: string }>>([{ value: "紧急" }]);
	const [fileName, setFileName] = useState<string | null>(null);
	const [dialogOpen, setDialogOpen] = useState(false);
	const [confirmOpen, setConfirmOpen] = useState(false);
	const [collapsedOpen, setCollapsedOpen] = useState(false);
	const [date, setDate] = useState("");
	const [radio, setRadio] = useState("a");
	const [day, setDay] = useState<Date | undefined>(undefined);
	/** 画廊里的筛选胶囊组:自己带状态,给「单选 / 多选」两种组各一组 */
	const [galleryChips, setGalleryChips] = useState<Record<string, string[]>>({
		priority: ["0"],
		deadline: [],
	});
	const [range, setRange] = useState<{ from?: string; to?: string }>({
		from: "2026-09-01",
		to: "2026-09-07",
	});

	return (
		<div className="space-y-4">
			<nav aria-label="组件分类" className="flex flex-wrap gap-2">
				{["基础录入", "展示与反馈", "按钮与动作", "浮层与导航", "日期", "通用交互件(shared)"].map((category) => (
					<a
						key={category}
						href={`#${category}`}
						className="rounded-md border border-border bg-card px-3 py-1.5 text-sm text-muted-foreground hover:border-border-strong hover:text-foreground"
					>
						{category}
					</a>
				))}
			</nav>
			{/* 台账表格:一格里塞不下,给它整宽卡片(见文件头最后一条约定) */}
			<Card>
				<CardHeader>
					<CardTitle className="text-sm">台账表格(完整业务页骨架)</CardTitle>
					<CardDescription>
						指标卡 → 快速筛选 chip → 工具条(<code className="font-mono">shared/ledger-toolbar</code>)→ 批量操作条(
						<code className="font-mono">shared/ledger-card</code> 的 <code className="font-mono">SelectionBar</code>)→
						表格(多选 / 排序 / 徽章 / 标签 / 数值对齐 / 行操作)→ 卡内分页 + 「匹配 N 条」卡头(
						<code className="font-mono">shared/ledger-card</code>
						)。列定义走 <code className="font-mono">lib/table.ts</code> 的 v9 app hook,多选列与 操作列用{" "}
						<code className="font-mono">shared/table-kit</code> 的 <code className="font-mono">selectColumn</code> /{" "}
						<code className="font-mono">actionsColumn</code> —— 抄这一份就够搭一个台账页。
					</CardDescription>
				</CardHeader>
				<CardContent className="pt-0">
					<UiGalleryTable />
				</CardContent>
			</Card>

			<Group title="基础录入" desc="表单里最常用的受控原语 —— 每个都给好了 useState,可直接抄进业务页。">
				<Cell name="RadioGroup" hint="单选">
					<RadioGroup value={radio} onValueChange={setRadio}>
						<Radio value="a">选项一</Radio>
						<Radio value="b">选项二</Radio>
					</RadioGroup>
				</Cell>
				<Cell name="Input" hint="单行输入">
					<Input placeholder="请输入" className="w-40" />
				</Cell>
				<Cell name="Textarea" hint="多行输入">
					<Textarea placeholder="备注" className="w-40" rows={2} />
				</Cell>
				<Cell name="Label + Input" hint="标签绑定(htmlFor)">
					<div className="flex w-full items-center gap-2">
						<Label htmlFor="g-name" className="shrink-0">
							用户名
						</Label>
						<Input id="g-name" className="w-full" />
					</div>
				</Cell>
				<Cell name="Checkbox" hint="勾选">
					<Checkbox checked={checkOn} onCheckedChange={(v) => setCheckOn(v === true)} />
					<span className="text-xs text-muted-foreground">{checkOn ? "已选" : "未选"}</span>
				</Cell>
				<Cell name="Switch" hint="开关">
					<Switch checked={switchOn} onCheckedChange={setSwitchOn} />
					<span className="text-xs text-muted-foreground">{switchOn ? "开" : "关"}</span>
				</Cell>
				<Cell name="Slider" hint="滑杆">
					<Slider
						value={[sliderVal]}
						onValueChange={(v) => setSliderVal(typeof v === "number" ? v : (v[0] ?? 0))}
						className="w-32"
					/>
					<span className="text-xs text-muted-foreground">{sliderVal}</span>
				</Cell>
				<Cell name="InputNumber" hint="数字输入(带 min/max)">
					<InputNumber value={numVal} onChange={setNumVal} min={0} max={99} />
				</Cell>
				<Cell name="Select" hint="下拉选择(可分组)">
					{/* ⚠️ 根上必须给 `items`:Base UI 不会从 <SelectItem> 收集 label,没有它就显示原始 value("b" 而不是"选项 B") */}
					<Select
						items={[
							{ value: "a", label: "选项 A" },
							{ value: "b", label: "选项 B" },
						]}
						value={selectVal}
						onValueChange={(v) => setSelectVal(v ?? "")}
					>
						<SelectTrigger className="w-32">
							<SelectValue />
						</SelectTrigger>
						<SelectContent>
							<SelectGroup>
								<SelectLabel>分组</SelectLabel>
								<SelectItem value="a">选项 A</SelectItem>
								<SelectItem value="b">选项 B</SelectItem>
							</SelectGroup>
						</SelectContent>
					</Select>
				</Cell>
				<Cell name="SearchSelect" hint="可搜索下拉">
					<SearchSelect
						value={searchVal}
						onValueChange={setSearchVal}
						options={[
							{ value: "sh", label: "上海" },
							{ value: "bj", label: "北京" },
						]}
					/>
				</Cell>
				<Cell name="TagInput" hint="标签输入">
					<TagInput value={tags} onChange={setTags} placeholder="加标签" />
				</Cell>
				<Cell name="FileDropzone" hint="文件拖放">
					<FileDropzone
						fileName={fileName}
						onFile={(f) => setFileName(f.name)}
						onClear={() => setFileName(null)}
						className="w-56"
					/>
				</Cell>
			</Group>

			<Group title="展示与反馈" desc="只读的展示类原语 —— 徽章 / 数值 / 加载态 / 头像。">
				<Cell name="Alert" hint="行内提示" wide>
					<div className="grid gap-3 md:grid-cols-2">
						{(["info", "success", "warn", "danger"] as const).map((variant) => (
							<Alert key={variant} variant={variant} title={variant}>
								这是一条提示信息。
							</Alert>
						))}
					</div>
				</Cell>
				<Cell name="Typography" hint="标题与数值">
					<PageTitle>页面标题</PageTitle>
					<MetaRow>
						说明 <DocDot /> 备注
					</MetaRow>
					<KpiValue>128</KpiValue>
				</Cell>
				<Cell name="Sonner" hint="操作反馈">
					<Button variant="outline" onClick={() => toast.success("操作成功")}>
						显示提示
					</Button>
				</Cell>
				<Cell name="Tag" hint="徽章(default/secondary/outline/destructive/ghost/link,外加 random 随机取一色)">
					<Tag>默认</Tag>
					<Tag variant="secondary">次要</Tag>
					<Tag variant="outline">描边</Tag>
					<Tag variant="destructive">危险</Tag>
					<Tag variant="random">随机</Tag>
					<Tag variant="random" hashKey="p1">
						随值
					</Tag>
				</Cell>
				<Cell name="FilterChipBar" hint="快速筛选胶囊组(单选组互斥 · 多选组可同时开 · 横排)">
					<FilterChipBar
						title="快速筛选"
						groups={GALLERY_CHIP_GROUPS}
						active={galleryChips}
						onChange={(groupKey, next) => setGalleryChips((prev) => ({ ...prev, [groupKey]: [...next] }))}
					/>
				</Cell>
				<Cell name="FilterChipBar(竖排 · 可折叠)" hint="竖向每组一行;收起时只留标题与「已选 N 项」">
					<FilterChipBar
						orientation="vertical"
						collapsible
						groups={GALLERY_CHIP_GROUPS}
						active={galleryChips}
						onChange={(groupKey, next) => setGalleryChips((prev) => ({ ...prev, [groupKey]: [...next] }))}
					/>
				</Cell>
				<Cell name="TagList" hint="徽章列表(可换配色主题)">
					<TagList values={["紧急", "已核对", "跨区"]} />
				</Cell>
				<Cell name="TagList" hint="按值稳定取色(同一值永远同色)">
					<TagList values={["华东", "华北", "华南", "西南"]} color="stable" />
				</Cell>
				<Cell name="ScoreText" hint="数值着色">
					<ScoreText value={88} />
					<ScoreText value={42} />
				</Cell>
				<Cell name="JsonBlock" hint="JSON 块(只读)">
					<JsonBlock value={{ ok: true, rows: 3 }} />
				</Cell>
				<Cell name="DetailRow" hint="详情一行(标签 + 值)">
					<div className="w-full space-y-1.5">
						<DetailRow label="创建人">管理员</DetailRow>
						<DetailRow label="创建时间">2026-09-21 09:12</DetailRow>
					</div>
				</Cell>
				<Cell name="Avatar" hint="头像(无图退回首字 · 名字 hash 落桶取色 · 尺寸只走 size 档)">
					<Avatar name="管" size="xs" />
					<Avatar name="李" size="sm" />
					<Avatar name="王" size="md" />
					<Avatar name="张三" />
					<Avatar name="赵" size="lg" />
				</Cell>
				<Cell name="Spinner" hint="加载中">
					<Spinner />
					<Spinner size="sm" />
				</Cell>
				<Cell name="Skeleton" hint="骨架块">
					<Skeleton className="h-4 w-24" />
				</Cell>
				<Cell name="StatCards" hint="指标条 —— 一行铺开的指标格,适合作页面顶部指标条" wide>
					<p className="text-xs text-muted-foreground">
						一格一个指标;`unit`(如「人」)与 `description`(如「全局定义」)都是可选的补充文案。
					</p>
					<StatCards items={DEMO_STATS} />
				</Cell>
				<Cell name="SkeletonCards" hint="指标卡骨架">
					<SkeletonCards />
				</Cell>
				<Cell name="SkeletonTable" hint="表格骨架">
					{/* SkeletonTable 输出的是 <tr>,必须放在 table/tbody 里 */}
					<table className="w-full">
						<tbody>
							<SkeletonTable />
						</tbody>
					</table>
				</Cell>
			</Group>

			<Group title="按钮与动作" desc="按钮的变体 / 尺寸 / 组合、行内操作按钮与描边按钮组。">
				<Cell name="ActionButton" hint="操作按钮:纯文字 + hover 下划线(表格行内 / 工具条 / 详情卡里那些小动作)" wide>
					<div className="flex flex-wrap items-center gap-4">
						<ActionButton>详情</ActionButton>
						<ActionButton>编辑</ActionButton>
						<ActionButton tone="danger">删除</ActionButton>
						<ActionButton disabled>停用(已禁用)</ActionButton>
					</div>
					<p className="text-xs text-muted-foreground">
						与 <code className="font-mono">Button</code> 的分工:这些位置**空间很窄**(一行要并排 3~5 个),
						所以不要图标、悬停才出下划线。主操作与对话框动作(新增 / 保存 / 确定)仍用{" "}
						<code className="font-mono">Button</code>。
					</p>
				</Cell>
				<Cell name="RefreshButton" hint="刷新:纯图标,全站统一一个样子(busy 时转起来并禁用)">
					<div className="flex items-center gap-3">
						<RefreshButton onClick={() => toast.success("已刷新")} />
						<RefreshButton busy onClick={() => toast.success("已刷新")} />
						<span className="text-xs text-muted-foreground">← 左:静置;右:busy(转起来、禁用)</span>
					</div>
					<p className="text-xs text-muted-foreground">
						每个页面页头都有它。**别再手写带文字的刷新按钮**,也别在别的页面用第二个图标 —— 统一走这一件。
					</p>
				</Cell>
				<Cell name="Button" hint="变体">
					<Button size="sm">默认</Button>
					<Button size="sm" variant="outline">
						描边
					</Button>
					<Button size="sm" variant="secondary">
						次要
					</Button>
					<Button size="sm" variant="ghost">
						幽灵
					</Button>
					<Button size="sm" variant="destructive">
						危险
					</Button>
					<Button size="sm" variant="link">
						链接
					</Button>
				</Cell>
				<Cell name="Button" hint="尺寸 xs → lg + 禁用">
					<Button size="xs">xs</Button>
					<Button size="sm">sm</Button>
					<Button>default</Button>
					<Button size="lg">lg</Button>
					<Button size="sm" disabled>
						禁用
					</Button>
				</Cell>
				<Cell name="ButtonGroup" hint="并排按钮组">
					<ButtonGroup>
						<Button size="sm" variant="outline">
							左
						</Button>
						<ButtonGroupSeparator />
						<Button size="sm" variant="outline">
							中
						</Button>
						<ButtonGroupSeparator />
						<Button size="sm" variant="outline">
							右
						</Button>
					</ButtonGroup>
				</Cell>
				<Cell name="ButtonGroupText" hint="按钮组里的只读文字">
					<ButtonGroup>
						<ButtonGroupText>共 3 条</ButtonGroupText>
						<Button size="sm" variant="outline">
							刷新
						</Button>
					</ButtonGroup>
				</Cell>
				<Cell name="TableResizeHandle" hint="列宽拖拽(放在 th 内)">
					<Table>
						<TableHeader>
							<TableRow>
								<TableHead className="relative">
									列
									<TableResizeHandle columnId="demo" onChange={(u) => u} />
								</TableHead>
							</TableRow>
						</TableHeader>
					</Table>
				</Cell>
			</Group>

			<Group title="浮层与导航" desc="需要触发器的浮层类原语,以及四种分割形态的页签(同一套 API,换 variant 即可)。">
				<Cell name="Dialog" hint="模态对话框">
					<Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
						<DialogTrigger className={buttonVariants({ variant: "outline", size: "sm" })}>打开</DialogTrigger>
						<DialogContent>
							<DialogHeader>
								<DialogTitle>标题</DialogTitle>
								<DialogDescription>说明文字。</DialogDescription>
							</DialogHeader>
							<DialogFooter>
								<Button size="sm" onClick={() => setDialogOpen(false)}>
									知道了
								</Button>
							</DialogFooter>
						</DialogContent>
					</Dialog>
				</Cell>
				<Cell name="ConfirmDialog" hint="二次确认">
					<Button variant="outline" size="sm" onClick={() => setConfirmOpen(true)}>
						删除
					</Button>
					<ConfirmDialog
						open={confirmOpen}
						onOpenChange={setConfirmOpen}
						title="删除这条?"
						description="删除后不可恢复。"
						onConfirm={() => setConfirmOpen(false)}
					/>
				</Cell>
				<Cell name="Sheet" hint="侧边抽屉">
					<Sheet>
						<SheetTrigger className={buttonVariants({ variant: "outline", size: "sm" })}>抽屉</SheetTrigger>
						<SheetContent>
							<SheetHeader>
								<SheetTitle>标题</SheetTitle>
								<SheetDescription>说明文字。</SheetDescription>
							</SheetHeader>
						</SheetContent>
					</Sheet>
				</Cell>
				<Cell name="Popover" hint="气泡">
					<Popover>
						<PopoverTrigger className={buttonVariants({ variant: "outline", size: "sm" })}>气泡</PopoverTrigger>
						<PopoverContent className="text-xs">内容</PopoverContent>
					</Popover>
				</Cell>
				<Cell name="Tooltip" hint="提示(需 TooltipProvider)">
					<TooltipProvider>
						<Tooltip>
							<TooltipTrigger className={buttonVariants({ variant: "outline", size: "sm" })}>悬停</TooltipTrigger>
							<TooltipContent>提示文案</TooltipContent>
						</Tooltip>
					</TooltipProvider>
				</Cell>
				<Cell name="DropdownMenu" hint="下拉菜单(分组 + 快捷键 + 危险项)—— 右键菜单 / 顶部菜单栏也用它组合">
					<DropdownMenu>
						<DropdownMenuTrigger className={buttonVariants({ variant: "outline", size: "sm" })}>
							菜单
						</DropdownMenuTrigger>
						<DropdownMenuContent className="w-48">
							{/* 需要「分组标题」用 label 属性 —— 不能把 <DropdownMenuLabel> 塞进 Group 里当标题 */}
							<DropdownMenuGroup label="常用操作">
								<DropdownMenuItem>
									编辑
									<DropdownMenuShortcut>⌘E</DropdownMenuShortcut>
								</DropdownMenuItem>
								<DropdownMenuItem>
									复制
									<DropdownMenuShortcut>⌘C</DropdownMenuShortcut>
								</DropdownMenuItem>
							</DropdownMenuGroup>
							<DropdownMenuSeparator />
							{/* 独立小标题:普通 div,放哪都行(不依赖分组) */}
							<DropdownMenuLabel>危险区</DropdownMenuLabel>
							<DropdownMenuItem variant="destructive">删除</DropdownMenuItem>
						</DropdownMenuContent>
					</DropdownMenu>
				</Cell>
				<Cell name="Breadcrumb" hint="面包屑">
					<Breadcrumb>
						<BreadcrumbList>
							<BreadcrumbItem>
								<BreadcrumbLink href="#/">首页</BreadcrumbLink>
							</BreadcrumbItem>
							<BreadcrumbSeparator />
							<BreadcrumbItem>
								<BreadcrumbPage>当前</BreadcrumbPage>
							</BreadcrumbItem>
						</BreadcrumbList>
					</Breadcrumb>
				</Cell>
				{TABS_VARIANTS.map((variant: TabVariant) => (
					<Cell key={variant} name={`Tabs · ${TAB_VARIANT_META[variant].label}`} hint={TAB_VARIANT_META[variant].hint}>
						<Tabs variant={variant} defaultValue="all" className="w-full">
							<TabsList>
								<TabsTrigger value="all" count={12}>
									全部
								</TabsTrigger>
								<TabsTrigger value="mine" count={3}>
									我负责的
								</TabsTrigger>
								<TabsTrigger value="done">已完成</TabsTrigger>
							</TabsList>
							<TabsContent value="all" className="text-xs text-muted-foreground">
								{variant} 形态的内容区 —— 换 variant 只改容器与选中态,API 完全一致。
							</TabsContent>
							<TabsContent value="mine" className="text-xs text-muted-foreground">
								我负责的 3 条。
							</TabsContent>
							<TabsContent value="done" className="text-xs text-muted-foreground">
								已完成的内容。
							</TabsContent>
						</Tabs>
					</Cell>
				))}
				<Cell name="Collapsible" hint="折叠">
					<Collapsible open={collapsedOpen} onOpenChange={setCollapsedOpen}>
						<CollapsibleTrigger className={buttonVariants({ variant: "outline", size: "sm" })}>
							{collapsedOpen ? "收起" : "展开"}
						</CollapsibleTrigger>
						<CollapsibleContent className="pt-2 text-xs">被折叠的内容</CollapsibleContent>
					</Collapsible>
				</Cell>
				<Cell name="Reveal" hint="进场动画">
					<Reveal>
						<Tag variant="outline">淡入</Tag>
					</Reveal>
				</Cell>
				<Cell name="Separator" hint="分隔线">
					<div className="w-32">
						<Separator />
					</div>
				</Cell>
			</Group>

			<Group title="日期" desc="单月日历与日期区间选择器长得一样 —— 同一份默认值(中文 + 年月下拉 + 四箭头导航)。">
				<Cell name="DatePicker" hint="单日期">
					<DatePicker value={date} onChange={setDate} />
				</Cell>
				<Cell name="Calendar" hint="单月日历(受控)">
					<div className="w-full rounded-lg border border-border bg-card p-2 shadow-card">
						<Calendar mode="single" selected={day} onSelect={setDay} />
					</div>
					<p className="text-xs text-muted-foreground">
						已选:{day ? day.toLocaleDateString("zh-CN") : PLACEHOLDER_EMPTY}
					</p>
				</Cell>
				<Cell name="DateRangePicker" hint="日期区间(带快捷范围)">
					<DateRangePicker value={range} onChange={setRange} />
					<p className="text-xs text-muted-foreground">
						{range.from ?? PLACEHOLDER_EMPTY} ~ {range.to ?? PLACEHOLDER_EMPTY}
					</p>
				</Cell>
			</Group>

			<ModuleGallery />
		</div>
	);
}

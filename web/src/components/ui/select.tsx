import { Select as SelectPrimitive } from "@base-ui/react/select";
import { CheckIcon, ChevronDownIcon, ChevronUpIcon } from "lucide-react";
import { createContext, type ReactNode, useContext, useMemo } from "react";
import { cn } from "#/lib/utils";

/** 下拉选项(可带图标) —— `items` 与 `<SelectItem>` 共用同一份结构,图标会同时出现在触发器与选项行。 */
export type SelectOption<Value = unknown> = {
	value: Value;
	label: ReactNode;
	icon?: ReactNode;
};

const SelectOptionsContext = createContext<readonly SelectOption[] | null>(null);

function Select<Value, Multiple extends boolean | undefined = false>({
	items,
	children,
	...props
}: Omit<SelectPrimitive.Root.Props<Value, Multiple>, "items"> & {
	items?: ReadonlyArray<SelectOption> | Record<string, ReactNode>;
}) {
	const options = useMemo(() => (Array.isArray(items) ? (items as readonly SelectOption[]) : null), [items]);
	return (
		<SelectOptionsContext.Provider value={options}>
			<SelectPrimitive.Root items={items as SelectPrimitive.Root.Props<Value, Multiple>["items"]} {...props}>
				{children}
			</SelectPrimitive.Root>
		</SelectOptionsContext.Provider>
	);
}

function SelectOptionIcon({ icon }: { icon: ReactNode }) {
	return (
		<span
			aria-hidden
			className="inline-flex size-4 shrink-0 items-center justify-center text-muted-foreground [&_svg]:size-3.5"
		>
			{icon}
		</span>
	);
}

function SelectGroup({ className, ...props }: SelectPrimitive.Group.Props) {
	return <SelectPrimitive.Group data-slot="select-group" className={cn("scroll-my-1", className)} {...props} />;
}

function SelectValue({ className, children, placeholder, ...props }: SelectPrimitive.Value.Props) {
	const options = useContext(SelectOptionsContext);
	const renderedChildren =
		children != null || !options
			? children
			: (value: unknown) => {
					const item = options.find((option) => Object.is(option.value, value));
					if (!item) return value == null ? (placeholder ?? null) : String(value);
					return (
						<span className="flex min-w-0 items-center gap-1.5">
							{item.icon ? <SelectOptionIcon icon={item.icon} /> : null}
							<span className="truncate">{item.label}</span>
						</span>
					);
				};
	return (
		<SelectPrimitive.Value
			data-slot="select-value"
			placeholder={placeholder}
			className={cn("flex flex-1 text-left", className)}
			{...props}
		>
			{renderedChildren}
		</SelectPrimitive.Value>
	);
}

function SelectTrigger({
	className,
	size = "default",
	children,
	...props
}: SelectPrimitive.Trigger.Props & {
	size?: "sm" | "default" | "form";
}) {
	return (
		<SelectPrimitive.Trigger
			data-slot="select-trigger"
			data-size={size}
			className={cn(
				"flex w-fit items-center justify-between gap-2 rounded-md border border-input bg-card py-2 pr-2.5 pl-3 text-sm min-w-32 whitespace-nowrap transition-[color,background-color,border-color] outline-none select-none hover:border-border-strong focus-visible:border-primary/45 data-popup-open:border-primary/45 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-1 aria-invalid:ring-destructive/20 data-placeholder:text-muted-foreground data-[size=default]:h-8 data-[size=sm]:h-7 data-[size=form]:h-9 *:data-[slot=select-value]:line-clamp-1 *:data-[slot=select-value]:flex *:data-[slot=select-value]:min-w-0 *:data-[slot=select-value]:items-center *:data-[slot=select-value]:gap-1.5 dark:bg-input/40 dark:hover:bg-input/60 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
				className,
			)}
			{...props}
		>
			{children}
			<SelectPrimitive.Icon
				render={
					<ChevronDownIcon className="pointer-events-none size-4 text-muted-foreground transition-transform duration-150 group-data-[popup-open=true]/select:rotate-180" />
				}
			/>
		</SelectPrimitive.Trigger>
	);
}

function SelectContent({
	className,
	children,
	side = "bottom",
	sideOffset = 4,
	align = "center",
	alignOffset = 0,
	alignItemWithTrigger = false,
	...props
}: SelectPrimitive.Popup.Props &
	Pick<SelectPrimitive.Positioner.Props, "align" | "alignOffset" | "side" | "sideOffset" | "alignItemWithTrigger">) {
	return (
		<SelectPrimitive.Portal>
			<SelectPrimitive.Positioner
				side={side}
				sideOffset={sideOffset}
				align={align}
				alignOffset={alignOffset}
				alignItemWithTrigger={alignItemWithTrigger}
				className="isolate z-50"
			>
				<SelectPrimitive.Popup
					data-slot="select-content"
					data-align-trigger={alignItemWithTrigger}
					className={cn(
						"relative isolate z-50 max-h-(--available-height) w-(--anchor-width) min-w-44 origin-(--transform-origin) overflow-x-hidden overflow-y-auto rounded-xl border border-border bg-popover p-1 text-popover-foreground shadow-(--shadow-card) duration-100 ease-brand data-[align-trigger=true]:animate-none data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95",
						className,
					)}
					{...props}
				>
					<SelectScrollUpButton />
					<SelectPrimitive.List>{children}</SelectPrimitive.List>
					<SelectScrollDownButton />
				</SelectPrimitive.Popup>
			</SelectPrimitive.Positioner>
		</SelectPrimitive.Portal>
	);
}

function SelectLabel({ className, ...props }: SelectPrimitive.GroupLabel.Props) {
	return (
		<SelectPrimitive.GroupLabel
			data-slot="select-label"
			className={cn(
				"px-2.5 pt-2 pb-1 text-xs font-medium uppercase tracking-[0.08em] text-muted-foreground",
				className,
			)}
			{...props}
		/>
	);
}

function SelectItem({
	className,
	children,
	icon,
	...props
}: SelectPrimitive.Item.Props & {
	icon?: ReactNode;
}) {
	const options = useContext(SelectOptionsContext);
	const resolvedIcon = icon ?? options?.find((option) => Object.is(option.value, props.value))?.icon;
	return (
		<SelectPrimitive.Item
			data-slot="select-item"
			className={cn(
				// 候选 hover:用整档 muted(不打折),比默认浅底明显一档 —— 鼠标扫过时清晰可辨
				"relative flex w-full cursor-pointer items-center gap-2.5 rounded-md py-2 pr-10 pl-2.5 text-sm outline-hidden select-none transition-colors duration-100 ease-brand focus:not-data-[selected=true]:bg-muted focus:not-data-[selected=true]:text-foreground data-highlighted:not-data-[selected=true]:bg-muted data-highlighted:not-data-[selected=true]:text-foreground data-selected:bg-muted/70 data-selected:font-medium data-selected:text-foreground not-data-[variant=destructive]:data-selected:**:text-foreground data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 *:[span]:last:flex *:[span]:last:items-center *:[span]:last:gap-2",
				className,
			)}
			{...props}
		>
			<SelectPrimitive.ItemText className="flex flex-1 shrink-0 gap-2 whitespace-nowrap">
				{resolvedIcon ? <SelectOptionIcon icon={resolvedIcon} /> : null}
				{children}
			</SelectPrimitive.ItemText>
			<SelectPrimitive.ItemIndicator
				render={<span className="pointer-events-none absolute right-2.5 flex size-4 items-center justify-center" />}
			>
				<CheckIcon className="pointer-events-none u429-check" />
			</SelectPrimitive.ItemIndicator>
		</SelectPrimitive.Item>
	);
}

function SelectScrollUpButton({ className, ...props }: React.ComponentProps<typeof SelectPrimitive.ScrollUpArrow>) {
	return (
		<SelectPrimitive.ScrollUpArrow
			data-slot="select-scroll-up-button"
			className={cn(
				"top-0 z-10 flex w-full cursor-default items-center justify-center bg-popover py-1 [&_svg:not([class*='size-'])]:size-4",
				className,
			)}
			{...props}
		>
			<ChevronUpIcon />
		</SelectPrimitive.ScrollUpArrow>
	);
}

function SelectScrollDownButton({ className, ...props }: React.ComponentProps<typeof SelectPrimitive.ScrollDownArrow>) {
	return (
		<SelectPrimitive.ScrollDownArrow
			data-slot="select-scroll-down-button"
			className={cn(
				"bottom-0 z-10 flex w-full cursor-default items-center justify-center bg-popover py-1 [&_svg:not([class*='size-'])]:size-4",
				className,
			)}
			{...props}
		>
			<ChevronDownIcon />
		</SelectPrimitive.ScrollDownArrow>
	);
}

export {
	Select,
	SelectContent,
	SelectGroup,
	SelectItem,
	SelectLabel,
	SelectScrollDownButton,
	SelectScrollUpButton,
	SelectTrigger,
	SelectValue,
};

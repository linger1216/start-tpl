import { Eye, EyeOff } from "lucide-react";
import { type ComponentProps, useState } from "react";
import { Input } from "#/components/ui/input";
import { cn } from "#/lib/utils";

/** 密码输入框:右侧小眼睛切换明文/密文。 */
export function PasswordInput({ className, disabled, ...props }: Omit<ComponentProps<"input">, "type">) {
	const [visible, setVisible] = useState(false);
	return (
		<div className="relative">
			<Input {...props} disabled={disabled} type={visible ? "text" : "password"} className={cn("pr-9", className)} />
			<button
				type="button"
				disabled={disabled}
				aria-label={visible ? "隐藏密码" : "显示密码"}
				title={visible ? "隐藏密码" : "显示密码"}
				onClick={() => setVisible((value) => !value)}
				className="absolute inset-y-0 right-0 flex w-9 items-center justify-center rounded-r-md text-muted-foreground transition-colors hover:text-foreground disabled:pointer-events-none disabled:opacity-50"
			>
				{visible ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
			</button>
		</div>
	);
}

// 系统设置 ▸ 用户管理(只读账号台账 + 部门/角色授权)
import { createFileRoute } from "@tanstack/react-router";

import { SettingsUsersPage } from "#/components/modules/settings/users/page";
import { ensurePageSize, PAGE_SIZE_KEY, parsePageSize } from "#/hooks/use-para-prefs";

export const Route = createFileRoute("/(main)/settings/users")({
	/**
	 * 预取这一页要用到的数据 —— 与「参数 / 字典管理」同一口径:SSR 首帧直出,
	 * 不先闪一下空表再填。（`用户台账 + 授权对话框要用的部门/角色 + 访客管理 Tab 的令牌清单`）
	 */
	loader: async ({ context }) => {
		await ensurePageSize(context);
		const pref = await context.queryClient.ensureQueryData(
			context.trpc.para.byKey.queryOptions({ key: PAGE_SIZE_KEY }),
		);
		await Promise.all([
			context.queryClient.ensureQueryData(
				context.trpc.user.page.queryOptions({ keyword: "", page: 1, pageSize: parsePageSize(pref?.value) }),
			),
			context.queryClient.ensureQueryData(context.trpc.department.tree.queryOptions()),
			context.queryClient.ensureQueryData(context.trpc.role.list.queryOptions()),
			context.queryClient.ensureQueryData(context.trpc.shareToken.list.queryOptions()),
		]);
	},
	component: SettingsUsersPage,
});

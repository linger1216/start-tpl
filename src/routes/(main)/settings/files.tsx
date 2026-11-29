// 系统设置 ▸ 文件管理:元数据在 sys_file,字节在 MinIO(见 doc/文件管理.md)
import { createFileRoute } from "@tanstack/react-router";

import { SettingsFilesPage } from "#/components/modules/settings/files/page";
import { ensurePageSize, PAGE_SIZE_KEY, parsePageSize } from "#/hooks/use-para-prefs";

export const Route = createFileRoute("/(main)/settings/files")({
	loader: async ({ context }) => {
		await ensurePageSize(context);
		const pref = await context.queryClient.ensureQueryData(
			context.trpc.para.byKey.queryOptions({ key: PAGE_SIZE_KEY }),
		);
		await context.queryClient.ensureQueryData(
			context.trpc.file.page.queryOptions({ keyword: "", page: 1, pageSize: parsePageSize(pref?.value) }),
		);
	},
	component: SettingsFilesPage,
});

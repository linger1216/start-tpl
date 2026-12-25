import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

import tailwindcss from "@tailwindcss/vite";
import { devtools } from "@tanstack/devtools-vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import viteReact from "@vitejs/plugin-react";
import { defineConfig } from "vite";

/**
 * pdfjs 的 worker 必须由应用侧给出一个真实 URL(`new Worker(url)`),否则 pdfjs 只能退回主线程
 * 跑(fake worker),几十页的 PDF 会把界面卡住。
 *
 * 但 pnpm 的 node_modules 是**严格**的:`pdfjs-dist` 是 `react-pdf` 的依赖、不是本包的依赖,
 * 所以写 `import "pdfjs-dist/build/pdf.worker.min.mjs?url"` 是解析不到的。
 * 于是从 `react-pdf` 自己的位置反查它带的那一份 —— 顺带保证 worker 与主库**永远同版本**
 * (两边版本不一致时 pdfjs 会当场抛 "The API version does not match the Worker version")。
 *
 * 用法:`import workerUrl from "pdfjs-worker?url"`(见 `settings-file-pdf.tsx`)。
 */
const require = createRequire(import.meta.url);
const reactPdfDir = path.dirname(require.resolve("react-pdf/package.json"));
const pdfWorkerPath = require.resolve("pdfjs-dist/build/pdf.worker.min.mjs", { paths: [reactPdfDir] });

const repoRoot = fileURLToPath(new URL(".", import.meta.url));
const webRoot = fileURLToPath(new URL("./web", import.meta.url));
// 端口优先级:portless 注入的 PORT > .env.local 的 WEB_PORT > 3000。
// portless 按注入的 PORT 转发 https://<name>.localhost,不跟随它就会 502。
const webPort = Number(process.env.PORT || process.env.WEB_PORT || 3000);
const serverPort = process.env.SERVER_PORT || "8090";

// 每个端口独立一份预构建缓存：dev(8090) 与 Playwright(4180) 同时跑时不要互相覆盖
// node_modules/.vite/deps，否则同一页面会混用两次优化的 ?v= 模块，出现两份 React。
const cacheDir = process.env.VITE_CACHE_DIR
	? path.resolve(repoRoot, process.env.VITE_CACHE_DIR)
	: path.join(repoRoot, "node_modules", ".vite", `port-${webPort}`);

const config = defineConfig({
	root: webRoot,
	cacheDir,
	resolve: {
		tsconfigPaths: true,
		// pnpm 严格依赖树下避免 React / ReactDOM 被解析出两份。
		dedupe: ["react", "react-dom"],
		alias: [
			// 前端源码在 web/ 下;显式别名不依赖 tsconfig 的查找位置。
			{ find: /^#\//, replacement: `${path.join(webRoot, "src")}/` },
			{ find: /^pdfjs-worker/, replacement: pdfWorkerPath },
		],
	},
	optimizeDeps: {
		// Hooks / Base UI 在懒加载路由里按需发现时容易触发二次优化；提前收敛常用入口。
		include: [
			"react",
			"react-dom",
			"react-dom/client",
			"react/jsx-runtime",
			"react/jsx-dev-runtime",
			"@base-ui/react/input",
			"@base-ui/react/popover",
			"@base-ui/react/select",
			"@base-ui/react/slider",
		],
	},
	plugins: [tanstackRouter({ target: "react", autoCodeSplitting: true }), devtools(), tailwindcss(), viteReact()],
	server: {
		port: webPort,
		strictPort: true,
		proxy: {
			// 后端端口来自同一份 .env.local 的 SERVER_PORT。
			"/api": `http://127.0.0.1:${serverPort}`,
		},
	},
});

export default config;

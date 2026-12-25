# DataV-React 本地副本

来源：`@jiaminghi/data-view-react@1.2.5` 的 `es/` 构建产物（含内置 `@jiaminghi/charts` / `c-render` 运行时）。

- 保留上游 MIT LICENSE。
- 目的：纳入项目自己的 UI 体系，后续可以直接修改源码、样式与运行时行为。
- 入口：`web/src/components/ui/datav/index.js`，类型声明见 `index.d.ts`。
- 当前保留为上游构建产物形态（`React.createElement`），后续可逐组件改为 TSX 并移除 `styleInject`。
- 该目录暂按 vendored 处理，已在 `biome.json` 中排除。
- 已做的最小本地修正：Decoration12 初始 0 尺寸下的 React key 去重；飞线图空图片地址时不再渲染空 `href`；BorderBox1 的 `.border` 类重置 `border: 0`，避免与 Tailwind 的 `.border` 工具类冲突；ScrollBoard 悬停恢复前校验 `resume` 是否存在，避免卸载/未就绪时报错；ConicalColumnChart 新增 `smooth` 参数（0–1）用于调整锥形柱顶部平滑度/宽度。

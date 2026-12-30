# Proposal: diff 布局可切换（auto / unified / split）

## Why

diff 页目前只有在终端宽度达到 151 列时由 `deltaArgs` 自动切换到 side-by-side，用户无法选择布局。成熟的 diff 工具（GitHub/GitLab 的 Unified / Split 切换、delta 的 `--side-by-side`）都允许用户在看改动时按需切换。仓库 README 已说明「From 151 terminal columns upward, delta switches to a side-by-side layout automatically」，但没有可手动控制的开关；窄终端或用户更喜欢 unified 时也无法看到并排布局。

## What Changes

- `internal/ui/diff.go` 新增三态 `diffLayout`：`layoutAuto`（默认，沿用 width >= 150 才并排）、`layoutUnified`（强制统一）、`layoutSplit`（强制并排）。`deltaArgs`/`renderWithDelta` 接收布局参数；`renderWithDelta` 的调用点（diff 加载与 `rerenderCmd`）把布局与宽度一样在闭包里捕获为局部变量。
- `Options` 新增 `Layout` 字段，`OptionsFromEnv` 读取 `DIFFWALK_LAYOUT`（`auto`/`unified`/`split`，未知值回退 `auto`）。`model` 的 diff 状态单元（`diffState`）记录当前布局。
- diff 页新增 `s` 键循环切换 auto → unified → split → auto：立即调用 `rerenderCmd()` 用缓存的 `diffRaw` 重新渲染，不重新执行 `git diff`、不重算 outdated、不重新加载文件；正在加载或没有 raw diff 时仅切换状态并在下一次加载生效。标题中显示布局 badge（`[auto]`/`[unified]`/`[split]`），页脚提示新增 `s layout`，help/README/--help 环境变量说明同步更新。
- 键位表（keymap.go 单一来源）：新增 `diff-layout` 条目（`s`），跟随现有 `diff-full` 的 Ctx/Bindings 写法，ReadmeSec 为 rmDiff；README 的 keymap 块用 `UPDATE_README=1` 生成，不手改。
- 切换布局时保留光标（同一逻辑行）、搜索高亮与评论卡片展开/折叠状态（`applyDiffLoaded` 会重建 meta/display 并恢复 cursor 逻辑行，需验证 `diffCur` 不跳到文件头）。窄终端（width < 150）强制 split 时仍传给 delta `--side-by-side`，依赖 delta 在窄宽下的输出与 `parseSideBySideMeta` 的解析；需要测试确认。

## Assumptions

- 用户不可达，自行决定：`s` 选为布局切换键（未在其他页面/模式占用，且文本输入、编辑器、outdated 模式、确认模态会先吞掉可打印字符，不会误触发）。
- 不引入新依赖；不修改存储、CLI 子命令；默认行为（auto、151 列阈值）保持不变，既有测试不回归。
- 环境变量名 `DIFFWALK_LAYOUT` 与现有 `DIFFWALK_*` 命名一致；`--help`、README 配置表、keymap 单一来源测试一起更新。

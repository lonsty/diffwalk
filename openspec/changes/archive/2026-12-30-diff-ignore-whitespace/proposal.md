# Proposal: diff 忽略空白改动开关（-w）与 reanchor 提示

## Why

审查大改动时，格式化（tabs/空格缩进、行尾空白）常淹没真正的代码变化。成熟 diff 工具（GitHub/GitLab 的 Ignore whitespace、`git diff -w`、delta/magit）都提供忽略空白差异的视图。diffwalk 的 `FileDiff` 与 `ListChanged` 均无 `-w` 能力，用户无法只看实质改动。

## What Changes

- `internal/git`：`FileDiff` 增加 whitespace ignore 变体（`FileDiffOpts` 或 `FileDiffIgnoreWhitespace`），在 diff 参数中加 `-w`（`--ignore-all-space`）；`ListChanged` 同样支持 `-w`（`diffRawNumstat`/回退路径传参），使变更列表与 diff 内容一致（纯空白改动的文件在忽略空白时不再列出）。`git diff -w` 对整文件 `--unified=1000000`、untracked `--no-index` 同样生效。
- `internal/ui`：diff 页新增 `w` 键切换「ignore whitespace」视图（初始状态可由 `DIFFWALK_WHITESPACE=ignore` 设置，默认 off），标题 badge `[ignore-ws]` 或 `[ws]` 显示激活状态；切换后重新加载当前 diff 与变更列表（复用 reload/load 管线），并保持光标/搜索/评论状态按既有规则。keymap 新增 `diff-whitespace` 条目（`w`），页脚 hint 与 help/README 同步；`s` 已占用布局，`w` 当前未在 diff/tree 空闲占用（本仓库 grep 确认）。
- 选项传播：`Options.IgnoreWhitespace bool`、`OptionsFromEnv` 读 `DIFFWALK_WHITESPACE`（`ignore`/`1`/`true` 启用，其余 off）；`FileDiff` 的所有调用方（ui load/rerender、cmd comment add/move 的行锚点解析）保持默认不忽略空白——CLI 不受影响。
- 文档：README 配置表 + diff 页说明 + `--help` 环境变量；键位单一来源 + README 生成。
- 测试：git 层 `-w` FileDiff/ListChanged 行为（纯空白改动文件在列表消失、diff 中为等价行）、options 解析、按键切换/重新加载/标题 badge、hint 与文档一致性、模态隔离（编辑器/搜索中 w 作为文本）。

## Assumptions

- 用户不可达，自行决定 `w` 键与 `DIFFWALK_WHITESPACE=ignore` 命名（与 git 的 `-w`/`--ignore-all-space` 一致）。
- 不修改 comment CLI、存储；忽略空白切换时评论锚点仍按原始 diff 行解析（`git diff -w` 输出仍带行号，delta 渲染保留行列号，comment 仍可就等价行评论）；既有默认行为不变。

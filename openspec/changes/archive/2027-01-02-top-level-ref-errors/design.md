# Design

## 决策

- 参考：git 的 `fatal: ambiguous argument` 被上层 CLI 捕获并翻译为自身的 ref 校验错误（如 cargo、gh 的 `unknown ref` 风格）；与现有 comment CLI 的 `cannot resolve %q to a commit` 语义一致。
- 复用 `git.Repository.IsRef` 判断引用是否可解析（分支/标签/范围/修订表达式/树对象），`--` 后以 `ResolveAfterDashDash` 解析短横线开头 ref 为 commit hash。
- 复用子命令建议逻辑（`suggestNearest`），但文案区分首位（`unknown subcommand or ref`，保持既有测试与文档）与后续位置（`unknown ref`）。
- `runDebugDiff` 在 discovery 之后校验 base/head，错误写 stderr 并返回退出码 2；`listChanged: error` 行只在真正的 diff 管线失败时出现。
- 仅校验前两个位置参数（extra 忽略，与 `--debug-diff` 一致）；空 head 视为工作树跳过；head 用 `git.Repository.IsCommitRef`（单个 commit）判断，范围 `a..b` 报 `unknown ref`，base 仍用范围感知的 `IsRef`。
- 短横线开头的位置参数由 `parseCompareFlag` 保证必在 `--` 之后（否则已是未知选项），因此按参数自身前缀决定是否 `ResolveAfterDashDash` 解析为 commit hash，`diffwalk master -- -foo` 同样生效。
- `--debug-diff` 在 ref 校验前先检查 `HasCommits`，空仓库与 TUI 一样报 `this repository has no commits yet`。

## 边界

- 不改合法引用的比较、`--debug-diff` 的正常字段与 JSON 结构。
- 不改 comment/mark/bookmark 等子命令组自己的参数校验。

# Design

## 决策

- 参考：gh/cobra 的 unknown flag 处理（自身错误 + did you mean + 自身 usage）。
- 顶层选项表：`-h --help -v --version --compare --debug-diff --json`（`--json` 只与 `--debug-diff` 一起使用）。`parseCompareFlag` 保留为兼容包装或直接替换调用点（`runDebugDiff` 与 `main`）。
- 未知选项错误格式：`diffwalk: unknown option: -V (did you mean -v or --version?)`，随后一行 `Run "diffwalk --help" for usage.`，退出码 2。
- `--` 终止选项解析，后续参数原样作为位置参数。
- 复用 `suggest.go` 的 `suggestNearest`；对短选项（`-V`）与长选项（`--versoin`）统一以去掉前导 `-` 的名字与候选名比较，提示时还原前缀。

## 边界

- 不改子命令组解析、不改 TUI。
- 不改 `--debug-diff` 的合法行为与输出格式。

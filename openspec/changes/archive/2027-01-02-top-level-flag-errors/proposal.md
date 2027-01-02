# Proposal

## Why

顶层命令把任何不认识的参数（如 `-V`、`--versoin`、`--debg-diff`）当作 base ref 位置参数传给 `git diff`，导致用户看到一屏 git 自己的 `error: invalid option: -V` 与 `usage: git diff` 文本，而不是 diffwalk 的选项错误与提示；这与子命令组已经提供的 unknown flag + did-you-mean 体验不一致。

成熟应用背书：GitHub CLI、cobra/clap 类 CLI（gh、cargo）对未知顶层选项只输出自身的一行错误 + 建议 + 自身 usage，绝不把选项转发给下层工具。

## What Changes

- 顶层参数解析（`cmd/diffwalk/main.go` `parseCompareFlag` 重命名为/扩展为 `parseTopLevelArgs`）：
  - 识别顶层选项 `-h`/`--help`、`-v`/`--version`、`--compare`、`--compare=MODE`、`--debug-diff`、`--json`（仅 `--debug-diff` 时有效）、`--` 终止选项；
  - 任何其他以 `-` 开头的参数报 `diffwalk: unknown option: <arg>` 并附 did-you-mean（复用 `suggestNearest`/`suggestFlagNote`，候选为顶层选项），再打印顶层 usage 的 `Run "diffwalk --help"` 提示，退出码 2，绝不传给 git；
  - `--` 之后的参数一律作为 base/head 位置参数（允许以 `-` 开头的 ref）；
  - 未知选项检查在 `--debug-diff` 分支同样生效。
- 单测覆盖 `-V`、`--versoin`、`--debg-diff`、`--` 终止、`--json` 仅在 debug-diff 下有效、错误码与建议。
- 更新 `cli-help` spec 与 README 顶层选项说明。

## Impact

仅顶层参数错误处理；合法调用、子命令与 TUI 行为不变。

# Proposal

## Why

顶层帮助目前只能通过 `--help` / `-h` / `help` 触达；终端用户习惯用 `?` 或 `-?` 求帮助（git、less、vim、lazygit 等工具均接受 `?` 类帮助入口，很多 CLI 把 `-?` 当 `-h` 的别名），但 `diffwalk ?` 现在报 `unknown subcommand or ref: "?"`（退出码 2），`diffwalk -?` 报 `unknown option: -?`，`diffwalk help ?` 报 `unknown topic "?"`，与“`?` 展示帮助”的预期不符。

## What Changes

- `diffwalk ?` 与 `diffwalk -?` 等价于 `diffwalk --help`：打印顶层帮助并退出 0（原样复用同一文档与配色）。
- `diffwalk help ?` 等价于 `diffwalk help`（顶层帮助），并把 `?` 加入 help 的可用主题建议与 `diffwalk help --help` 的说明中。
- 顶层帮助的 `help` 行与 `diffwalk help` 的帮助文档补充 `?` 入口说明；`?` 不再被当作未知子命令报错。
- 更新测试、README 与 `cli-help` spec。

## Impact

仅新增顶层 `?`、`-?`、`help ?` 三个帮助入口；合法分支/标签（git 引用名不含 `?`）与既有 `--help`/`-h`/`help` 行为不变；未知选项与未知子命令的报错保持原样。

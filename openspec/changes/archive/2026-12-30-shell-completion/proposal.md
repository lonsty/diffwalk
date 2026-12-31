# Proposal: 新增 diffwalk completion 子命令（bash/zsh/fish 补全脚本）

## Why

成熟 CLI（git、gh、kubectl、docker）都提供 shell 补全脚本。diffwalk 已有大量子命令与选项（`comment` 14 个子命令、`ignore` 4 个、`mark` 4 个及几十个 flag），手敲容易出错；没有补全脚本时用户只能靠 `--help` 翻找。静态补全脚本不引入运行时开销、不依赖新依赖。

## What Changes

- 新子命令 `diffwalk completion <bash|zsh|fish>`：
  - 输出对应 shell 的补全脚本到 stdout（可 `eval "$(diffwalk completion bash)"` 或写入 `~/.bashrc`/`~/.zshrc`/`~/.config/fish/completions/diffwalk.fish`）。
  - 覆盖范围：顶层选项（`--compare/--debug-diff/--json/-h/--version` 等）、位置参数 ref 直通、子命令 `comment`（list/export/sessions/send/scopes/summary/review/show/reply/edit/add/move/resolve/reopen/delete/help）、`ignore`（check/rules/path/init）、`mark`（list/add/remove/clear/help）；每个子命令下补全其主要 flag（值型 flag 给出取值提示如 `--compare`、`--status`、`--sort`；`--help` 时提示子命令）。
  - 无参数或未知 shell：退出码 2 并在 stderr 打印用法；`help` / `-h` / `--help` 打印用法退出 0。
  - 只读：不访问仓库或数据库。
- `cmd/diffwalk/main.go` 分派 `completion`；`usageHead` 加一行；README 新增 `## Shell completion` 小节。
- 测试 `cmd/diffwalk/completion_test.go`：三种 shell 输出含关键子命令/flag、未知 shell/无参数退出 2、help 退出 0、脚本非空且不含占位符、未初始化仓库也可运行。

## Assumptions

- 脚本是静态生成的（与 `gh completion -s` 同思路），不实现动态 `__complete` 协议；补全只做子命令/flag/固定取值提示，路径补全交给 shell 默认行为。
- `completion` 不改变 TUI 启动路径；`diffwalk completion ...` 在 TUI 分发前处理。

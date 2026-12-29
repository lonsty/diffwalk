# Proposal: 变更列表合并 name-status 与 numstat 读取

## Why

`git.ListChanged`（`internal/git/git.go`）为获取文件状态、重命名对与增删行数，每个 reload 依次启动两个 `git diff` 进程：`--name-status -M -z` 与 `--numstat -M -z`，再加上 `DiffRange` 的 merge-base/rev-parse。文件多时多一个完整 diff 遍历进程。成熟工具（lazygit、gitui）通过单次 git 调用同时取得状态与计数；git 的 `--raw`/`--numstat` 或 `diff-tree --raw --numstat` 提供可一次解析的组合输出，避免对同一范围做两遍 diff 遍历。

## What Changes

- `git.ListChanged` 将两个 `git diff` 调用合并为一次 `git diff --raw --numstat -M -z`（实测 `--name-status --numstat` 会被后者覆盖只输出一种，`--raw --numstat` 同时输出 raw 记录与 numstat 记录），解析同一输出得到状态/重命名对与增删行数；解析失败或异常输出回退到逐项调用，保持结果一致。
- 不改变 `ListChanged` 返回的 `[]diff.FileEntry` 内容、排序、错误语义。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `git-change-list`: 变更列表在一次 git diff 调用中同时取得 name-status 与 numstat，减少 reload 子进程数且结果不变。

# Proposal: diffwalk bookmark CLI 子命令

## 背景

第 294 轮把 diff 页书签（`B`/`'`）持久化到 SQLite 的 `bookmarks` 表（按 repo、scope、
path、anchor_key 保存），但只有 TUI 能读写，脚本/代理无法查看或批量管理当前范围的书签。
已有 `mark` CLI 管理审阅标记、`comment` CLI 管理评论，缺少对应的 `bookmark` 入口。

## 目标

- 新增 `diffwalk bookmark <list|add|remove|clear|help>`：
  - `list [--json|--jsonl] [--scope KEY] [--path PATTERN]... [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]`：
    列出当前派生范围（或显式 `--scope`）的书签，行格式 `<path>:<line>  <anchor>`（anchor 为
    `new N` / `old M`），`--json` 输出 `{scope,base,head,compare,bookmarks:[{path,old,new,line,anchorKey}]}`，
    `--jsonl` 每行一个书签对象（`--scope` 时不输出 base/head/compare，与 mark list --scope 一致）；
    `--path` 支持与 mark/stats 相同的 gitignore 风格 glob（可重复，逗号不拆，并集）；
    `--sort path`（默认，path/line/anchor）或 `line`（line/path/anchor），`--reverse` 反转；
    无书签输出 `no bookmarks`。
  - `add <path>:<line>` / `remove <path>:<line>`（或 `--new N`/`--old N` 形式 `--path PATH`）：
    写入/删除当前派生范围的一个书签，成功文本 `bookmarked <path>:<line>` / `unbookmarked <path>:<line>`，
    `--json` 输出 `{action,scope,path,old,new,anchorKey,changed}`（幂等 add 已存在 / remove 不存在时
    changed=false）；`--dry-run` 只预览不写；写命令需要可派生范围（拒绝 `--scope`）。
  - `clear [--dry-run] [--json]`：清空当前派生范围的全部书签，输出 `{action,scope,count,dryRun?}`，
    无书签时 `no bookmarks`。
- 只读子命令（list / add --dry-run / remove --dry-run / clear --dry-run）用 `OpenReadOnly`，
  不创建数据库；写命令用 `Open` 并记录 scope 元数据（复用 store.SetBookmark）。
- 接入 `main.go` 分派、`usageHead`、completion 表（含值补全）、README（新增 Bookmark CLI 段）
  与 spec delta（review-state）；新增 `cmd/diffwalk/bookmark_test.go` 覆盖 list/add/remove/clear、
  JSON/JSONL、幂等、dry-run、--scope、--path glob、--sort、错误码（2 用法错误 / 1 仓库或范围错误）。

## 非目标

- 不改 TUI 书签行为；`mark`/`comment` CLI 不变；不做 `bookmark list --count`。

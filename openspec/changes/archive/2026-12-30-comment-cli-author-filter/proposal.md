# Proposal: comment CLI 支持按作者过滤（--author）

## Why

评审范围里的评论来自不同作者：TUI 里人写的（git 用户，source human）和 agent 通过 `--as` 写的（如 Claude）。目前 `list`/`export`/批量 `resolve`/`reopen` 只能按 `--status` 与 `--path` 过滤，agent 想只看同伴/自己的评论（例如“只列出 Claude 写的 open 评论后逐个处理”“只 resolve Claude 自己写的评论”）只能拉全量 JSON 后自行筛选。成熟评审 CLI（gh、glab 等）都支持 `--author` 过滤，和已有 `--status`/`--path` 组合生效。

## What Changes

- `diffwalk comment list` 与 `export` 新增可重复的 `--author NAME`（每次一个完整作者名，不按逗号拆分，支持含逗号的 git 用户名）：仅保留根消息作者（`RootAuthor()`，大小写不敏感）匹配任意 NAME 的评论；`--author=` 或仅空白/逗号的值以退出码 2 拒绝；与 `--status`/`--path` 同时满足（AND）。
- `diffwalk comment resolve --all` / `reopen --all` 接受同样的 `--author NAME`（与 `--path` 一样仅与 `--all` 一起使用，显式 ID 模式以退出码 2 拒绝），只处理作者匹配且目标状态、非 outdated 的评论。
- 空结果提示：使用 `--author` 过滤导致空结果时不输出 `stored scopes` 提示（与 `--status`/`--path` 一致）。
- 更新 `commentUsage`、README `Comment CLI` 段落与参数说明。
- 不改变存储 schema、评论创建/编辑语义或其它子命令。

## Assumptions

- 作者过滤匹配评论根消息作者（`RootAuthor()`，空时回退到评论 author 字段），不匹配回复作者或 resolver；大小写不敏感。
- 每个 `--author` 只表示一个名字（parseFlagsMulti 对 `author` 不按逗号拆分），TrimSpace 后为空或只含逗号时视为缺值退出码 2。

# Proposal

## Why

书签已有 TUI（`B`/`'`）与 `diffwalk bookmark list|add|remove|clear`，但评审者/脚本仍缺两类能力：
1. `bookmark add/remove` 只接受 `PATH:LINE` 或 `--path PATH --new|--old N` 单条目标，批量增删（如从 `bookmark list --jsonl` 管道回灌、批量清理某类锚点）需要循环调用且无干跑合并输出；同时 `bookmark list` 无法按锚点类型（new 侧 / old 侧）过滤。
2. 书签的**陈旧性**不可见：文件内容变化后书签仍保留（round 294 的设计），TUI 的 `'` 跳到不在 diff 中的锚点只给一条 notice，CLI 也无法区分“仍有效”“anchor 已不在当前 diff”的书签。成熟评审工具（GitHub/Gerrit review 线程、IDE breakpoint bookmark）会把断开的锚点标为过期并可一键清理（类似 mark 的 stale/prune）。

本轮为书签补齐：`bookmark checks`（只读诊断，列出/stale 判断当前 scope 书签与派生 diff 的匹配状态，文本/JSON/JSONL）、`bookmark prune`（删除 stale 书签，支持 `--dry-run`/`--json`）、`bookmark add/remove --stdin`（JSONL 批量输入，支持 `--dry-run`/`--json`，按 `changed`/错误逐行汇总），以及 `bookmark list --side new|old` 过滤；并同步 completion、usage、README 与 spec。

## What Changes

- `diffwalk bookmark list` 新增 `--side new|old`（与 `--json`/`--jsonl`/`--path`/`--sort`/`--reverse` 组合；过滤发生在排序前；未知值 exit 2）。
- 新子命令 `diffwalk bookmark checks [--json|--jsonl] [--path PATTERN]... [--scope KEY] [--base REF] [--head REF] [--compare MODE]`：对每个书签计算 `status`：`ok`（路径在变更集且锚点在对应侧 diff 中）、`stale-file`（路径不在变更集）、`stale-line`（路径在但锚点不在对应侧 diff 中）；文本行 `<status>  <path>:<line>  new N|old M`，无书签 `no bookmarks`，JSON `{scope,base,head,compare,stale,bookmarks:[{path,old,new,line,anchorKey,status,reason}]}`，JSONL 每行一个条目；只读、不创建数据库；`--scope` 与 `--base/`--head/`--compare` 互斥（exit 2）。
- 新子命令 `diffwalk bookmark prune [--dry-run] [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE]`：删除当前派生 scope 中 stale 的书签（与 checks 同一判定）；文本每行 `<path>:<line>  new N|old M  pruned`（dry-run 为 `would be pruned`），无 stale `no stale bookmarks`；JSON `{action:"pruned",scope,paths,count,dryRun?}`；dry-run 与无 stale 时不创建数据库；`--scope` 拒绝 exit 2。
- `bookmark add|remove --stdin`：从标准输入读取 JSONL（每行 `{"path":"a.txt","new":2}` 或 `{"path":"a.txt","old":2,"anchorKey":"o:2"}`；也接受 `{"path":"a.txt:2"}` 形式与 `{"path":"a.txt","anchorKey":"n:2"}`；未知字段/非法 JSON/非正行号 exit 2 并报告行号）；不能与位置 `PATH:LINE` 或 `--path/--new/--old` 混用（exit 2）；逐行写入，输出文本每行 `<action> <path>:<line>`（dry-run 前缀 `would be `），`--json` 输出 `{action,scope,results:[{path,old,new,line,anchorKey,changed,error?}],changed,unchanged,failed,dryRun?}`（坏锚点行记 error 且不写，继续处理其余行，最后退出 1 若 failed>0）；全部成功退出 0；`--dry-run` 只读不建库。
- completion 组更新（list 加 `--side`；add/remove 加 `--stdin`；新 `checks`/`prune` 子命令及选项）；`bookmarkUsage` 与 `usageHead` 不变（子命令列表已是 list|add|remove|clear，更新为含 checks|prune）；README `## Bookmark CLI` 补充。
- spec delta：`review-state` ADDED 4 个 Requirement（checks、prune、stdin 批量、list --side 与参数退出码）。

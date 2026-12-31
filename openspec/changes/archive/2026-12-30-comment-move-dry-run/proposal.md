# Proposal: comment move 支持 --dry-run 预览

## 背景

`comment resolve`/`reopen`/`delete` 与 `scopes --prune` 都支持 `--dry-run` 预览将影响哪些评论、不修改数据库；唯独 `comment move`（单个与 `--stdin` 批量）没有。脚本在批量重锚之前无法先校验冲突与目标行并打印将变更的 id。

## 目标

- `comment move <id> --path P (--new N|--old N) --as NAME --dry-run [--json]`：完成与真实移动相同的全部校验（actor、显式 `--scope` 拒绝、范围推导、comment 存在且属于当前 scope、目标行可解析、anchor 冲突检测），不写数据库（只读打开存储）；文本输出 `would move <id> (<path> <anchor>)`，`--json` 输出原评论对象（anchor 仍为旧值）并带 `"dryRun": true`？——检查其它命令：dry-run 文本为 `<id> would resolve by <actor>`、`--json` 为 `{action, scope, ids, count, dryRun:true}`。为了一致：move 的 dry-run 文本 `would move <id> (<path> <old/new anchor>)`；`--json` 输出单个评论对象（同 `move --json`，字段不变）。
- `comment move --stdin --as NAME --dry-run [--json]`：解析与校验全部行（同真实批量：unknown id、foreign scope、行解析失败、重复锚点、anchor 冲突都会失败），不写库；文本每行 `would move <id> (<path> <anchor>)` 按输入顺序；`--json` 输出按输入顺序的评论对象数组（anchor 为旧值）。
- 拒绝组合：`--dry-run` 不能和真实写入一起——没有其它冲突标志；`move` 不需要 `--as` 才能预览？保持 `--as` 必填与真实一致（校验输入完整）。
- usage、README、completion（move 的 `--dry-run`）同步。

## 非目标

- 不改 `move` 的真实写入语义
- 不改其它命令的 dry-run 形态

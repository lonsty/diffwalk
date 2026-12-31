# Proposal: comment add --dry-run 预览

## 目标

为 `diffwalk comment add <--path PATH (--new N | --old N) --as NAME --message MSG>` 与 `comment add --stdin` 增加 `--dry-run` 预览：执行全部校验（actor、目标行可解析、重复锚点与 anchor 冲突），以只读方式打开存储、不创建评论。

## 背景

`resolve` / `reopen` / `delete` / `move` / `send` / `scopes --prune` 的 dry-run 已覆盖，只有 `comment add` 还缺预览。脚本或助手在批量写入评论前无法先确认锚点与冲突，容易半途失败；补上后所有写入型 comment 子命令都有一致的预览能力。

## 范围

- `cmdAdd`：`--dry-run` 跳过 `CreateComment`，文本输出 `would add (<path> <loc>, open)`，`--json` 输出带合成锚点/消息的预览对象（`id` 为空、不含 `dryRun`）。
- `cmdAddBatch`：`--dry-run` 全量校验后按输入顺序输出每行 `would add (<path> <loc>, open)`，`--json` 输出预览对象数组。
- 只读打开存储（不建库、不写 sidecar）。
- completion 补 `--dry-run`；usage 与 README 同步。

## 非目标

- 不分配评论 id、不写数据库、不生成 blob。

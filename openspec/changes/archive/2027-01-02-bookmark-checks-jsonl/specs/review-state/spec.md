# Spec Delta

## ADDED Requirements

### Requirement: diffwalk bookmark checks 诊断书签状态
`diffwalk bookmark checks` SHALL 按派生 scope（或显式 `--scope KEY`）逐条列出书签并判定 `status`：`ok`（路径在变更集且锚点在对应侧 diff）、`stale-file`（路径不在变更集）、`stale-line`（锚点不在对应侧 diff）；文本行 `<status>  <path>:<line>  new N|old M`，无书签输出 `no bookmarks`；`--json` 输出 `{scope,base,head,compare,stale,bookmarks}`（`stale` 统计非 `ok` 条目，含 git 失败记 `status:"error"` 的条目，此时退出 1），`--jsonl` 每行一个 `{path,old,new,line,anchorKey,status,reason}`；支持 `--path PATTERN`、`--sort path|line`、`--reverse`；`--scope` 与 `--base/`--head/`--compare` 互斥（exit 2）；checks MUST 只读且不创建数据库，stale 条目属正常结果退出 0。

#### Scenario: 区分 ok 与 stale
- **WHEN** 范围中有 `a.txt` new 2（有效）、`ghost.txt` new 1（不在变更集）与 `a.txt` --old 99（不在 diff）的书签，运行 `diffwalk bookmark checks --json`
- **THEN** 输出三项 status 依次为 `ok`、`stale-file`、`stale-line`，`stale: 2`，退出 0

#### Scenario: 显式 scope 与只读
- **WHEN** 在无数据库的新 DIFFWALK_HOME 下运行 `diffwalk bookmark checks --scope KEY --json`
- **THEN** 输出 `stored:true` 且不创建数据库

### Requirement: diffwalk bookmark prune 清理 stale 书签
`diffwalk bookmark prune [--dry-run] [--json]` SHALL 删除当前派生 scope 中 status 非 `ok` 的书签（判定同 checks）；文本每行 `<path>:<line>  new N|old M  pruned`（dry-run 为 `would be pruned`），无 stale 输出 `no stale bookmarks`；`--json` 输出 `{action:"pruned",scope,paths,count,dryRun?}`；`--scope` MUST 被拒绝（exit 2）；`--dry-run` 与无 stale 时 MUST NOT 创建数据库；只删除 stale 行，有效书签与其他 scope 不变。

#### Scenario: prune dry-run 与真实删除
- **WHEN** 范围有有效书签与 stale 书签各一，先运行 `diffwalk bookmark prune --dry-run`，再运行 `diffwalk bookmark prune --json`
- **THEN** dry-run 输出 `would be pruned` 且书签仍在；真实 prune 后 `count:1`，`list` 只剩有效书签

### Requirement: diffwalk bookmark add/remove --stdin 批量输入
`diffwalk bookmark add|remove --stdin` SHALL 从标准输入读取 JSONL（每行含 `path`，可带 `:LINE` 后缀，以及 `new`/`old` 或 `anchorKey`），全部行先解析校验后才执行；非法 JSON/未知字段/非正行号/缺字段整体退出 2 且不写；逐条执行时锚点无效的行记入 `results[].error`（不写该行，其余继续），有 failed 时退出 1，否则 0；`--json` 输出 `{action,scope,results,changed,unchanged,failed,dryRun?}`；`--stdin` 与位置 `PATH:LINE` 或 `--path/`--new/`--old` 互斥（exit 2）；`--dry-run` 只读且不创建数据库。

#### Scenario: 批量混合有效与坏锚点
- **WHEN** 对 `{"path":"a.txt","new":2}\n{"path":"ghost.txt","new":1}` 运行 `diffwalk bookmark add --stdin --json`
- **THEN** 有效行写入且 `changed:1`，坏锚点行 `error` 非空且 `failed:1`，退出 1

#### Scenario: 坏输入整体拒绝
- **WHEN** 运行 `diffwalk bookmark add --stdin` 并输入 `{"path":"a.txt","new":0}` 或非法 JSON
- **THEN** 退出 2 且不写入任何书签

### Requirement: diffwalk bookmark list --side 过滤
`diffwalk bookmark list --side new|old` SHALL 只保留对应锚点侧的书签（`new` 保留 `old==0`，`old` 保留 `new==0`），发生在 `--path` 过滤之后、排序之前；与 `--json/`--jsonl/`--sort/`--reverse` 组合；未知值 exit 2。

#### Scenario: 按侧过滤
- **WHEN** 范围有 `a.txt` new 2 与 `b.txt` old 1 两个书签，运行 `diffwalk bookmark list --side old`
- **THEN** 只输出 `b.txt:1  old 1` 一行

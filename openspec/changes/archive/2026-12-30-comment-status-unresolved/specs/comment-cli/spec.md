# Spec Delta

## ADDED Requirements

### Requirement: comment CLI --status 支持 unresolved

所有接受 `--status` 的 comment 子命令（`list`、`export`、`summary`、`review`、`delete --all`）SHALL 额外接受 `unresolved`（大小写不敏感）：它匹配状态为 open 或 outdated 的评论（outdated 优先于 resolved），并可与其它状态（如 `--status unresolved --status resolved`）组合，三态全覆盖时等价于不过滤。`send` 仍只接受 `--status open`，传入 `unresolved` MUST 以退出码 2 失败并说明仅 open 可发送。未知 `--status` 值以及空值错误文案 MUST 列出 `open, resolved, outdated or unresolved`。`review --check` 的 open/outdated 拆分计数按实际状态计数，不受 `unresolved` 过滤影响。

#### Scenario: list 过滤 unresolved
- **WHEN** 当前范围有 open、resolved、outdated 各一条评论，用户运行 `diffwalk comment list --status unresolved`
- **THEN** 只输出 open 与 outdated 两条，resolved 不出现；`--json` 与文本一致

#### Scenario: 与 resolved 组合等于全量
- **WHEN** 用户运行 `diffwalk comment list --status unresolved --status resolved`
- **THEN** 输出与不带 --status 时相同的全部三条评论

#### Scenario: export/summary/review/delete 的 unresolved
- **WHEN** 用户运行 `diffwalk comment summary --status unresolved`、`comment export --status unresolved`、`comment review --status unresolved` 与 `comment delete --all --status unresolved --as Claude`
- **THEN** 均按 open + outdated 集合统计/导出/删除，resolved 不计入

#### Scenario: send 仍只允许 open 与错误文案
- **WHEN** 用户运行 `diffwalk comment send --to x --status unresolved`、`--status bogus` 或 `--status=`
- **THEN** 三者均以退出码 2 失败，前者说明仅 open 可发送，后两者错误文案列出 open, resolved, outdated or unresolved

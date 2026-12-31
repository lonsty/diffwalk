# Spec Delta

## ADDED Requirements

### Requirement: diffwalk mark prune 清理失效标记

`diffwalk mark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]` SHALL 从工作树推导当前范围，删除该范围中失效的审阅标记（fingerprint 不再校验通过或路径已离开变更列表），MUST 保留仍有效的标记；非 `--dry-run` 且存在失效标记时 MUST 在一次存储事务中删除这些标记；`--dry-run` 与无失效标记时 MUST NOT 创建数据库或作用域行；`--scope`、未知标志、多余参数 MUST 以退出码 2 失败；读取已存标记失败时 MUST 以退出码 1 失败且 MUST NOT 删除任何标记。文本每行 `<path>  pruned`（dry-run 为 `<path>  would be pruned`），无失效标记输出 `no files`；`--json` MUST 输出 `{action:"pruned", scope, paths, count}`（dry-run 附 `dryRun:true`，paths 为数组）。

#### Scenario: 只清失效标记
- **WHEN** 范围内 a.txt 标记仍有效、b.txt 内容已变化，运行 `diffwalk mark prune --json`
- **THEN** b.txt 的标记被删除，a.txt 仍为 reviewed，输出 action 为 pruned 且 count 为 1

#### Scenario: dry-run 与无失效标记
- **WHEN** 运行 `diffwalk mark prune --dry-run`，或范围没有失效标记
- **THEN** 不写入存储且输出 would be pruned 或无失效标记的 no files

#### Scenario: 拒绝 --scope 与多余参数
- **WHEN** 运行 `diffwalk mark prune --scope x` 或附带位置参数
- **THEN** 以退出码 2 失败且不修改任何标记

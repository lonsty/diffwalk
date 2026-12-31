# Tasks

- [ ] 1. `stats.go`：`parseStatsDepth`、`statsDirKeyDepth`、`buildStatsResult` depth 参数、`statsSortKeys` 增加 `low` 与 `sortStatsDirs` low 分支。
- [ ] 2. `statsCLI.run` 解析 `--depth`（组合/取值错误退出 2）并传入 `buildStatsResult`。
- [ ] 3. 更新 `statsUsage`、completion（`--depth` 与 `low`）与 README Stats 段。
- [ ] 4. `stats_test.go` 增加深度分组、非法 depth、low 排序与 completion 覆盖。
- [ ] 5. 运行 gates、code review、修复发现，同步 spec（`cli-stats`）并归档交付。

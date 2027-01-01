# Design: review 与 summary 的 unresolved/open/outdated 排序

## 决策

- `fileSortRow` 增加 `open`、`outdated` 字段；`comment review` 填充 `open: f.Comments.Open`、`outdated: f.Comments.Outdated`，`unresolved` 分支比较 `open + outdated`。`comments` 仍比较三者总和（保持既有行为）。
- `fileSortKeys = {"path","size","added","deleted","status","low","reviewed","unreviewed","comments","open","outdated","unresolved"}`（未知值错误列表随之更新）；`markListSortKeys` 不变；`mark list` 对 `open`/`outdated`/`unresolved`/`comments` 统一以退出码 2 拒绝并提示仅 `comment review` 支持。
- `cliSummarySortKeys = {"path","total","open","resolved","outdated","unresolved","updated"}`；`unresolved` 与现有计数键同为降序，平手按路径；`--reverse` 沿用统一反转。
- completion 更新 review 与 summary 的 `--sort(...)` 提示；usage/README 同步。

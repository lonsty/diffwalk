# Proposal: comment scopes --sort / --reverse 与 picker 分页测试去抖动

## Why

`comment list`、`comment summary` 与 `comment review` 都支持 `--sort` 与 `--reverse`，但 `comment scopes` 只能按最近更新固定排序，无法按评论数找最活跃范围、也无法按范围键字典序浏览或反转顺序；与同族命令的排序体验不一致。同时 `internal/ui/picker_paging_test.go` 的 `TestPickerPagesByVisibleHeightAndWheel` 用提交主题 `c45` 做 `strings.Contains` 子串匹配，会误命中可见短哈希中的 `c45`（如 `5ea9c45`），导致测试偶发假失败（已知 flake）。本轮一起补齐 scopes 排序并修复该测试的匹配歧义。

## What Changes

- `diffwalk comment scopes` 新增 `--sort updated|comments|key`（默认 `updated`：最近更新降序、同时间键升序，与现有行为一致；`comments`：评论数降序、并列键升序；`key`：范围键升序）与 `--reverse`（翻转最终顺序，含并列）。排序与反转同时作用于文本输出与 `--json` 数组，且与 `--empty` 过滤组合；`--sort`/`--reverse` 与 `--prune` 同时使用以退出码 2 拒绝（说明仅用于列出）；未知 `--sort` 值退出 2。
- completion：`scopes` 值补全加 `--sort(updated|comments|key)` 与 `--reverse`；`commentUsage` scopes 行与 README Comment CLI 段更新。
- 测试：新增 `cmd/diffwalk/comment_scopes_sort_test.go` 覆盖三个排序键、reverse、与 `--empty`/`--json` 组合、未知值、与 `--prune` 冲突、只读性；`internal/ui/picker_paging_test.go` 改为无歧义主题 `commit-c<N>` 消除子串误命中 flake。
- spec：`comment-cli` 追加 requirement；`cli-completion` 同步 scopes 补全描述。

## Assumptions

- 与 list/summary 一致，`--reverse` 简单翻转最终顺序（并列也反转）。
- 默认排序保持 `updated` 不变，现有测试与调用方无需更改。

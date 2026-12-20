# Proposal

## Why

agent 调用 `diffwalk comment list` 时通常只关心仍需处理的 open 评论（或需要复核的 outdated/resolved 评论），目前只能拿到全部评论后在调用侧自行过滤；JSON 输出里的状态字段可以过滤，但人读输出与 agent 脚本都缺乏统一、稳定的筛选入口。参考 GitHub CLI 的 `--state` / `--search` 过滤习惯，为 `list` 增加按状态筛选。

## What Changes

- `diffwalk comment list` 新增 `--status <open|resolved|outdated>`（可重复或逗号分隔以多选，如 `--status open,outdated`）；取值与三类型计数口径一致：`open` = 未 outdated 且未 resolved，`resolved` = 未 outdated 且已 resolved，`outdated` = 所有 outdated（含已 resolved outdated）。
- 不传 `--status` 保持现有行为；未知状态值以退出码 2 失败并给出用法。空结果仍输出 `scope: <key>` 与 `no comments`（人读）/ 空数组（JSON）。
- 当范围状态无法判定（显式 `--scope` 且不匹配当前推导范围）时，无法可靠判定 `open`/`resolved`/`outdated`；此时 `--status` 过滤 MUST 以防误判方式处理：`open`/`resolved`/`outdated` 均不匹配，返回空结果并在 stderr（或人读输出）说明状态未知——或更优：使用 JSON 的 `outdatedUnknown` 约定，仅当 `--status` 存在且状态未知时报错退出 1。选择：状态未知且带 `--status` 时以退出码 1 失败并提示需要能推导当前范围的 base/target。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `comment-cli`: 列表输出补充 `--status` 状态筛选。

## Impact

- `cmd/diffwalk/comment.go`: `cmdList` 解析 `--status` 并过滤条目；usage 与 README 更新。
- 测试：CLI 状态筛选（open/resolved/outdated、多值、非法值、未知状态范围失败、JSON 与人读一致）。

# Spec Delta

## ADDED Requirements

### Requirement: mark list --sort 新增 low/reviewed/unreviewed

`diffwalk mark list --sort KEY` SHALL 额外接受 `low`（low-attention 文件在前）、`reviewed`（已审阅文件在前）与 `unreviewed`（未审阅文件在前）；平手一律按路径升序，`--reverse` 翻转最终顺序（含平手），并 MUST 同时作用于文本、`--json` 的 `files` 数组与 `--jsonl` 行顺序；`--sort comments` MUST 以退出码 2 拒绝并说明仅 `comment review` 支持；未知 `--sort` 值 MUST 以退出码 2 失败并列出 path, size, added, deleted, status, low, reviewed, unreviewed；默认（不带 `--sort`/`--reverse`）输出 MUST 逐字节不变。

#### Scenario: 按审阅状态与低关注排序
- **WHEN** 当前范围有已审阅文件、未审阅普通文件与 low-attention 文件，用户运行 `diffwalk mark list --sort reviewed`、`--sort unreviewed` 与 `--sort low`
- **THEN** 分别把已审阅、未审阅、low-attention 文件排在前，并列按路径；`--reverse` 后顺序完全反转

#### Scenario: comments 键在 mark list 被拒绝
- **WHEN** 用户运行 `diffwalk mark list --sort comments`
- **THEN** 以退出码 2 失败，stderr 说明 comments 仅由 comment review 支持

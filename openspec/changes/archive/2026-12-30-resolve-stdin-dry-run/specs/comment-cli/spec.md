# Spec Delta

## MODIFIED Requirements

### Requirement: comment resolve/reopen --stdin 输入校验与标志冲突

`--stdin` 输入行 MUST 通过校验：id 必填；`resolve` 字段若出现必须为布尔值（`null`、字符串、数字拒绝）；重复 id 行拒绝；未知字段拒绝；空输入退出 2。`--dry-run` 是与 `--stdin` 合法的组合（只读预览）；`--stdin` MUST 与位置 id、`--all` 及 `--path/--author/--text/--scope/--base/--head/--compare/--since/--until` 互斥；缺少 `--as` 或违反互斥均以退出码 2 失败。

#### Scenario: 非法输入
- **WHEN** 输入 `{"id":"c1","resolve":"yes"}`、`{"id":"c1","resolve":null}`、重复 `{"id":"c1"}` 行、`{"id":"c1","bogus":1}` 或空输入
- **THEN** 均以退出码 2 失败并在 stderr 点名输入行或说明原因

#### Scenario: 冲突标志
- **WHEN** 用户运行 `diffwalk comment resolve --stdin c1 --as Claude`、`--stdin --all --as Claude` 或 `--stdin --path a.txt --as Claude`
- **THEN** 均以退出码 2 失败并在 stderr 说明冲突

## ADDED Requirements

### Requirement: comment resolve/reopen --stdin 支持 --dry-run 预览

`comment resolve --stdin` 与 `comment reopen --stdin` SHALL 接受 `--dry-run`：逐行完成与真实写入相同的解析与校验（id、resolve 布尔、重复 id、全部 id 存在），以只读方式打开存储且不修改任何评论。文本每行输出 `<id> would be resolved|would be reopened by <actor>`（按输入顺序）；`--json` 输出按输入顺序的评论对象数组（outdated 与 `show --json` 一致）。任一 id 缺失 MUST 以退出码 1 失败并带 `line N:` 前缀且不改动任何评论。

#### Scenario: 批量 dry-run 不写入

- **WHEN** 用户运行 `diffwalk comment resolve --stdin --dry-run --as Claude` 提交两条合法行
- **THEN** 退出码 0，文本按输入顺序输出 `would be resolved` 行，评论的 resolved 状态不变

#### Scenario: 缺失 id 失败

- **WHEN** 输入的某行 id 不存在
- **THEN** 退出码 1 且错误带 `line N:`，任何评论都未被修改

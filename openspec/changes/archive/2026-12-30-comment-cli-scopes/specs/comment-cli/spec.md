# Spec Delta

## ADDED Requirements

### Requirement: comment scopes 子命令列出已存评论范围

`diffwalk comment scopes [--json]` SHALL 列出当前仓库在全局数据库中存储的所有评论范围（按最近更新降序），供发现 `--scope KEY` 的合法取值；文本模式每行 MUST 包含范围键、种类、比较模式、基线提交短哈希、评论数与更新时间，空结果输出 `no stored scopes`；`--json` MUST 输出字段为 `key`/`mode`/`kind`/`base`/`comments`/`updatedAt` 的数组（空结果为 `[]`，时间 RFC3339 UTC）；`updatedAt` SHALL 反映范围最近活动时间（创建评论、回复、解决/重开、编辑、重新挂载、删除、标记或基线变化）；未知标志或多余位置参数以退出码 2 失败；命令 MUST NOT 修改评论、范围或标记记录（与其他读命令一样，首次使用时打开共享数据库会创建并注册仓库行）。

#### Scenario: 列出多个范围
- **WHEN** 当前仓库先后写入两个范围（如 `master...feature/x` 与 `3dot:master...feature/x`）的评论，用户运行 `diffwalk comment scopes`
- **THEN** 标准输出按最近更新顺序列出两个范围键，每行含评论数、模式/种类、基线短哈希与 RFC3339 更新时间，退出码 0

#### Scenario: JSON 输出与空结果
- **WHEN** 新仓库没有任何已存范围，用户运行 `diffwalk comment scopes --json`
- **THEN** 标准输出为 `[]`，退出码 0；文本模式输出 `no stored scopes`

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk comment scopes --bogus` 或带多余位置参数
- **THEN** 命令以退出码 2 失败并在标准错误说明

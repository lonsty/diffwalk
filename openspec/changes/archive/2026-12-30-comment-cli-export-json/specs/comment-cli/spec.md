# Spec Delta

## ADDED Requirements

### Requirement: comment list 支持 --count 计数输出

`diffwalk comment list --count` SHALL 输出选中评论数量（`0 comments`/`1 comment`/`N comments`），遵循与 list 相同的过滤标志；`--count` 与 `--json` MUST 互斥（退出码 2）；MUST NOT 输出评论行、stored scopes 提示或修改数据库。

#### Scenario: 计数输出
- **WHEN** 范围有 2 条 open 评论，用户运行 `diffwalk comment list --count` 与 `--count --path a.txt`
- **THEN** 分别输出 `2 comments` 与对应文件计数，退出码 0

#### Scenario: 互斥与过滤组合
- **WHEN** 用户运行 `diffwalk comment list --count --json` 或 `--count --status open`
- **THEN** 前者退出码 2；后者输出 open 计数

### Requirement: comment export 输出结构化 JSON 字段

`diffwalk comment export --json` SHALL 输出包含 `repo`/`scope`/`base`/`head`/`compare`/`comments`/`ids`/`count`/`text` 的 JSON 对象；`comments` 为过滤后的评论列表（与 `list --status` 同一三类型分类，按 path/line/created/id 排序，含 id/path/行锚点/quote/blob/resolved/author/messages）；`ids` 与 `count` 一致且等于 `comments` 的 id 列表；`text` MUST 等于同条件 Markdown 导出文本；`--out` 原子写入 JSON；空范围 `count` 为 0 且数组为空；导出 MUST NOT 修改数据库。

#### Scenario: JSON 导出内容一致
- **WHEN** 用户运行 `diffwalk comment export --json`
- **THEN** JSON 的 `ids`/`count`/`comments` 与 `--status`/`--path` 过滤后的集合一致，`text` 等于同参数未加 `--json` 的输出

#### Scenario: resolved/outdated 状态筛选
- **WHEN** 评论已 resolved，用户运行 `diffwalk comment export --json --status resolved`
- **THEN** JSON 的 `comments`/`ids`/`count` 包含该评论（与 `list --json --status resolved` 一致），而 `text` 仍按 TUI 规则跳过其正文

#### Scenario: --out 写入 JSON
- **WHEN** 用户运行 `diffwalk comment export --json --out out.json`
- **THEN** 文件为标准 JSON 且与 stdout 的 JSON 一致，stdout 打印写入确认

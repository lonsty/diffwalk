# comment-cli Specification

## Purpose

评论命令行（`diffwalk comment`）的只读查询与导出行为。

## Requirements

### Requirement: comment export 子命令导出 Markdown 清单

`diffwalk comment export` SHALL 输出与 TUI `y` 导出相同格式的紧凑 Markdown 评论清单（范围头、`list`/`reply`/`resolve` 命令提示、按路径与行排序的评论线程及全部消息），MUST 复用 `comment.Format` 生成文本并遵循与 `list` 相同的范围推导与 `--scope`/`--base`/`--head`/`--compare` 标志语义；范围头的 base/head 标签 MUST 使用每个端点解析后的显示引用（`--scope` 从存储 key 还原分支名或短哈希，`3dot:` 前缀不算作 base 标签的一部分，工作树 head 显示为 `working tree`）。不传 `--status` 时导出 open（未 resolved 且未 outdated）评论集合（与 TUI 一致）；`--status` 可按 open/resolved/outdated 筛选，但 resolved 评论与 TUI 规则一致始终不出现在正文里（resolved 筛选结果只有范围头），未知值以退出码 2 失败；`--status` 需要 outdated 状态可知（由当前工作树推导的范围），否则退出码 1 并提示传 `--base`/`--head`。当范围以 `--scope` 显式给出且 outdated 状态未知时，默认导出在标准错误警告并跳过 outdated 过滤（只导出未 resolved 评论）。`--out FILE` SHALL 原子写入文件（自动创建父目录，临时文件 + 重命名），并在标准输出打印确认行；否则输出到标准输出；导出 MUST NOT 修改数据库。

#### Scenario: 导出与 TUI 相同文本
- **WHEN** 当前范围有 open 与 resolved 评论，用户运行 `diffwalk comment export`
- **THEN** 标准输出为与 TUI `y` 导出一致的 Markdown（含范围头与提示行、只含 open 评论），退出码 0

#### Scenario: 写入文件
- **WHEN** 用户运行 `diffwalk comment export --out nested/dir/comments.md`
- **THEN** 自动创建父目录，文件内容与导出文本一致，标准输出给出写入确认，数据库未修改

#### Scenario: 显式范围的头部与未知 outdated 状态
- **WHEN** 用户运行 `diffwalk comment export --scope master...feature`
- **THEN** 范围头显示 `base: master` 与 `head: feature`，标准错误给出 outdated 状态未知的警告，退出码 0

#### Scenario: 未知状态筛选
- **WHEN** 用户运行 `diffwalk comment export --status bogus`
- **THEN** 命令以退出码 2 失败并在标准错误说明可用状态值

#### Scenario: 未知 outdated 状态下使用 --status
- **WHEN** 用户运行 `diffwalk comment export --scope master...feature --status open`
- **THEN** 命令以退出码 1 失败并在标准错误提示 outdated 状态不可知

# Design

## Context

上一变更 `comment-threads-sqlite-cli` 已实现评论线程与全局 SQLite 存储。当前 `comment.NewID` 生成 `c` + 8 位 base32；卡片 `commentCardBodyRows` 以空行和 `author:` 文本行区分回复。两项改动都只涉及领域 ID 格式与卡片渲染，不影响存储 schema 或 CLI 语义。

## Goals / Non-Goals

**Goals:**
- 去掉无意义的 `c` 前缀；ID 仍是全局唯一、随机、不复用。
- 卡片回复视觉上与根消息清晰区分，带作者与时间。

**Non-Goals:**
- 不迁移或兼容旧格式 ID。
- 不改变消息存储结构、解决/重新打开语义或导出格式（导出仍按作者与时间显示消息）。

## Decisions

### 1. 无前缀 ID

- `comment.NewID`：`crypto/rand` 取 8 字节映射到 base32 字母表 `abcdefghijklmnopqrstuvwxyz234567`，返回 8 字符；冲突仍由主键唯一约束重试（`CreateComment` 已有 8 次重试）。
- `comment.ValidID`：长度恰为 8 且全部来自上述字母表。
- 不保留 `c` 前缀分支；旧 ID 视为无效（注释、测试、README 与规格示例同步改为 `7k2m6qxa`）。

备选：保留 `c` 前缀便于 grep——但 ID 只在评论上下文出现，且用户指出无意义，拒绝。

### 2. 卡片分割线

- 把卡片正文行改为结构化 `cardBodyRow{text, divider}`：根消息只渲染正文行；每条回复前插入一行 `divider`，标签由 `commentCardMessageLabel` 生成：`author · YYYY-MM-DD HH:MM`（本地时间；时间零值仅 `author`）。
- `renderCardDivider` 输出 `─ <label> ─────` 填满 `inner` 宽度：`─` 与尾部横线用 `Theme.Dim`，作者与时间用 `Theme.CommentMeta`；套在已有 `commentBoxRow` 的评论背景与边框内。
- 高度计算 `commentCardRows` 复用 `commentCardBodyRows` 长度，自动包含分割线行；折叠仍 1 行；悬停/解析配色不变。
- 分割线窄宽度下用 `clipPlain` 截断标签，至少保留 1 个横线字符。

## Risks / Trade-offs

- [旧数据库中的 `c` 前缀 ID 评论在 `ValidID` 下变为无效] → 用户明确要求不兼容旧数据；新写入全部符合新格式，CLI `GetComment` 只按主键查（不校验 `ValidID`），旧行仍可查但界面排序与测试按新格式。
- [分割线占用额外行，卡片更高] → 仅在有回复时增加一行/回复，符合可读性目标。

## Migration Plan

无。不迁移旧数据。

## MODIFIED Requirements

### Requirement: MR 身份与基线元数据存储
系统 SHALL 在全局 SQLite 数据库中按仓库为每个审阅（MR）身份或范围 key 保存独立条目：MR 身份只由 `(比较模式, base 分支名, head 分支名)` 决定，仅当两端是不同分支时成立，不随 base/head 固定 commit 或分支前进而改变；其余比较（同分支含 `HEAD~n..HEAD`、base 无分支名、detached HEAD working tree）使用按解析后 commit 计算的 range key，working tree 端的键 MUST 为 `WT`。条目 MUST 包含上次加载时生效的比较基线 commit，以及该条目的审阅标记与评论。更新任一条目 MUST NOT 覆盖其他条目的数据；数据库写入失败 MUST NOT 崩溃或阻塞界面。

#### Scenario: 多个 MR 共存
- **WHEN** 用户在 `feature/x` 与 `feature/y` 两个 feature 分支分别相对于同一 base 添加评论与审阅标记
- **THEN** 数据库同时保留两个 MR 条目，各自包含评论、审阅标记与基线 commit，互不覆盖

#### Scenario: 基线 commit 随条目持久化
- **WHEN** 用户加载一个 MR 并保存评论后退出，再重新启动
- **THEN** 该 MR 条目的基线 commit 与上次加载时一致，无需提示基线前进

#### Scenario: 固定 commit 的选择不改变条目身份
- **WHEN** 用户先把 base 固定到 `origin/master` 的某个历史提交再改回分支 tip（或反之）
- **THEN** 评论与审阅标记仍属于同一 MR 条目，基线 commit 随当前解析结果更新，不产生按提交 hash 分裂的 range 条目

#### Scenario: WT 条目跨提交稳定
- **WHEN** 同一 base 与 working tree 的比较在 HEAD 新增提交后重新加载
- **THEN** 条目仍使用 `..WT` 键，不因提交创建新的 range scope 条目

## MODIFIED Requirements

### Requirement: MR 身份与基线元数据存储
系统 SHALL 在全局 SQLite 数据库中按仓库为每个审阅（MR）身份或非分支对比较的稳定 range key 保存独立条目：MR 身份只由 `(比较模式, base 分支名, head 分支名)` 决定，不随 base/head 是否固定到某个 commit 或分支是否前进而改变；同一分支内带固定 commit 的提交范围（如 `HEAD~n..HEAD` 快捷项）与非分支对比较一样使用按解析后 commit 计算的 range key。条目 MUST 包含上次加载时生效的比较基线 commit，以及该条目的审阅标记与评论。更新任一条目 MUST NOT 覆盖其他条目的数据；数据库写入失败 MUST NOT 崩溃或阻塞界面。

#### Scenario: 多个 MR 共存
- **WHEN** 用户在 `feature/x` 与 `feature/y` 两个 feature 分支分别相对于同一 base 添加评论与审阅标记
- **THEN** 数据库同时保留两个 MR 条目，各自包含评论、审阅标记与基线 commit，互不覆盖

#### Scenario: 基线 commit 随条目持久化
- **WHEN** 用户加载一个 MR 并保存评论后退出，再重新启动
- **THEN** 该 MR 条目的基线 commit 与上次加载时一致，无需提示基线前进

#### Scenario: 固定 commit 的选择不改变条目身份
- **WHEN** 用户先把 base 固定到 `origin/master` 的某个历史提交再改回分支 tip（或反之），评论与审阅标记仍属于同一 MR 条目，基线 commit 随当前解析结果更新
- **THEN** 数据库只保留一个 MR 条目，不产生按提交 hash 分裂的 range 条目

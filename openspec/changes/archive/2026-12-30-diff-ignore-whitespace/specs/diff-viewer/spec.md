# Spec Delta

## ADDED Requirements

### Requirement: diff 页 w 键切换忽略空白视图
diff 页 SHALL 接受 `w` 键切换忽略空白视图，切换后 MUST 通过既有 reload 管线重新读取变更列表与当前文件 diff（置加载态并递增代际），MUST NOT 破坏光标、搜索与折叠状态；关闭时恢复默认视图。切换视图 MUST NOT 改变任何评论的 outdated 状态或丢失审阅标记（fingerprint、marks 与 outdated 始终基于未过滤的完整变更集计算）。reload 失败 MUST 清除加载态保留旧 diff；因 scope 过期被丢弃的旧 diff 结果在文件仍属变更集时 MUST 按当前状态重发加载。开启状态下标题 MUST 显示 `[ignore-ws]` badge（关闭时不显示），idle 页脚提示 MUST 包含 `whitespace` 键位提示，键位单一来源表 MUST 新增 `diff-whitespace` 条目（`w`，diff 上下文）。模态状态（评论编辑器、搜索输入、outdated 处理模式）下 `w` MUST 作为普通输入被消费，不触发切换。

#### Scenario: 按键切换重新加载
- **WHEN** diff 页按下 `w`
- **THEN** 忽略空白状态翻转、返回重加载命令并置加载态，标题出现 `[ignore-ws]` badge；再按 `w` 恢复且 badge 消失

#### Scenario: 模态隔离
- **WHEN** 评论编辑器或搜索输入态激活时输入 `w`
- **THEN** `w` 进入编辑器文本或搜索查询，忽略空白状态不变

### Requirement: DIFFWALK_WHITESPACE 初始视图与文档同步
`DIFFWALK_WHITESPACE` SHALL 设置初始忽略空白状态，取值 `ignore`、`1`、`true`（大小写与首尾空白不敏感）启用，其余或未设置 MUST 为关闭；`OptionsFromEnv` MUST 读取该变量写入 `Options.IgnoreWhitespace`，新建模型 MUST 以此初始化。`diffwalk --help` 环境变量说明 MUST 列出 `DIFFWALK_WHITESPACE`，README 配置表 MUST 包含 `DIFFWALK_WHITESPACE` 行，README 键位块 MUST 通过键位单一来源生成并包含 `w` 忽略空白行。

#### Scenario: 环境变量解析
- **WHEN** `DIFFWALK_WHITESPACE` 分别设为 `ignore`、`1`、`TRUE`、`off` 或空
- **THEN** `OptionsFromEnv().IgnoreWhitespace` 分别为 true、true、true、false、false

#### Scenario: 文档与帮助一致
- **WHEN** 运行 `diffwalk --help` 或查看 README
- **THEN** 帮助环境变量说明含 `DIFFWALK_WHITESPACE`，README 配置表含该行，README 键位块含 `w` 忽略空白行

# Spec Delta

## MODIFIED Requirements

### Requirement: 评论三类型计数规则
评论计数 MUST 统一为三种互斥类型并满足恒等式 `total = open + resolved + outdated`：`open` 为既非 outdated 也未 resolved 的评论；`resolved` 为非 outdated 且已 resolved 的评论；`outdated` 为所有 outdated 评论（无论是否 resolved）。所有界面、导出/发送跳过统计与 outdated 模式循环 MUST 只使用这一套口径，MUST NOT 出现 `unresolved` 等与 `open` 重叠的计数词；`!N`、`K outdated` 与模式循环总数 MUST 均等于对应范围或文件的 `outdated` 总数。已解决 outdated 评论归入 `outdated` 类型，不重复计入 `resolved`。计数、outdated 判定与导出格式 MUST 由不依赖终端界面的评论领域层计算（见 `comment-domain`）。

#### Scenario: 三类型恒等
- **WHEN** 范围包含 4 条 open、1 条 active 已解决、3 条 outdated（其中 1 条已解决）
- **THEN** 各处计数统一显示 `8 comments (4 open, 1 resolved, 3 outdated)`，8 = 4 + 1 + 3；`!N`/`K outdated` 与 outdated 模式循环总数均为 3

#### Scenario: 未解决词不再出现
- **WHEN** 任一页面显示评论计数或导出/发送提示
- **THEN** 使用 `open`、`resolved`、`outdated` 三种类型词，不出现 `unresolved` 或 `active` 计数词

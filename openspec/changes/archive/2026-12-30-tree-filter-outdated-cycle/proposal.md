# Proposal: 树页评审过滤新增 outdated 档位并联动键位提示

## Why

树页 `u`/`U` 目前循环 all → unreviewed → reviewed → commented 四态，但用户处理过期评论（outdated，锚定行已变化）时停留在树页只能逐文件打开 `m` 模式，缺一个只显示“有 outdated 评论文件”的过滤档位。树页每行的状态区已有 `!N` outdated 标记，过滤档位应能直接筛出这些文件。

## What Changes

- `reviewedFilter` 新增 `filterOutdated`（`u`/`U` 循环加入该档：all → unreviewed → reviewed → commented → outdated → all；反方向相反），`label()` 返回 `outdated`。
- 树可见性 `rebuild()`/`counts()` 的 `keep`/计数逻辑识别 `filterOutdated`：仅保留 `fileCommentCounts(path).Outdated > 0` 的文件（与已加载 outdated 快照一致，0 注释/仅 open/仅 resolved 的文件隐藏）。
- 空态提示：`no outdated files` / `the tree shows only files with outdated comments` / 清除提示 `u show all files`。
- 评审状态过滤与评论变更联动：`rebuildIfCommentedFilter` 扩展为当 `revFilter` 为 commented 或 outdated 时在评论改动后重建（新增/删除/解决评论或重新锚定会改变 outdated 计数）。
- 键位单一来源表 `tree-review-filter` 的 `Long` 与 `Notes` 更新为五态（all / unreviewed / reviewed / commented / outdated），同步帮助页、`--help`、README 键位块；README 评审过滤说明补充 outdated 档位。
- `n`/`N` 无未审阅文件的提示沿用既有过滤态提示。

## Assumptions

- outdated 状态来自已加载的 `outdatedComments` 快照（与树行 `!N` 角标同一数据源），不额外触发 git 计算。
- 树过滤只影响可见行，不修改任何评审标记或评论。

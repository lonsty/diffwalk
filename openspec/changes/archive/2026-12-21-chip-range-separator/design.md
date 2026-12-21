# Design

## Decisions

- `chipSeparator()` 根据 `m.compare` 返回 `" .. "` 或 `" ... "`；`headerChips` 与 `refChipZones` 用同一函数，保证渲染与命中区间一致。
- 场景/规格中的 `base`/`head` 间距与场景名统一；`git-change-list` 默认 two-dot 场景改用中性的 `b0`/`h0` 分支名，不再出现 `source`/`target`。

## Risks

- 无行为变化除视觉分隔符与命中宽度；three-dot 的 chip 比 two-dot 宽 1 列，已有窄终端裁剪逻辑按实际宽度计算。

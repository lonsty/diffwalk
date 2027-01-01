# Design: stats --by-status

## 决策

- 状态分组直接取 `diff.FileEntry.Status.String()`（`A`/`M`/`D`/`R`/`?`，与文件树/列表显示的字母一致）；未识别的状态并入 `?`（String 为空时用 `?`）。
- 泛化 `statsDirJSON` 改为按维度键：新增 `statsRowJSON{Key, Files, Added, Deleted, LowAttention}` 供两种分组共用？为保持 `--json` 字段稳定（`dirs[].dir`），保留 `statsDirJSON` 且新增 `statsStatusJSON{Status,Files,Added,Deleted,LowAttention}`；排序函数泛化为 `sortStatsRows(rows, keyOf, key, reverse)`，`--by-dir` 传 `func(d statsDirJSON) string { return d.Dir }`，`--by-status` 用同一比较规则按 `Status` 比较（`path` 键变成状态字母升序，其余键同 `--by-dir`，tie 状态字母序）。
- `statsResult` 增加 `ByStatus bool `json:"byStatus,omitempty"`` 与 `Statuses *[]statsStatusJSON `json:"statuses,omitempty"``。
- 互斥：`--by-dir` 与 `--by-status` 互斥（退出 2 `diffwalk stats: --by-dir cannot be combined with --by-status`）；`--jsonl` 与 `--limit/--offset` 需 `--by-dir || --by-status`；`--depth` 仍只接受 `--by-dir`。
- 文本渲染：抽 `writeStatsTable(b, header, rows)` 供 `--by-dir`（`dir`）与 `--by-status`（`status`）共用列宽算法；`--jsonl` 对 `--by-status` 逐行 encode `statsStatusJSON`。
- 空变更集文本仍为 `no files\n`（不输出空表），与 `--by-dir` 一致。

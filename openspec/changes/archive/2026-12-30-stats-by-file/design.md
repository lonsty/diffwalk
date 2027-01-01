# Design

## 决策

- `cmd/diffwalk/stats.go`：
  - `statsSortKeys` 增加 `status`（仅 --by-status/--by-file 有意义，--by-dir 下报
    `--sort status only applies with --by-status or --by-file` exit 2；默认 path 不变）。
  - 互斥校验：`byDir && byStatus`、`byDir && byFile`、`byStatus && byFile` 均 exit 2。
  - `grouped := byDir || byStatus || byFile`；`--jsonl`、`--limit/--offset` 在 grouped 时有效。
  - `statsFileRowJSON{Path,Status,Added,Deleted,LowAttention}`；`statsResult` 加
    `ByFile bool json:"byFile,omitempty"` 与 `FilesRows *[]statsFileRowJSON json:"fileRows,omitempty"`。
  - `buildStatsFilesRows(files)`（构造后按 sortKey/reverse 排序再分页），排序键：path 升序、
    status 字母序、added/deleted 降序、low 先低关注。复用 `sortStatsGroupRows`：
    name=Path，rank=0；status 排序需按 status 字母，扩展 `sortStatsGroupRows` 支持
    `status` 键（用 rank 传入状态排名？简单：为 --by-file 构造 rows 时 name=status 排序?
    不对：需要稳定 tie-break by path。新增字段 `status` 于 statsGroupRow 并在 key=="status"
    时比较状态字母）。
  - 文本渲染：`renderStatsText(res, byDir, byStatus, byFile)` 追加 --by-file 表，
    列 `path status added deleted low`（path 左对齐、其余右对齐；6 列需新 writeRow 变长或
    专用 writeStatsFileTable）。
  - 过滤（--path）自动对 fileRows 生效，因为由过滤后的 files 构造。
- 测试：`cmd/diffwalk/stats_by_file_test.go`：明细行与排序（added/deleted/path/status/low）、
  reverse、分页、--json 结构、--jsonl 每行、--path 过滤、互斥与 --sort status 在 --by-dir 下报错、
  completion/usage/README。

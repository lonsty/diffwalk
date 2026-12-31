# Design

## 分组键

```go
func statsDirKeyDepth(path string, depth int) string
```

- depth <= 1 等价于原 `statsDirKey`：无 `/` → `.`，否则第一段。
- depth > 1：按 `/` 切分，取前 min(depth, len(segs)-1) 段（文件路径的段数少一时取父目录）；若切分后为空（根文件）返回 `.`；否则 `strings.Join(segs[:n], "/")`。
- `buildStatsResult(spec, files, byDir, depth)` 在 byDir 时使用 `statsDirKeyDepth`。depth 在 CLI 解析阶段已保证 >= 1，直接传入；测试可传 1。

## CLI 解析

- `statsCLI.run` 的 valueFlags 增加 `"depth"`。
- 解析：`depth := 1`；若 `pf.values["depth"]` 存在：必须是正整数（`strconv.Atoi(strings.TrimSpace(raw))`，err != nil 或 n < 1 → `diffwalk stats: --depth needs a positive integer (got %q)` 退出 2）；若 `!pf.bools["by-dir"]` → `diffwalk stats: --depth only applies with --by-dir` 退出 2（与 `--sort` 当前对非 by-dir 静默忽略不同，depth 明确限定 by-dir）。`--depth=` 空值由 parseFlags 报 `flag --depth needs a value` 退出 2。
- 解析顺序：在 sortKey 校验之后、discover 之前，input 错误先于仓库错误。

## 排序

- `statsSortKeys = []string{"path", "files", "added", "deleted", "low"}`。
- `sortStatsDirs` 增加 `case "low"`：`a.LowAttention != b.LowAttention` 时大的在前；并列走原有 `a.Dir < b.Dir`；`reverse` 翻转最终顺序（含并列）。
- completion：bash/zsh 的 `--sort` 值列表加 `low`，`--depth` 作为 value flag（`--base|--head|--depth) ;;` 不补值）；fish 的 `-a` 列表与 `__fish_prev_arg_in --sort` 同步；`--depth` 加入 flag 列表且从 flag 触发补全中排除。

## 文档

- `statsUsage` 增加 `--depth N` 与 `--sort low` 行及说明；README Stats 段更新用法、示例与说明。

# Design: cli-prune-and-list-limit

## Decisions

1. `cmd/diffwalk/mark.go`：
   - `run` switch 新增 `case "prune": return c.cmdPrune(rest)`；`markUsage` 增加 `diffwalk mark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]` 与说明段。
   - `cmdPrune(args)`：`parseFlags(args, []string{"scope","base","head","compare"}, []string{"json","dry-run"})`；拒绝位置参数与 `--scope`（与其它写命令同文案，退出 2）；`st, code := c.resolveMarkState("prune", pf)`；`stale := staleMarkPaths(st.stored, st.marked)`（返回按路径升序的切片）；若 `!dryRun && len(stale) > 0`：`store.Open(st.repo)` 后 `SaveMarks(st.spec.key, mode, kind, st.baseCommit, map[string]bool{}, stale, nil, st.fps)`（一次事务删除这些路径）；`--json` 用 `markSetResult{Action:"pruned", Scope: st.spec.key, Paths: paths, Count: len(paths), DryRun: dryRun}`；文本：空输出 `no files`，否则每行 `<path>  pruned` 或 `<path>  would be pruned`（dry-run）。
2. `cmd/diffwalk/comment.go`：
   - `cmdList` 的 value flags 增加 `limit`、`offset`；解析 `strconv.Atoi(strings.TrimSpace(...))`：`--limit` 必须 >=1，`--offset` 必须 >=0，否则 `diffwalk comment list: --limit needs a positive integer` / `--offset needs a non-negative integer` 退出 2；
   - 在 `sortCommentEntriesBy` / `reverse` 之后调用 `pageCommentEntries(items, offset, limit)`（新 helper 返回切片，越界返回空非 nil 切片）；后续 JSON/JSONL/text/count 一致使用分页后的 items；
   - `commentUsage` 的 list 行补充 `[--limit N] [--offset N]` 并在说明段描述；completion 的 `comment list` 增加 `--limit`、`--offset`。
3. completion：`mark` 子命令列表加 `prune`，`prune` flags `--dry-run --json --base --head --compare`。
4. README：`## Mark CLI` 增加 `mark prune` 命令行与项目符号说明；`## Comment CLI` 的 list 命令行与说明补充 `--limit/--offset`。
5. 测试：
   - `cmd/diffwalk/mark_prune_test.go`：prune 删除 stale（含 fingerprint 失效与离开变更集两种）、保留 valid、dry-run 不写、无 stale 输出 `no files` 且 JSON 空数组、`--scope`/多余参数/未知标志退出 2、prune 后 `list --stale` 为空、prune 后 valid 标记仍在。
   - `cmd/diffwalk/comment_list_limit_test.go`：limit/offset 对 text/json/jsonl/--count 生效、与 --sort/--reverse/过滤组合、越界空结果、非法值退出 2、默认不变。

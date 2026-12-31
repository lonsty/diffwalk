# Design

## 文件排序键

`fileSortRow` 增加 `low, reviewed, comments int`（0/1 表示布尔）。`parseFileSort(sub, raw, allowed)` 改为接收允许键集合：`mark list` 传 `markListSortKeys`（不含 comments），`comment review` 传 `fileSortKeys`（全部）。`--sort comments` 在 mark list 显式报错 `--sort comments is only supported by comment review`（退出 2）。

`sortFileRows(rows, key, reverse)` 增加分支：
- `low`: low 不同时 1 在前；
- `reviewed`: reviewed 不同时 1 在前；
- `unreviewed`: reviewed 不同时 0 在前；
- `comments`: comments 降序；
- 平手统一 path 升序，最后 reverse 翻转。

`mark list` 填 low（`f.LowAttention`）与 reviewed（`rv`）；`comment review` 填 low/reviewed/comments（`byPath[f.Path]` 总数）。

## comment list --sort replies

`cliSortKeys` 增加 `replies`；`sortCommentEntriesBy` 增加 `replies` 分支：按 `len(items[i].c.Messages)` 降序，并列回退 `commentPathLess`。

## sessions cwd 引用

`cmdSessions` 文本输出：`cwd := shortHome(s.CWD)`，若 `strings.ContainsAny(cwd, " \t")` 则 `cwd = strconv.Quote(cwd)`；JSON 不变。

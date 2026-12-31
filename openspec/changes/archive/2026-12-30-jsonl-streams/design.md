# Design: jsonl-streams

## Decisions

1. `cmd/diffwalk/mark.go`：
   - `cmdList` 的 bool flags 追加 `jsonl`；在访问仓库前拒绝 `--jsonl` 与 `--json` 同用（退出 2）。
   - 过滤/排序后的 `res.Files` 若指定 `--jsonl`，逐文件用 `json.NewEncoder` 输出紧凑 `markFileJSON`（不缩进），返回 0；不输出 `no files`。
   - `cmdListStale` / `cmdListScope` 追加 `jsonl` 布尔；分别输出 `markPathLineJSON{Path, Stale:true}` / `{Path, Stored:true}` 行；空列表输出为空。
   - 更新 `markUsage` 文本。
2. `cmd/diffwalk/comment_review.go`：
   - `cmdReview` 的 bool flags 追加 `jsonl`；`--jsonl` 与 `--json` 或 `--markdown` 互斥（退出 2）。
   - 在 `--json` 分支前新增 `--jsonl` 分支：先编码 `reviewHeaderLineJSON{Type:"header", Scope, Base, Head, Compare, Comments, Marks}`；再逐文件编码 `reviewFileLineJSON{Type:"file"; reviewFileJSON}`（嵌入结构体使字段平铺）；若 `res.Check != nil` 追加 `reviewCheckLineJSON{Type:"check"; reviewCheckJSON}`；最后返回 `checkExit()`。
   - `--out` 仍只允许配合 `--markdown`。
3. 更新 `cmd/diffwalk/comment.go` 用法文本与 `cmdReview` 注释说明 `--jsonl`。
4. `completion.go`：`comment review` 与 `mark list` 的 flag 表加入 `--jsonl`。
5. README：`## Mark CLI` 的 list 行与 `## Comment CLI` 的 `--jsonl` 说明补充 review。
6. 测试：新建 `cmd/diffwalk/jsonl_test.go` 覆盖 mark list --jsonl 字段/顺序/过滤/空匹配/stale/scope/互斥，以及 review --jsonl 的 header/file/check 行、互斥与 --check 退出码。

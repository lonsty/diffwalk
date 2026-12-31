# Design: comment-add-stdin

## Decisions

1. `cmd/diffwalk/comment.go` `cmdAdd`：
   - 解析后处理 `--stdin`：读取全部 stdin；若同时给 `--message -` 则报 `--stdin cannot be combined with --message -`（退出 2）；`--message` 可缺省。
   - 定义 `commentBatchLine struct { Path string `json:"path"`; New *int `json:"new,omitempty"`; Old *int `json:"old,omitempty"`; Message string `json:"message,omitempty"` }`；逐行 `json.Unmarshal`（跳过空行）；校验 path/new/old/message（message 缺省回退 `--message` 值，仍空则报错）。
   - 每行用 `resolveLineTarget` 求锚点；先全部解析校验（含 path 存在、行号在 diff 中），再 `db.LoadCommentsChecked` 一次检查锚点冲突（行内重复锚点也算冲突），全部通过后逐条 `db.CreateComment`；创建过程中出错则用 `db.DeleteCommentsMany(createdIDs)` 回滚并返回 1。
   - 输出：每条文本 `added <id> (<path> <loc>, open)`；`--json`：`[]cliComment` 恒为数组。
   - `parseFlags` 的 bool flags 增加 `stdin`；帮助文本更新。
2. 单条（无 `--stdin`）路径保持原样（对象 JSON 不变）。
3. completion：`comment add` 加 `--stdin`；README 与 commentUsage 更新。
4. 测试：`cmd/diffwalk/comment_batch_test.go`。

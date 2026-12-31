# Tasks

- [x] 1. store 新增 `AnchorUpdate` + `UpdateAnchors` 单事务批量更新锚点及单测。
- [x] 2. `comment move --stdin`：JSONL 解析、行级校验、scope/冲突/批内重复检测、原子写入、文本与 `--json` 输出。
- [x] 3. 更新 commentUsage、completion 与 README。
- [x] 4. 新增 `comment_move_batch_test.go` 覆盖成功/错误/冲突/互斥/空输入。
- [x] 5. 运行 gates、code review、修复发现，同步 spec（`comment-cli`）并归档交付。

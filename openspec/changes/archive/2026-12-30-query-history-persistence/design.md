# Design: 查询历史持久化

## 决策

- 新文件 `internal/ui/history_store.go`：
  - `historyPath() string` → `store.HomeDir()/history.json`（已有 `DIFFWALK_HOME` 语义，测试自动隔离）。
  - `historyFile{Version int; Histories map[string][]string}`，kind key 用稳定字符串
    （tree-filter/diff-search/picker-search/repo-filter/help-search/claude-filter/comments-filter，
    由 `textInputKind.historyKey()` 给；inputNone/inputDiffJump 返回空）。
  - `loadHistory() (map[textInputKind]*histBrowse, error)`：文件不存在 → 空 map 无错误；
    JSON 解析失败/版本不符 → 返回错误并给空 map，调用方 fallback 空历史并在树页状态栏显示
    `history: <err>` 一次 notice；每条 entry 经 push 规则截断到 histLimit 并去相邻重复，
    跳过空字符串。
  - `saveHistory(m map[textInputKind]*histBrowse) error`：只写非空 entries；
    MkdirAll(0o755) + `history.json.tmp`（0644 或保留现有权限）+ os.Rename 原子替换。
- 版本不符（version != 1）→ `errHistoryVersion`：报一次 `history: ...` notice、以空历史运行、`historyBlocked=true` 使后续提交不覆盖该文件。仓库选择器 `NewRepoPicker` 同样加载历史；`saveHistory` 以唯一临时文件（`os.CreateTemp`）rename，并保留磁盘上本进程未加载 kind 的条目（避免不同启动页/并发会话互相抹除）。
- `internal/ui/model.go` `New` 里 `m.hist, hErr = loadHistory()`，若 err 非空设
  `m.historyErr = ...` 并通过现有 `warn`/notice 机制在树页显示；已有 `comment store unavailable` 提示时不覆盖。
- `internal/ui/textinput.go`：Enter 提交 push 后调用 `m.persistHistory()`（best-effort，
  失败写入一次性 notice `history: <err>`，不丢内存历史）；同样在 `h.push` 之外
  浏览结束不写（draft 恢复不需要写）。
- 只读语义：历史文件在 `$DIFFWALK_HOME`，不触碰 SQLite；README 在 Configuration
  的 `DIFFWALK_HOME` 行后补一句 `history.json` 存储查询历史（最多 50 条/输入）。
- 测试：`history_persistence_test.go` 使用临时 DIFFWALK_HOME，覆盖恢复/截断/损坏/写入失败
  路径（把 history.json 设为目录或只读目录）。

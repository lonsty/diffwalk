# Design

## 解析

```go
// parseTimeFilter parses a --since/--until value: RFC3339, YYYY-MM-DD (UTC;
// for until a date means the end of that UTC day), a Go-ish relative duration
// (Ns/Nm/Nh/Nd/Nw understood, e.g. "24h", "7d", "1w") anchored to now, or
// "now".
func parseTimeFilter(raw string, isUntil bool, now time.Time) (time.Time, error)

type timeWindow struct {
    since time.Time
    until time.Time
    has   bool
}
```

- `--since` 空值由 `parseFlags` 已拒绝（非 `--message` 标志显式空值退出码 2）；空白值在 `validateTimeFilters` 再拒绝（与 `--text` 一致）。
- 相对时长解析：数字 + 单位，支持 `s/m/h/d/w`（`d`=24h，`w`=7*24h）；返回 `now.Add(-dur)`。
- 日期解析失败回退为 RFC3339（`time.RFC3339Nano`/`time.RFC3339`）；全部失败报错列出格式。

## 过滤

```go
func filterCommentsByTime(comments map[string]map[string]comment.Comment, since, until time.Time) map[string]map[string]comment.Comment
```
- `since.IsZero() && until.IsZero()` 直接返回原 map（零分配）。
- 保留 `c.CreatedAt` 在闭区间 `[since, until]` 内（零值时间仅在没有过滤时保留）。

## 接线

- 五个命令的命令行解析把 `since`/`until` 加入 valueFlags；校验顺序放在 `validateTextFilters` 之后：`c.validateTimeFilters(sub, pf)`（解析失败写 `diffwalk comment <sub>: --since: ...` 退出码 2），返回解析好的 since/until。
- 各命令过滤链变为 `filterCommentsByTime(filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(...))), since, until)`。
- 显式 ID 模式（resolve/reopen/delete 无 `--all`，delete `--seq`）把 `since`/`until` 加入“只能用 --all”的拒绝列表。
- `validateTimeFilters` 同时校验 since <= until？不校验——保持空结果语义简洁。

## 测试

- `parseTimeFilter` 表驱动：RFC3339、带偏移、日期（since 00:00 / until 23:59:59.999999999 UTC）、相对时长、now、非法。
- `filterCommentsByTime` 边界与零窗口。
- CLI：list/export/summary/resolve --all/delete --all 的 since/until 过滤（用 `seedComment` 后直接改写 DB 中 created_at 或构造多条），显式 ID 拒绝，空值/非法值退出码 2，since>until 空结果，--json 形状不变。

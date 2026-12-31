# Design

- 新增 `splitMarkStdinPaths(data string, null bool) ([]string, error)`：null 时按 `\x00` 切分并丢弃空段（不解析 JSON、不 trim）；否则按 `\n` 切分，`line := strings.TrimSpace(raw)`：
  - 空 → 跳过；
  - `strings.HasPrefix(line, "{")`：`decodeStrictObject` 解析到 `markStdinRow{Path string; Status/Added/Deleted/LowAttention/Reviewed/Stale/Stored json.RawMessage}`（忽略字段以 RawMessage 接受任意类型）；path trim 后空 → `line N: path is required`；错误返回 `line N: invalid JSON: %v`；
  - 否则按纯文本路径（整行 trim）。
  重复路径去重保持调用方现有逻辑。公开错误日志文本为 `line N: invalid JSON: ...` / `line N: path is required`。
- `cmdSet` 的 stdin 读取路径改为调用该函数构建 targets；错误前缀 `diffwalk mark add: ...`（既有）。
- `markUsage` 与 README 说明 JSONL 形式。

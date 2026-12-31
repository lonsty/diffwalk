# Design

- `cmdCheck` flags: value none; bool `json`, `jsonl`, `quiet`, `stdin`, `null`.
- 互斥：`json && jsonl` → 2；`quiet && (json || jsonl || null)` → 2；`null && json` → 2（jsonl + null 允许：每条 JSON 后接 NUL 替换换行，输出流更易切割；文档写明）。
- 读取 stdin：`--null` 时 `strings.Split(string(data), "\x00")`，否则按 `\n` 分割并 `TrimSpace`；忽略空项。
- 收集 `paths := append(pf.pos, stdinPaths...)`；无则 stderr `need at least one path` 退出码 2。
- 判定与输出：`--quiet` 直接按 any 返回 0/1；`--json` 数组（同前）；`--jsonl` 每项 `Encoder.Encode`（`null` 时用 `\x00` 分隔并去掉末尾换行）；文本每行同上，`--null` 时行间用 `\x00` 代替 `\n`。
- 输出错误：check 返回 2；rules/path 返回 1。

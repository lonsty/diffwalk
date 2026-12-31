# Proposal: comment add --stdin/--null 批量导入评论

## Why

`comment add` 每次只接受单个 `--path/--new|--old/--message` 锚点，评审者在一次审阅中常要写下多条评论（尤其是从日志/脚本里汇总出来的 TODO 列表），逐条敲命令开销大。成熟工具（`git apply`、`gh pr review --comment` 的批量输入、编辑器 `c` / `j` 列表）支持批量输入。本轮让 `comment add` 支持 `--stdin` 以 JSONL 一次读入多条评论（可与显式锚点混用），沿用 `--as`、`--json`、锚点冲突与只读/写入语义。

## What Changes

- `diffwalk comment add --path P (--new N | --old N) --as NAME --message TEXT --stdin [--null] [--base/--head/--compare]`：
  - `--stdin` 从标准输入读取 JSONL，每行一个对象 `{"path": "...", "new": N}` 或 `{"path": "...", "old": N}` 加可选 `"message": "..."`（缺省用 `--message` 的值；`--message` 为 `-` 时仍从 stdin 读，因此 `--stdin` 与 `--message -` 互斥退出 2；`--message` 未给时每行必须自带 `"message"`）；
  - 行内字段校验：path 必填且为变更集内文件，`new`/`old` 二选一且为正整数，message 非空；非法行以退出码 2 报错并指明行号，整批不写入（全或无：先解析并校验全部行，再按顺序逐条 `CreateComment`；任意一条锚点冲突/失败时回滚已创建的条目并退出 1，报告冲突 id 与行号）；
  - 成功时文本输出每行 `added <id> (<path> <loc>, open)`（同一格式），`--json` 输出数组（单条时仍为对象，与 `show`/`add --json` 一致？——批量时恒为数组，单条 JSONL 也为数组以便脚本稳定），退出 0；
  - 空 stdin（无有效行）退出 2；
  - 不改变无 `--stdin` 时的既有行为。
- completion 与用法/README 更新；spec delta 写入 `comment-cli`；新增 `comment_batch_test.go` 覆盖多行成功、混用显式锚点、行级错误、冲突回滚、`--message -` 互斥、`--json` 数组、空输入。

## Assumptions

- JSONL 行用 `json.Decoder` 逐行解码（容忍空行与首尾空白）；`--null` 本轮不支持（JSONL 无需 NUL 分隔，保持范围收敛）。
- 批量写入使用独立事务语义：任一条失败即回滚整批，不留下部分评论。
- 单条 JSONL 输入在 `--json` 下也输出数组（批量输出形状统一）。

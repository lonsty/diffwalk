# Design

## 决策

- 参考：`cargo`/clap 的 `tip: a similar argument exists`、`gh` 的 `unknown command ... Did you mean ...`、`kubectl` 的 `Did you mean this?`。
- 距离：Damerau-Levenshtein（允许相邻换位，`jason`→`json` 距离 1），大小写不敏感。
- 阈值：候选长度 <=4 时距离 <=1，否则 <=2；完全一致的候选不算建议，仅大小写不同的给出规范拼写。短输入（<=1 字符）不提示。
- 排序：距离升序；同距离前缀匹配优先；最后字典序，最多取 3 个。
- 建议函数纯函数、无状态，便于单测；flag 候选直接取 `parseFlagsMulti` 收到的 value/bool/multi 三张表。
- 输出格式：`unknown subcommand "lis" (did you mean "list"?)`；多个：`(did you mean "list" or "list"?)` 用 ` or `；flag：`unknown flag --jason (did you mean --json?)`。
- 顶层未知命令（例如 `diffwalk commnet`）：顶层参数是 git ref，动它会破坏“ref 位置参数”语义；不改。但 `diffwalk help commnet` 会命中 topic 建议。

## 边界

- 不改 usage 文档与 help 输出；不改 JSON 输出；不改退出码。
- 仅编辑距离建议，不做命令自动执行。

## 实现后补充

- `suggest.go`：`suggestNearest`（Damerau-Levenshtein，大小写不敏感，阈值短<=1/长<=2，同距离前缀优先，去重，上限 3）、`suggestNote`（子命令/topic）、`suggestFlagNote`（flag 前加 `--`）、`knownFlags`（parseFlagsMulti 候选并集）。
- 接入点：`parseFlagsMulti` 两处 `unknown flag`、comment/mark/bookmark/ignore/config 未知子命令、completion 未知 shell、`help` 未知 topic 与 `help <group> <sub>` 未知子命令。
- 建议格式：单个 `(did you mean "list"?)`，多个 `(did you mean --json or --jsonl?)`；无近似候选不追加，退出码与 usage 输出不变。
- code review 修正：help topic 候选只列合法顶层主题；阈值按候选长度；大小写不同的精确匹配建议规范拼写（`--JSON`→`--json`）；`--bool=value` 报 `flag --x does not take a value`（原误报 unknown flag）；`help doctor bogus` 空 try 列表不再打印；建议上限统一 2 个；completion 候选含 help；`commentSubNames` 由 `commentSubOrder` 派生。

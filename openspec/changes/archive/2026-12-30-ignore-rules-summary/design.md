# Design

## 决策

- `cmd/diffwalk/ignore.go` `cmdRules`：value flag 增加 `source`（multi 逗号切分），
  bool 增加 `count`。
  - source 校验：集合 {default, global, repo}；`--source` 为空/未知 exit 2；
    `RuleInfo.Source` 值为 `default`/`file`/`repo`，`global` 映射到 `file`。
  - 过滤 `infos = filterIgnoreRules(infos, sources)`。
  - `--count`：与 `--jsonl` 互斥 exit 2；文本 `<N> rules`（1 → `1 rule`）；
    `--json` 输出 `ignoreRulesCountResult{Total,Negated,Default,Global,Repo}`。
  - `--json` 的 `repoRules` 元数据在 --source 下保持完整（只为兼容），文档说明。
- completion：ignore rules 加 `--source`（default|global|repo 提示）与 `--count`。
- `parseFlagsMulti`：非 `author`/`text` 的多值 flag 后跟 `--` 开头的 token 时
  报 `flag --X needs a value`，不把下一个选项当成值。
- 文本输出逐条检查写入错误，写失败 exit 1（与 `--count` 一致）。
- 测试：`ignore_rules_filter_test.go` 覆盖各 source 过滤、计数、组合、互斥、
  json/jsonl、写失败与补全脚本。

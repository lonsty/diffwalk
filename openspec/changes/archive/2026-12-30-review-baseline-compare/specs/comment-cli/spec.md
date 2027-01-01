# Spec Delta

## ADDED Requirements

### Requirement: comment review 与 mark list 暴露审阅基线

`diffwalk comment review` SHALL 在 `--json` 与 `--jsonl` header 中加入 `baseline` 字段（当前 scope 已记录的审阅基线 commit 的前 8 位，未记录时省略该字段），并在文本输出 `marks` 行之后输出 `baseline: <short>`（未记录时 `baseline: (none)`）；`--markdown` 报告头部在 `- compare:` 行后输出 `- baseline: \`<short>\`` 或 `- baseline: (none)`。`diffwalk mark list --json`（常规列表）SHALL 同样加入 `baseline` 字段（未记录时省略）。文本行布局除此之外 MUST 保持不变。

#### Scenario: 有记录基线时输出短哈希
- **WHEN** 当前 scope 已记录基线 commit `0123456789ab...`，运行 `diffwalk comment review --json`
- **THEN** 输出对象含 `"baseline":"01234567"`，文本输出含 `baseline: 01234567` 行，markdown 头部含 `- baseline: \`01234567\``

#### Scenario: 无记录基线时省略
- **WHEN** 当前 scope 尚未记录基线，运行 `diffwalk comment review --json` 或 `diffwalk mark list --json`
- **THEN** JSON 中不出现 `baseline` 字段；review 文本输出 `baseline: (none)`

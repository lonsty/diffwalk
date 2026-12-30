# Spec Delta

## ADDED Requirements

### Requirement: comment summary 子命令输出范围计数汇总

`diffwalk comment summary [--json] [--scope KEY] [--base REF] [--head REF] [--compare MODE]` SHALL 在不修改数据库的前提下输出当前（或指定）评论范围的汇总：范围键、按三类型（open/resolved/outdated，与 `list --status` 相同定义）统计的总数与各类型计数，以及按路径排序的每路径计数；outdated 状态不可知（显式 `--scope` 给出而未从工作树推导）时 MUST 将 outdated 计为 0 并在文本中标注、JSON 中 `outdatedKnown` 为 false；`--json` SHALL 输出 `repo`/`scope`/`base`/`head`/`compare`/`outdatedKnown`/`counts`/`paths` 字段（`paths` 空为 `[]`，每项含 `path`/`total`/`open`/`resolved`/`outdated`）；多余位置参数或未知标志 MUST 以退出码 2 失败。

#### Scenario: 文本汇总
- **WHEN** 范围中 `a.txt` 有 1 条 open 评论、`dir/b.txt` 有 1 条 resolved 评论，用户运行 `diffwalk comment summary`
- **THEN** 输出 `scope: <key>` 与总计行（total 2、open 1、resolved 1、outdated 0），随后按路径排序列出两行计数，退出码 0

#### Scenario: JSON 汇总与未知 outdated
- **WHEN** 用户运行 `diffwalk comment summary --json` 或 `diffwalk comment summary --scope master...feature --json`
- **THEN** 前者 JSON 含 `counts` 与 `paths` 且与文本计数一致；后者 `outdatedKnown` 为 false 且 `counts.outdated` 为 0

#### Scenario: 空范围与参数错误
- **WHEN** 用户运行 `diffwalk comment summary --json`（空范围）或 `diffwalk comment summary extra`
- **THEN** 前者输出 `counts` 全 0 且 `paths` 为 `[]`，退出码 0；后者退出码 2

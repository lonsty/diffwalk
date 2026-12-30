# Spec Delta

## MODIFIED Requirements

### Requirement: comment summary 输出范围计数汇总并支持过滤

`diffwalk comment summary [--json] [--status open|resolved|outdated]... [--path PATH]... [--author NAME]... [--scope KEY] [--base REF] [--head REF] [--compare MODE]` SHALL 在不修改数据库的前提下输出当前（或指定）评论范围的汇总：范围键、按三类型（open/resolved/outdated，与 `list --status` 相同定义）统计的总数与各类型计数，以及按路径排序的每路径计数；`--status`/`--path`/`--author` MUST 与 `list` 同构地缩小计数集合（多个过滤同时满足；`--status=`/`--path=`/`--author=` 空值与非法 `--status` 以退出码 2 失败；`--status` 需 outdated 可知，显式 `--scope` 无法判定 outdated 时 MUST 以退出码 1 失败并提示去掉 `--scope` 或改用 `--base`/`--head`）；无过滤时 MUST 统计范围全部评论且输出与旧行为逐字节一致；outdated 状态不可知时 MUST 将 outdated 计为 0 并在文本中标注 `outdated unknown`、JSON 中 `outdatedKnown` 为 false；`--json` SHALL 输出 `repo`/`scope`/`base`/`head`/`compare`/`outdatedKnown`/`counts`/`paths` 字段（`paths` 空为 `[]`，每项含 `path`/`total`/`open`/`resolved`/`outdated`），`counts`/`paths` MUST 与同参数 `list` 过滤结果一致；多余位置参数或未知标志 MUST 以退出码 2 失败。

#### Scenario: 文本汇总
- **WHEN** 范围中 `a.txt` 有 1 条 open 评论、`dir/b.txt` 有 1 条 resolved 评论，用户运行 `diffwalk comment summary`
- **THEN** 输出 `scope: <key>` 与总计行（total 2、open 1、resolved 1、outdated 0），随后按路径排序列出两行计数，退出码 0

#### Scenario: JSON 汇总与未知 outdated
- **WHEN** 用户运行 `diffwalk comment summary --json` 或 `diffwalk comment summary --scope master...feature --json`
- **THEN** 前者 JSON 含 `counts` 与 `paths` 且与文本计数一致；后者 `outdatedKnown` 为 false 且 `counts.outdated` 为 0

#### Scenario: 空范围与参数错误
- **WHEN** 用户运行 `diffwalk comment summary --json`（空范围）或 `diffwalk comment summary extra`
- **THEN** 前者输出 `counts` 全 0 且 `paths` 为 `[]`，退出码 0；后者退出码 2

#### Scenario: 过滤后的汇总
- **WHEN** 用户运行 `diffwalk comment summary --author Claude --path dir --status open --json` 或 `diffwalk comment summary --status=`
- **THEN** 前者 `counts`/`paths` 只统计同时满足过滤的评论，与 `list` 同条件结果一致，退出码 0；后者退出码 2 并提示 `--status needs a value`

## ADDED Requirements

### Requirement: README 记录 bulk resolve/reopen 的 --dry-run 与 summary 过滤

README `Comment CLI` 命令行块与说明 MUST 记录 `resolve`/`reopen` 的 `--dry-run`（预览同一选择集合、文本 `would be resolved`/`would be reopened`、显式缺失 ID 退出码 1、`--json` 增加 `dryRun: true`、不修改数据库与范围 `updatedAt`、正常模式 JSON 无该字段）以及 `summary` 的 `--status`/`--path`/`--author` 过滤标志。

#### Scenario: 文档与帮助一致
- **WHEN** 用户查看 `diffwalk comment --help` 与 README `Comment CLI`
- **THEN** 两者的 resolve/reopen 行含 `[--dry-run]`，说明含 dry-run 语义；summary 行含 `--status`/`--path`/`--author`

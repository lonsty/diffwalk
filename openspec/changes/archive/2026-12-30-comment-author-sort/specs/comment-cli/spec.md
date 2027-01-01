# Spec Delta

## ADDED Requirements

### Requirement: comment list 与 summary 支持 --sort author

`diffwalk comment list --sort author` SHALL 按根消息作者名（trim 后不区分大小写升序，空白作者视为 `unknown`）排序，并列按默认 path/line/created/id 顺序，`--reverse` 翻转最终顺序，并 MUST 同时作用于文本、`--json`、`--jsonl`；`diffwalk comment summary --sort author` SHALL 按行内根作者（多作者取最小排序键，空白为 `unknown`）升序排序，并列路径升序（`--by-author` 下即按作者名），作用于文本、`--json` `paths` 与 `--jsonl`；未知 `--sort` 值 MUST 以退出码 2 失败并列出全部可用键。

#### Scenario: list 按作者排序
- **WHEN** 当前范围有 ann 与 bob 的评论（bob 多一条且含空白作者评论），用户运行 `diffwalk comment list --sort author`
- **THEN** 按作者名排序（ann、bob、unknown），并列按路径顺序；`--reverse` 完全反转；`--json`/`--jsonl` 同序

#### Scenario: summary 按作者排序
- **WHEN** 两个路径分别有 ann 与 bob 评论，用户运行 `diffwalk comment summary --sort author`
- **THEN** ann 的路径排前，`--by-author` 下按作者名排序，文本与 JSON/JSONL 同序

#### Scenario: 未知排序值
- **WHEN** 用户运行 `diffwalk comment list --sort bogus` 或 `diffwalk comment summary --sort bogus`
- **THEN** 以退出码 2 失败并列出包含 author 的可用键

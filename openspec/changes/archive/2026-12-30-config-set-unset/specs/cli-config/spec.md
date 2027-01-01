# Spec Delta

## ADDED Requirements

### Requirement: config set 与 config unset
`diffwalk config set KEY VALUE` SHALL 校验键属于 `base`/`compare`/`layout`/`theme`/`icons`/`whitespace`
且值合法（未知键或非法值退出 2 且不改文件），把该键写入配置文件（文件不存在时以默认模板为基底），
已有该键时原位替换并 MUST 保留其它行与注释；写入 MUST 原子替换。`diffwalk config unset KEY [KEY...]`
SHALL 删除这些键的赋值行，未出现的键为 no-op（退出 0），任一未知键退出 2 且不写文件。两者均支持
`--dry-run`（不写文件）与 `--json`/`--jsonl` 输出；写入的值统一规范化为小写（如 `TRUE` 写为 `true`），替换时保留该行原有的行内 `#` 注释。

#### Scenario: set 已有键保留注释
- **WHEN** 配置文件含注释行与 `compare = two-dot`，运行 `diffwalk config set compare three-dot`
- **THEN** 该行变为 `compare = three-dot`，注释与其它键保持不变，`--json` 输出 `"changed": true`

#### Scenario: 未知键拒绝
- **WHEN** 运行 `diffwalk config set bogus 1` 或 `diffwalk config unset bogus`
- **THEN** 退出码 2，配置文件不被修改

#### Scenario: unset 缺失键为 no-op
- **WHEN** 配置文件没有 `theme` 键，运行 `diffwalk config unset theme`
- **THEN** 退出码 0，`--json` 输出 `"changed": false`

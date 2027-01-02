# Spec Delta

## ADDED Requirements

### Requirement: doctor 增加 config 与 history 检查
`diffwalk doctor` SHALL 在 env 之后追加两个只读检查项：`config` 报告全局配置文件路径、
是否存在、能否解析，并以 `key=value (file|env)` 列出覆盖默认值的设定（环境变量优先，非法环境变量值
按默认处理不列出，`NO_COLOR` 报 `theme=mono (env)`；无覆盖为 `; defaults`），
损坏的配置为 warn 并附解析错误（仍列出 env 覆盖）；`history` 报告
`$DIFFWALK_HOME/history.json` 是否存在、输入类型数与条目数（只计入 UI 认识的历史
类型与非空条目），损坏的 JSON 为 fail，
不支持的版本为 warn 并说明不会被覆盖，缺失文件为 ok（`absent`）。`--json`/`--jsonl`
自动包含新检查项；doctor 仍不得创建目录或文件。

#### Scenario: 默认配置与缺失历史
- **WHEN** 未配置 config 文件且无 history.json 时运行 `diffwalk doctor --jsonl`
- **THEN** 输出含 `config` 与 `history` 两项，状态均为 `ok` 且 detail 含 `absent`

#### Scenario: 配置覆盖与历史统计
- **WHEN** 配置文件写有 `layout = unified` 且设置了 `DIFFWALK_THEME=dark`，history.json 有 2 个输入类型共 3 条
- **THEN** `config` 项的 detail 含 `layout=unified (file)` 与 `theme=dark (env)`，`history` 项含 `2 inputs, 3 entries`

#### Scenario: 损坏文件
- **WHEN** history.json 含无效 JSON 或 `version: 2`
- **THEN** 分别为 `fail` / `warn`，doctor 退出码对 fail 为 1、warn 为 0

# Spec Delta

## ADDED Requirements

### Requirement: mark add/remove --stdin 接受 JSONL 路径行

`diffwalk mark add --stdin` 与 `diffwalk mark remove --stdin` 在非 `--null` 模式下 SHALL 逐行读取标准输入：空行跳过；以 `{` 开头的行按严格 JSON 对象解析，只取字符串字段 `path`（可含 `mark list --jsonl` 的其它已知字段 `status`/`added`/`deleted`/`lowAttention`/`reviewed`/`stale`/`stored`，以任意 JSON 类型出现并忽略之，以便直接管道 `mark list` 各 `--jsonl` 形态），未知字段、重复键或大小写变体、尾随内容、非对象或空 `path` MUST 以退出码 2 失败并点名行号；其余行按纯文本路径处理（既有行为不变）。JSONL 行与纯文本行可混合出现；重复路径去重、`--dry-run` 与 `--json` 语义不变。

#### Scenario: JSONL 行批量标记
- **WHEN** 输入两行 `{"path":"a.txt"}` 与 `{"path":"b.txt"}`，用户运行 `diffwalk mark add --stdin`
- **THEN** a.txt 与 b.txt 均被标记已审阅，退出码 0

#### Scenario: 直接管道 mark list --jsonl
- **WHEN** 用户运行 `diffwalk mark list --jsonl | diffwalk mark add --stdin`
- **THEN** 范围内全部变更文件被标记已审阅（`markFileJSON` 的其它字段被忽略）

#### Scenario: JSONL 错误行与未知字段
- **WHEN** 输入含 `{"id":"a.txt"}`、`{"path":""}`、重复键或行尾多余内容的 JSONL 行
- **THEN** 以退出码 2 失败并在 stderr 点名行号，任何标记均未写入

#### Scenario: 混合与纯文本兼容
- **WHEN** 输入 `a.txt` 与 `{"path":"b.txt"}` 两行，或使用 `--null` 的 NUL 分隔路径
- **THEN** 两种格式各自按既有语义处理，路径均被标记/取消标记

# Spec Delta

## ADDED Requirements

### Requirement: mark add/remove 支持 --stdin 与 --null 读取路径

`diffwalk mark add` 与 `diffwalk mark remove` SHALL 接受 `--stdin`：从标准输入读取路径并与位置参数合并（先位置参数后 stdin，去重保序）。默认换行分隔（每条 TrimSpace，空记录忽略）；`--null` 时 NUL 分隔且路径逐字保留（不裁剪，空记录及 NUL 后的纯换行尾随记录忽略）。`--stdin` 路径优先按当前工作目录解析，若不是当前变更文件则回退按仓库根相对路径解析。`--null` 时文本输出每条记录以 NUL 终止（含 `no files`）；文本写失败 MUST 以退出码 1 报错。

#### Scenario: 换行 stdin
- **WHEN** 用户将 `a.txt\nb.txt\n` 从标准输入传给 `diffwalk mark add --stdin`
- **THEN** a.txt 与 b.txt 都被标记已读，文本逐行 `<path> reviewed`

#### Scenario: NUL stdin 逐字路径
- **WHEN** 路径 `pkg/x_test.go` 以 NUL 分隔从标准输入传给 `diffwalk mark add --stdin --null`
- **THEN** 该路径被标记已读，文本记录以 NUL 结尾

#### Scenario: 混合与去重
- **WHEN** 用户运行 `diffwalk mark add a.txt --stdin` 且标准输入为 `a.txt\nb.txt\n`
- **THEN** 选中路径去重后为 a.txt、b.txt，计数 2

#### Scenario: 子目录中流水线
- **WHEN** 在仓库子目录 `pkg/` 中把 `pkg/x_test.go\x00` 从标准输入传给 `diffwalk mark add --stdin --null`
- **THEN** 该路径按仓库根解析并成功标记，退出码 0

### Requirement: mark --stdin 的校验与错误处理

`--all` 与位置参数或 `--stdin` 互斥（退出码 2）；`--null` 只允许与 `--stdin` 同用且不能与 `--json` 同用（退出码 2）；`--stdin` 读到的路径为空（即使给了位置参数）退出码 2；读取标准输入失败退出码 2；解析后的路径仍必须是当前变更文件（否则退出码 2 点名该路径）。仓库发现与范围推导 MUST 在读取标准输入之前完成，非仓库或无效 ref 立即失败不阻塞。`--dry-run` 与 `--stdin`/`--null` 兼容且不写库。

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk mark add --all --stdin`、`diffwalk mark add --null --stdin --json`、`diffwalk mark add --null a.txt`、`diffwalk mark add a.txt --stdin`（空输入）或 `diffwalk mark add`（无任何目标）
- **THEN** 均以退出码 2 失败并写 stderr，数据库不变

#### Scenario: stdin 中的无效路径
- **WHEN** 标准输入含 `missing.txt`，用户运行 `diffwalk mark add --stdin`
- **THEN** 退出码 2 并点名 missing.txt，数据库不变

#### Scenario: 非仓库快速失败
- **WHEN** 在非 git 目录运行 `diffwalk mark add --stdin`（标准输入未关闭）
- **THEN** 立即以退出码 1 报告不在 git 工作树，不读取标准输入

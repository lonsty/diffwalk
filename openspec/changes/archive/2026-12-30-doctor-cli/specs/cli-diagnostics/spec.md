# Spec Delta

## ADDED Requirements

### Requirement: diffwalk doctor 环境体检文本输出

`diffwalk doctor [--json]` SHALL 以只读方式按固定顺序（version、git、delta、repo、ignore、store、claude、env）检查运行环境。文本模式每项一行 `<name>  <status>  <detail>`，status 取值 `ok`/`warn`/`fail`；存在 `fail` 项时退出码 1，否则 0；未知标志、位置参数退出码 2，`help`/`-h`/`--help` 打印用法退出 0。`doctor` MUST NOT 创建数据库或目录、不运行写入类 git 命令；`store` 检查存在数据库文件时 MUST 实际打开并执行 SQLite quick_check（损坏/不可读/目录占位记为 `fail`）；`ignore` 无法解析配置路径（HOME 与 XDG_CONFIG_HOME 均未设）时记为 `warn`；仓库 HEAD 为 unborn 分支时 detail 标注 `<branch> (unborn)`。

#### Scenario: 仓库内健康环境
- **WHEN** 在 git 仓库内运行 `diffwalk doctor`
- **THEN** 输出含 `git`、`repo`、`ignore`、`store`、`claude`、`env` 检查行，`git` 与 `repo` 为 `ok`，退出码 0

#### Scenario: 非仓库与缺少可选工具
- **WHEN** 在非 git 目录运行 `diffwalk doctor`（PATH 中无 delta）
- **THEN** `repo` 为 `warn` 且说明会打开仓库选择器，`delta` 为 `warn`，退出码 0

#### Scenario: 必需工具缺失失败
- **WHEN** PATH 中没有 `git` 运行 `diffwalk doctor`
- **THEN** `git` 为 `fail`，退出码 1

### Requirement: diffwalk doctor JSON 输出

`diffwalk doctor --json` MUST 输出两空格缩进对象 `{"checks":[{"name":...,"status":...,"detail":...}],"ok":bool}`，`checks` 顺序与文本输出相同，`ok` 当且仅当没有 `fail` 项；退出码与文本模式相同；`--json` 时 stdout 只输出该 JSON。

#### Scenario: JSON 字段与顺序
- **WHEN** 用户运行 `diffwalk doctor --json`
- **THEN** 输出可解析为 JSON，`checks` 依次含 version/git/delta/repo/ignore/store/claude/env，每项含 name/status/detail，`ok` 与退出码一致

#### Scenario: 只读不建库
- **WHEN** DIFFWALK_HOME 指向空目录运行 `diffwalk doctor` 与 `--json`
- **THEN** `store` 检查为 `ok` 且说明数据库尚未创建，DIFFWALK_HOME 仍为空

# ignore-config Specification

## Purpose

定义 diffwalk 的低关注文件忽略规则：内置默认规则、全局配置文件的位置与类 `.gitignore` 语法、按需生成带注释默认配置的行为，以及配置缺失或不可读时的回退与错误反馈。

## Requirements

### Requirement: 内置低关注文件规则
系统 SHALL 内置一组默认的低关注文件规则，覆盖锁文件、生成代码与测试文件等对主逻辑影响较小的文件；未配置用户规则文件时，系统 MUST 使用该内置规则判定低关注文件。系统 MUST 在变更列表数据中保留全部条目并仅标记低关注条目，由界面决定是否显示。

#### Scenario: 未配置用户规则时使用内置默认
- **WHEN** 用户未创建忽略配置文件，变更列表包含 `go.sum`、`foo.pb.go` 与 `foo_test.go`
- **THEN** 这些条目被标记为低关注文件，且仍出现在数据层返回的完整列表中

#### Scenario: 普通源文件不被标记
- **WHEN** 变更列表包含 `internal/logic/keyword.go`
- **THEN** 该条目不被标记为低关注文件

### Requirement: 全局忽略配置文件位置与格式
系统 SHALL 从全局配置文件 `$XDG_CONFIG_HOME/diffwalk/ignore` 读取用户规则；`XDG_CONFIG_HOME` 未设置或为空时 MUST 使用 `~/.config/diffwalk/ignore`。配置文件语法 MUST 与 `.gitignore` 类似：忽略空行与 `#` 开头的注释行，支持 `!` 前缀的否定规则、以 `/` 结尾的目录规则、含 `/` 的锚定路径规则、不含 `/` 时匹配任意目录层级的文件名或路径模式，以及 `*`、`?`、`**` 通配符；后出现的规则 MUST 覆盖先出现的规则。当配置文件存在时，用户规则 MUST 整体替换内置默认规则，而不是与默认规则合并。

#### Scenario: 用户规则替换默认规则
- **WHEN** 用户配置文件存在且只包含一行 `*.md`
- **THEN** `README.md` 被标记为低关注文件，而 `go.sum` 不再被标记为低关注文件

#### Scenario: 否定规则排除
- **WHEN** 配置文件包含 `*_test.go` 与 `!internal/logic/keyword_test.go`
- **THEN** 一般测试文件被标记为低关注文件，而 `internal/logic/keyword_test.go` 不被标记

#### Scenario: 目录规则与锚定路径
- **WHEN** 配置文件包含 `vendor/` 与 `/generated.go`
- **THEN** `a/vendor/x.go` 与 `b/vendor/y.go` 被标记，而 `pkg/generated.go` 不被标记

#### Scenario: 文件不存在时回退默认
- **WHEN** 忽略配置文件不存在
- **THEN** 系统使用内置默认规则，且不提示错误

### Requirement: 按需生成默认配置文件
系统 SHALL 提供显式操作（文件树页 `i` 键，需二次确认）将带注释的内置默认规则写入全局忽略配置文件，供用户二次修改；该操作 MUST NOT 覆盖已存在的配置文件，且在配置文件不存在时 MUST NOT 在启动或首次运行时自动创建。首次按 `i` MUST 不写入文件，状态栏显示确认提示（`write default ignore config? i confirm · any other key cancel`），再次按 `i` 才执行写入；按其他任意键 MUST 取消并提示 `ignore generation cancelled`，取消键被消费、不再触发普通键位。写入成功或检测到文件已存在时，界面 MUST 给出可见提示；写入失败（如目录不可创建或无权限）MUST 展示错误信息而不是崩溃。

#### Scenario: 用户主动生成配置
- **WHEN** 忽略配置文件不存在，用户连续按两次 `i`
- **THEN** 第一次按 `i` 仅显示确认提示且不创建文件；第二次按 `i` 后系统创建父目录并写入包含默认规则与注释的配置文件，界面提示已写入及文件路径

#### Scenario: 取消生成配置
- **WHEN** 用户按 `i` 进入确认态后按其他任意键（如 `j` 或 `Esc`）
- **THEN** 忽略配置文件不被创建或修改，状态栏提示取消，取消键被消费（不触发该键的普通动作）

#### Scenario: 已有配置文件不覆盖
- **WHEN** 忽略配置文件已存在，用户连续按两次 `i`
- **THEN** 系统保留原文件内容，并提示文件已存在及其路径

#### Scenario: 配置文件不可读时的行为
- **WHEN** 忽略配置文件存在但无法读取（如权限不足）
- **THEN** 系统报告配置读取错误并在界面上可见提示，同时继续可用（回退到内置默认规则）

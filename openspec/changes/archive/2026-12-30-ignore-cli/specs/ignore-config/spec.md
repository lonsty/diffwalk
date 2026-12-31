# Spec Delta

## ADDED Requirements

### Requirement: diffwalk ignore check 判定路径低关注状态

`diffwalk ignore check PATH... [--json]` SHALL 接受一个或多个路径（相对当前目录或仓库根，或仓库内绝对路径），归一化为仓库相对路径后用当前生效的忽略规则判定：文本模式每行输出 `<path>  low-attention  line N: <pattern>`（命中否定规则时为 `<path>  not low-attention  line N: <pattern>`）或 `<path>  normal`；`--json` MUST 输出数组，每项字段 `path`/`lowAttention`/`matched`/`source`，命中时附 `line` 与 `pattern`；退出码 MUST 为 0 表示至少一个路径是低关注文件、1 表示没有；路径落在仓库外（含经符号链接工作目录进入仓库时应正确解析而非误报）、忽略配置不可读或为目录、缺少路径或未知标志 MUST 以退出码 2 失败并说明；命令 MUST NOT 修改任何文件或数据库。

#### Scenario: 默认规则命中
- **WHEN** 仓库未配置 ignore 文件，用户运行 `diffwalk ignore check go.sum internal/a.go`
- **THEN** 第一行显示 `go.sum  low-attention  line N: go.sum`，第二行显示 `internal/a.go  normal`，退出码 0

#### Scenario: 否定规则与 JSON
- **WHEN** 用户配置 `*_test.go` 与 `!pkg/keep_test.go`，运行 `diffwalk ignore check --json pkg/keep_test.go`
- **THEN** JSON 数组项 lowAttention 为 false、matched 为 true、pattern 为 `!pkg/keep_test.go`，退出码 1

#### Scenario: 错误路径与参数
- **WHEN** 用户运行 `diffwalk ignore check ../outside.txt` 或不提供路径
- **THEN** 均以退出码 2 失败并在标准错误说明

### Requirement: diffwalk ignore rules/path/init 管理配置

`diffwalk ignore rules [--json]` MUST 列出当前生效的规则（用户配置文件存在时为文件规则、否则为内置默认），文本每行 `<line>: <pattern>`，`--json` 输出 `source`/`path`/`exists`/`rules`（规则含 `line`/`pattern`/`negate`/`dirOnly`/`anchored`）；`diffwalk ignore path [--json]` MUST 输出全局配置路径与是否存在（JSON `path`/`exists`/`source`）；配置路径为目录或 stat 遇到非 NotExist 错误 MUST 报告错误并以退出码 1 失败；`diffwalk ignore init` MUST 把带注释默认规则写入全局配置，已存在时 MUST NOT 覆盖并以退出码 1 失败点名路径，成功时输出写入路径与退出码 0；三个命令的未知标志或多余参数 MUST 以退出码 2 失败；rules/path 只读。

#### Scenario: 列出规则与来源
- **WHEN** 未配置 ignore 文件，用户运行 `diffwalk ignore rules --json`
- **THEN** `source` 为 `default`、`exists` 为 false，`rules` 含 `*.sum`/`go.sum`/`*_test.go` 等内置规则与对应行号

#### Scenario: 初始化配置不覆盖
- **WHEN** 配置不存在时用户运行 `diffwalk ignore init` 两次
- **THEN** 第一次创建文件（内容为默认注释规则）并打印路径，退出码 0；第二次以退出码 1 失败并提示已存在，文件内容不变

#### Scenario: path 输出
- **WHEN** 用户运行 `diffwalk ignore path --json`
- **THEN** 输出含 `path`（`$XDG_CONFIG_HOME/diffwalk/ignore` 或 `~/.config/diffwalk/ignore`）、`exists` 与 `source` 的对象，退出码 0

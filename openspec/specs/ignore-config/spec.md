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
系统 SHALL 提供显式操作（文件树页 `I` 键，需二次确认）将带注释的内置默认规则写入全局忽略配置文件，供用户二次修改；该操作 MUST NOT 覆盖已存在的配置文件，且在配置文件不存在时 MUST NOT 在启动或首次运行时自动创建。首次按 `I` MUST 不写入文件，状态栏显示确认提示（`write default ignore config? I confirm · any other key cancel`），再次按 `I` 才执行写入；按其他任意键 MUST 取消并提示 `ignore generation cancelled`，取消键被消费、不再触发普通键位。写入成功或检测到文件已存在时，界面 MUST 给出可见提示；写入失败（如目录不可创建或无权限）MUST 展示错误信息而不是崩溃。

#### Scenario: 用户主动生成配置
- **WHEN** 忽略配置文件不存在，用户连续按两次 `I`
- **THEN** 第一次按 `I` 仅显示确认提示且不创建文件；第二次按 `I` 后系统创建父目录并写入包含默认规则与注释的配置文件，界面提示已写入及文件路径

#### Scenario: 取消生成配置
- **WHEN** 用户按 `I` 进入确认态后按其他任意键（如 `j` 或 `Esc`）
- **THEN** 忽略配置文件不被创建或修改，状态栏提示取消，取消键被消费（不触发该键的普通动作）

#### Scenario: 已有配置文件不覆盖
- **WHEN** 忽略配置文件已存在，用户连续按两次 `I`
- **THEN** 系统保留原文件内容，并提示文件已存在及其路径

#### Scenario: 配置文件不可读时的行为
- **WHEN** 忽略配置文件存在但无法读取（如权限不足）
- **THEN** 系统报告配置读取错误并在界面上可见提示，同时继续可用（回退到内置默认规则）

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

### Requirement: diffwalk ignore check 支持标准输入、--quiet 与 --jsonl

`diffwalk ignore check` SHALL 额外接受布尔标志 `--stdin`（从标准输入逐行读取路径，`--null` 时以 NUL 分隔且路径按原样保留不裁剪空白；空项忽略；换行模式去除首尾空白并跳过空行）、`--quiet`（不输出任何内容，仅以退出码 0/1/2 表示有命中/无命中/错误）、`--jsonl`（每个路径一行 JSON 对象，字段与 `--json` 数组元素一致）与 `--null`（同时作用于 `--stdin` 输入分隔与文本/`--jsonl` 输出记录终止符，用 NUL 代替换行；与 `--json` 互斥）；位置参数与 `--stdin` 可以同时给出并按“位置参数在前、标准输入在后”的顺序判定，两者都未提供 MUST 以退出码 2 失败；`--quiet` 与 `--json`/`--jsonl`/`--null`、`--json` 与 `--jsonl`/`--null` MUST 互斥并以退出码 2 失败；其余判定规则、退出码与只读约束与不带这些标志时一致。

#### Scenario: 从标准输入读取路径
- **WHEN** 用户运行 `printf 'go.sum\n\ninternal/a.go\n' | diffwalk ignore check --stdin`
- **THEN** 输出两行（空行被忽略）：go.sum 为 low-attention，internal/a.go 为 normal，退出码 0

#### Scenario: NUL 分隔与 quiet
- **WHEN** 用户运行 `printf 'go.sum\0internal/a.go\0' | diffwalk ignore check --stdin --null --quiet`
- **THEN** 无任何输出，退出码 0；仅含 internal/a.go 时退出码 1

#### Scenario: JSONL 与互斥错误
- **WHEN** 用户运行 `diffwalk ignore check --jsonl go.sum` 或 `diffwalk ignore check --quiet --json go.sum`
- **THEN** 前者输出一行含 path/lowAttention/matched/source 的 JSON 对象；后者以退出码 2 失败说明互斥

#### Scenario: 缺少路径
- **WHEN** 用户运行 `diffwalk ignore check --stdin` 且标准输入为空且无位置参数
- **THEN** 以退出码 2 失败并提示需要路径

### Requirement: 仓库级 .diffwalkignore 分层规则

系统 SHALL 在仓库根目录存在可读的 `.diffwalkignore` 时，把其中的规则追加在基础规则（全局配置文件存在时为全局规则，否则内置默认）之后，按"后匹配覆盖先匹配"生效，因此本地规则可用 `!pattern` 取消全局或默认规则；本地文件不存在时 MUST 不追加任何规则且不报错。本地文件存在但不可读或为目录时 MUST 报告错误并继续使用基础规则。规则来源 MUST 以 `default`/`file`/`repo` 区分。TUI、`mark`、`comment review`、`stats`、`--debug-diff`、`doctor` 与 `ignore` 子命令 MUST 使用同一分层结果；`ignore init` 仍只写全局配置文件。

#### Scenario: 仓库规则追加并覆盖默认
- **WHEN** 仓库根目录存在 `.diffwalkignore` 内容为 `!go.sum` 与 `*.md`，运行 `diffwalk ignore check go.sum README.md`
- **THEN** `go.sum` 为 not low-attention（来源 repo），`README.md` 为 low-attention（来源 repo）

#### Scenario: 本地文件不可读
- **WHEN** `.diffwalkignore` 是目录或权限不可读，运行 `diffwalk ignore check go.sum`
- **THEN** 以退出码 2 失败并说明错误，内置默认规则仍生效

#### Scenario: 变更列表生效
- **WHEN** 仓库 `.diffwalkignore` 含 `*.md`，变更集含 `notes.md`
- **THEN** `diffwalk mark list` 与 `diffwalk stats` 把 `notes.md` 视为 low-attention

### Requirement: ignore rules/path 报告仓库本地配置

`diffwalk ignore rules [--json]` 与 `diffwalk ignore path [--json]` 在仓库内 MUST 额外报告仓库本地配置文件：JSON 增加 `repoPath`（有仓库时）、`repoExists`，`rules` 的 `rules` 数组包含本地规则（每项 `source` 为 `repo`）且增加 `repoRules`（有本地文件时或以空数组）；文本模式追加 `repo: <path>` 与 `repo exists: yes|no` 行。非仓库目录下运行 MUST 保持原输出（不出现 repo 字段）；`ignore check` 的 `source` 字段 MUST 为决定规则的来源（`default`/`file`/`repo`）。

#### Scenario: rules 列出本地规则
- **WHEN** 仓库 `.diffwalkignore` 含 `*.md`，运行 `diffwalk ignore rules --json`
- **THEN** 输出含 `repoPath`、`repoExists:true`、`repoRules`（含 pattern `*.md`、source `repo`），`rules` 中也含该规则

#### Scenario: check 来源为 repo
- **WHEN** 仓库 `.diffwalkignore` 含 `*.md`，运行 `diffwalk ignore check --json notes.md`
- **THEN** 项 `lowAttention` 为 true、`source` 为 `repo`

### Requirement: diffwalk ignore init --repo 仓库级忽略模板

`diffwalk ignore init --repo` SHALL 在当前仓库根目录创建 `.diffwalkignore` 注释模板（只含注释与示例规则，不复制全局默认规则），模板说明本地规则追加在全局/内置默认规则之后、`!pattern` 可覆盖以及 `.gitignore` 风格语法，且模板本身解析后不含生效规则；成功后输出 `wrote <path>` 并以退出码 0 结束。目标文件已存在时 MUST NOT 覆盖，以退出码 1 失败并点名路径；不在仓库内运行时 MUST 以退出码 2 失败；未知标志或多余参数 MUST 以退出码 2 失败；无 `--repo` 的 `diffwalk ignore init` 仍只写全局配置。`internal/diff` SHALL 提供 `LoadIgnoreLayers(globalPath, repoDir)` 分层加载（全局层、本地层、合并后的有效规则）供 `ignore rules` 单次读取两层规则并据此报告 `repo exists`，`ignore rules` 输出与错误语义（含 `repo ignore config <path> is a directory` 措辞）保持不变；全局或本地配置不可读/为目录时继续报告错误；写入失败时 MUST NOT 留下半写文件阻塞重试。

#### Scenario: 仓库初始化与不覆盖
- **WHEN** 仓库内尚无 `.diffwalkignore`，用户运行 `diffwalk ignore init --repo` 两次
- **THEN** 第一次在仓库根创建 `.diffwalkignore` 并输出 `wrote <path>`、退出 0；第二次退出 1 提示已存在，文件内容不变

#### Scenario: 非仓库与参数错误
- **WHEN** 在仓库外运行 `diffwalk ignore init --repo`，或运行 `diffwalk ignore init --repo extra` / `--bogus`
- **THEN** 以退出码 2 失败并输出 usage/错误信息

#### Scenario: rules 单次分层读取
- **WHEN** 仓库根存在 `.diffwalkignore` 含 `*.md`（或仅注释的空本地文件），运行 `diffwalk ignore rules --json`
- **THEN** 输出仍含 `repoPath`/`repoExists:true`/`repoRules`（pattern `*.md`、source `repo`），`rules` 含合并后的默认与本地规则，退出 0

### Requirement: ignore rules 与 ignore path 支持 --jsonl

`diffwalk ignore rules --jsonl` SHALL 每行输出一个有效规则对象（字段同 `--json` 的 `rules` 元素：`line/pattern/negate/dirOnly/anchored/source`），顺序与 `rules` 相同；无规则时输出为空。`diffwalk ignore path --jsonl` SHALL 输出一行与 `--json` 对象逐字段一致的 `ignorePathResult`。两者 `--jsonl` 与 `--json` 互斥，同时使用 MUST 以退出码 2 失败；既有错误（配置为目录等）仍退出 1。

#### Scenario: rules 与 path 逐行输出
- **WHEN** 存在有效规则，用户运行 `diffwalk ignore rules --jsonl` 与 `diffwalk ignore path --jsonl`
- **THEN** `rules --jsonl` 每行一个规则对象且与 `--json` `rules` 数组一致；`path --jsonl` 输出一行且与 `--json` 对象一致

#### Scenario: jsonl 与 json 互斥
- **WHEN** 用户运行 `diffwalk ignore rules --json --jsonl` 或 `diffwalk ignore path --json --jsonl`
- **THEN** 均以退出码 2 失败并说明互斥

### Requirement: ignore rules --source 与 --count
`diffwalk ignore rules --source SOURCE`（可重复，取值 `default`/`global`/`repo`）SHALL 只输出
该来源的规则（文本、`--json` 的 `rules` 与 `--jsonl`；`--json` 的 `source`/`path`/`repoPath`/
`repoRules` 元数据保持完整），未知来源、缺失值（含后跟另一选项如 `--source --count`）MUST 以退出码 2 失败。`--count` SHALL 只输出计数：文本
`<N> rules`（1 条为 `1 rule`），`--json` 输出 `{total,negated,default,global,repo}`（组合
`--source` 时为过滤后计数）；`--count` 与 `--jsonl` 互斥（exit 2）。

#### Scenario: 按来源过滤
- **WHEN** 全局配置与 `.diffwalkignore` 都存在，运行 `diffwalk ignore rules --source repo --jsonl`
- **THEN** 每行都是 `"source":"repo"` 的规则

#### Scenario: 计数
- **WHEN** 运行 `diffwalk ignore rules --count --json`
- **THEN** 输出 `total`/`negated`/`default`/`global`/`repo` 且 `total` 等于各来源之和

#### Scenario: 缺失或未知来源
- **WHEN** 运行 `diffwalk ignore rules --source`、`diffwalk ignore rules --source --count` 或 `diffwalk ignore rules --source bogus`
- **THEN** 退出码 2，stderr 提示 `--source needs a value` 或 `unknown --source`

#### Scenario: 文本输出写错误
- **WHEN** `diffwalk ignore rules` 的 stdout 写入失败
- **THEN** 返回退出码 1 并在 stderr 报告错误（与 `--count` 一致）

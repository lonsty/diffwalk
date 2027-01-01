# cli-config Specification

## Purpose

全局配置文件（`$XDG_CONFIG_HOME/diffwalk/config`）的格式与优先级、TUI/CLI 读取规则、`diffwalk config` 子命令与 doctor 报告。

## Requirements

### Requirement: 全局配置文件格式与优先级

diffwalk SHALL 支持全局配置文件 `$XDG_CONFIG_HOME/diffwalk/config`（缺省 `~/.config/diffwalk/config`），每行 `key = value`，`#` 开头为注释、空行忽略；支持键 `base`、`compare`（two-dot/three-dot）、`layout`（auto/unified/split）、`theme`（auto/dark/light）、`icons`（0/1/true/false）、`whitespace`（ignore/1/true/false/off/0）。优先级 MUST 为命令行参数 > 非空环境变量 > 配置文件 > 内置默认；`NO_COLOR` 仍优先于 theme。文件不存在 MUST 表示无配置（不报错）；未知键、缺少 `=`、非法取值或不可读文件 MUST 返回带行号或路径的错误并不应用该文件。

#### Scenario: 配置文件设置默认值
- **WHEN** 配置文件写有 `layout = unified` 与 `compare = three-dot`，未设置 DIFFWALK_LAYOUT/DIFFWALK_COMPARE，用户启动 TUI
- **THEN** TUI 以 unified 布局与 three-dot 模式启动

#### Scenario: 环境变量覆盖配置文件
- **WHEN** 配置文件写有 `layout = unified`，同时设置 `DIFFWALK_LAYOUT=split`
- **THEN** 生效布局为 split

#### Scenario: 非法配置报错
- **WHEN** 配置文件含 `compare = bogus` 或未知键 `foo = bar`
- **THEN** 返回带行号的解析错误，且配置项不生效

### Requirement: TUI 与 CLI 读取配置文件

TUI（OptionsFromEnv）与读取 base/compare/whitespace 的 CLI 路径（comment/mark/stats/--debug-diff 的 scope 推导）MUST 在环境变量未设置时采用配置文件的值；配置文件解析或读取失败时，TUI MUST 把错误保存在 Options.ConfigErr 并在树页状态栏显示 `config: <err>`（不阻断界面），CLI MUST 以退出码 1 输出错误信息。DIFFWALK_HOME 不受配置文件影响。

#### Scenario: 树页显示配置错误
- **WHEN** 配置文件含非法行，用户启动 TUI
- **THEN** 树页状态栏显示 `config: ` 前缀的错误，其他设置使用默认值

#### Scenario: CLI 采用配置 compare
- **WHEN** 配置文件写有 `compare = three-dot`，运行 `diffwalk stats`（未设 DIFFWALK_COMPARE）
- **THEN** 输出 compare 为 three-dot 且 scope 对应三点点范围

### Requirement: diffwalk config 子命令

`diffwalk config` SHALL 提供 `path`、`show`、`init` 三个子命令：`path` 输出全局配置路径并说明是否存在（不可解析时退出 1；`--json` 输出 `{path,exists}`，`--jsonl` 输出单行）；`show` 输出 base/compare/layout/theme/icons/whitespace 六项生效值及来源（env/config/default），`icons`/`whitespace` 归一为 on/off（`--json` 输出 `{path,exists,settings:{key:{value,source}}}`）；`init` 写入带注释的默认模板，不覆盖已有文件（已存在退出 1）。`--jsonl` 与 `--json` 互斥退出 2，未知子命令/标志退出 2；三个子命令只读（init 除外）且不创建数据库。

#### Scenario: config show 来源标注
- **WHEN** 配置文件写有 `layout = unified` 且设置 `DIFFWALK_THEME=dark`，运行 `diffwalk config show`
- **THEN** layout 行为 `unified` 来源 config，theme 行为 `dark` 来源 env，其余为 default

#### Scenario: config init 不覆盖
- **WHEN** 配置文件已存在时运行 `diffwalk config init`
- **THEN** 退出码 1，原文件内容不变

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

# Design: 配置文件与 config CLI

## 决策

- 新包 `internal/config`：`Path()`（XDG_CONFIG_HOME/diffwalk/config，回退 ~/.config/diffwalk/config，均不可解析返回 ""）、`Load() (Config, error)`、`LoadFile(path)`、`Template()`、`WriteDefault(path)`。`Config` 字段均为字符串（Base/Compare/Layout/Theme/Icons/Whitespace），解析时逐行校验：`key = value`，未知键、缺少 `=`、非法取值（compare 非 two-dot/three-dot、layout 非 auto/unified/split、theme 非 auto/dark/light、icons 非 0/1/true/false、whitespace 非 ignore/1/true/false/off/0）返回带行号的错误；文件不存在返回零值与 nil；不可读文件返回错误。
- 优先级由调用方实现：`envOr(envVar, configValue)` 环境变量非空优先。UI：`OptionsFromEnv` 读取配置文件（错误写入 `Options.ConfigErr`），新增 `Options.Base`（DIFFWALK_BASE 或 config.base），其余键用 env 覆盖 config 后走既有解析（theme/compare/layout/whitespace/icons）。`IgnoreWhitespaceFromEnv` 改为 env 优先、config.whitespace 回退。main.go 与 repo_picker 用 `opts.Base`。debug-diff 与 deriveScope/deriveStatsScope 读取 config（错误返回）。
- config CLI 放 `cmd/diffwalk/config_cli.go`，风格同 ignore CLI：`path` 输出路径（`--json` 含 exists；`unresolvable` 时退出 1），`show` 输出 6 行 `key : value (source)`（source ∈ env/config/default；icons 归一为 on/off，whitespace 为 on/off），`init` 写模板且不覆盖（已存在退出 1）。`--json`/`--jsonl` 互斥规则同其他命令。
- doctor 在 `checkEnv` 中读取 config：合法存在时 detail 追加 `; config: <path>`；解析/读取失败时 status=warn、detail 以 `config invalid: <err>` 开头；无文件保持原输出（既有测试不变）。
- 测试：`internal/config/config_test.go`（解析/校验/路径/模板/写入）、`cmd/diffwalk/config_cli_test.go`（path/show/init、优先级、非法配置、JSON/JSONL、completion 含 config）、`internal/ui/options_config_test.go`（OptionsFromEnv 读 config 与 env 覆盖、ConfigErr、树页状态栏 `config:`）；更新 doctor 测试新增 config 用例。

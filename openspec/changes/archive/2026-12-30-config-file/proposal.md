# Proposal: 配置文件（$XDG_CONFIG_HOME/diffwalk/config）与 config CLI

## 背景

目前所有设置（base、compare、layout、theme、icons、whitespace）只能通过环境变量配置（README 明确写着 "All configuration is by environment variable"）。成熟工具（delta、git、gh）都支持持久化配置文件，并把环境变量作为临时覆盖；用户在 shell 里导出多个 DIFFWALK_* 才能固定常用偏好并不顺手。

## 目标

- 新增全局配置文件 `$XDG_CONFIG_HOME/diffwalk/config`（缺省 `~/.config/diffwalk/config`），格式为简单 `key = value` 行，# 开头为注释，空行忽略；支持的键：`base`、`compare`、`layout`、`theme`、`icons`、`whitespace`。
- 优先级：命令行参数 > 环境变量（非空）> 配置文件 > 内置默认。NO_COLOR 仍优先于 theme。
- 配置文件读取/解析错误严格报告：TUI 在树页状态栏显示 `config: <err>`（与 ignore config 一致），CLI 在需要 scope/选项时以错误退出（退出码 1），`diffwalk config` 命令直接报告。
- 新增 `diffwalk config` 子命令：`path`（路径与是否存在，--json/--jsonl）、`show`（六项生效值与来源 env/config/default，--json/--jsonl）、`init`（写入带注释的默认模板，不覆盖已有文件）。
- TUI/CLI 的 base、compare、layout、theme、icons、whitespace 读取统一走配置文件+环境变量解析（OptionsFromEnv 读写 Options.Base/ConfigErr；deriveScope 等 CLI 路径同样读取）。
- doctor 的 env 检查在存在配置文件时附带路径，配置非法时记为 warn 并给出错误。
- README 配置小节改写（文件+环境变量优先级、格式示例）、新增 Config CLI 小节；main.go usage 与 shell completion 加入 config；新增 spec 能力 cli-config。

## 非目标

- 不改 DIFFWALK_HOME（数据目录仍为环境变量）、不改 ignore 规则文件格式与位置。
- 不支持 JSON/TOML 嵌套或自定义键位映射。

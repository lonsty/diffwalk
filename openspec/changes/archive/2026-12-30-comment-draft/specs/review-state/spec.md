# Spec Delta

## MODIFIED Requirements

### Requirement: diffwalk mark list 列出范围变更的审阅状态

`diffwalk mark list [--json] [--reviewed|--unreviewed] [--low-attention] [--stale] [--scope KEY] [--base REF] [--head REF] [--compare MODE]` SHALL 从工作树推导当前范围（与 TUI 相同的 compare 模式、base 自动检测与忽略规则），列出该范围全部变更文件及审阅状态。文本每行 `<reviewed|unreviewed>  <status>  <path>  +A -D`（低关注文件行尾附 `  low`）；`--reviewed` 只列已标记、`--unreviewed` 只列未标记（两者互斥，退出码 2）、`--low-attention` 只列低关注文件；空结果文本 `no files` 退出码 0；命令 MUST 只读打开存储：MUST NOT 创建数据目录或数据库文件、MUST NOT 写入（数据库不存在时视为无标记）。

#### Scenario: 列出全部与过滤
- **WHEN** 当前范围有两个变更文件且只标记了 a.txt，用户运行 `diffwalk mark list` 与 `--reviewed`
- **THEN** 前者列出两行（a.txt reviewed、b.txt unreviewed），后者只列出 a.txt，退出码 0

#### Scenario: 空结果
- **WHEN** 范围没有变更时运行 `diffwalk mark list`
- **THEN** 文本输出 `no files`，退出码 0

## ADDED Requirements

### Requirement: diffwalk mark list 列出失效标记

`diffwalk mark list --stale` MUST 只列出当前范围存储中已失效的标记（fingerprint 不匹配或路径已不在当前变更列表）：文本每行 `<path>  stale`（按路径升序），空结果 `no files`；`--json` 输出 `{scope,base,head,compare,total,stale:true,paths}`，`total` 为路径数；`--stale` 与 `--reviewed`/`--unreviewed`/`--low-attention`/`--scope` 互斥（退出码 2）。

#### Scenario: --stale 列出失效标记
- **WHEN** a.txt 被标记已读后内容被修改（或改回基线使 a.txt 离开变更列表），用户运行 `diffwalk mark list --stale` 与 `--json`
- **THEN** 文本输出 `a.txt  stale`，JSON 中 `stale: true`、`paths` 含 `a.txt`、`total` 等于路径数，退出码 0

### Requirement: diffwalk mark list 列出显式范围标记

`diffwalk mark list --scope KEY` MUST 只读列出该范围已存的标记路径（不做变更文件推导与 fingerprint 校验）：文本每行 `<path>  stored`（按路径升序），空结果 `no files`；`--json` 输出 `{scope,stored:true,total,paths}`；`--scope` 与 `--reviewed`/`--unreviewed`/`--low-attention`/`--base`/`--head`/`--compare` 互斥（退出码 2），数据库不存在时输出空结果（`no files` 或 `paths: []`，退出码 0）且不创建数据库；`mark add/remove/clear` 仍以退出码 2 拒绝 `--scope`。

#### Scenario: --scope 列出存储标记
- **WHEN** 用户先对当前范围运行 `diffwalk mark add --all`，再运行 `diffwalk mark list --scope <该范围 key>`
- **THEN** 文本每行 `<path>  stored`，JSON 中 `stored: true` 且 `paths` 含已存标记路径，退出码 0

#### Scenario: --stale 与 --scope 互斥
- **WHEN** 用户运行 `diffwalk mark list --stale --scope x` 或 `diffwalk mark list --scope x --reviewed`
- **THEN** 以退出码 2 失败并写 stderr

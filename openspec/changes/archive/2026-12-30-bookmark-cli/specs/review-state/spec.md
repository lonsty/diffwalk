# Spec Delta

## ADDED Requirements

### Requirement: diffwalk bookmark list 列出书签
`diffwalk bookmark list [--json|--jsonl] [--scope KEY] [--path PATTERN]... [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]` SHALL 列出派生范围（或显式 `--scope`）的 diff 页书签。默认按 `path`（path/line/anchor）排序，`--sort line` 按 line/path/anchor，`--reverse` 反转；`--path` 为可重复 gitignore 风格 glob 并集。文本行 `<path>:<line>  new N|old M`，无书签输出 `no bookmarks`；`--json` 输出 `scope/base/head/compare/bookmarks`，`--jsonl` 每行一个 `{path,old,new,line,anchorKey}`；`list` MUST 只读且不创建数据库。

#### Scenario: list 文本与 JSON
- **WHEN** 当前范围在 `a.txt` new 2 与 `b.txt` old 3 有书签，运行 `diffwalk bookmark list` 与 `--json`
- **THEN** 文本按 path 输出两行 `<path>:<line>  new 2` / `old 3`，JSON 的 `bookmarks` 含两项且 `scope/base/head/compare` 齐全

#### Scenario: 显式 scope
- **WHEN** 运行 `diffwalk bookmark list --scope KEY --json`
- **THEN** 只读输出该 scope 书签，JSON 带 `stored:true` 且无 base/head/compare

### Requirement: diffwalk bookmark 增删与清空
`diffwalk bookmark add|remove` SHALL 以 `PATH:LINE` 或 `--path PATH (--new N | --old M)` 增删当前派生范围的一个书签，幂等（已存在/不存在时 `changed=false`），文本输出 `bookmarked`/`unbookmarked <path>:<line>`（已处于目标状态时输出 `already bookmarked|unbookmarked`），`--json` 输出 `{action,scope,path,old,new,anchorKey,changed}`；目标必须位于派生变更集且是该文件对应侧 diff 的 anchor（否则退出 1）。`clear [--dry-run] [--json]` 清空范围全部书签并输出 `{action,scope,paths,count}`。`--dry-run` MUST 只预览不写；只读与 dry-run MUST NOT 创建数据库。

#### Scenario: add/remove 幂等与 dry-run
- **WHEN** 运行 `diffwalk bookmark add a.txt:2 --json` 两次，再运行 `remove a.txt:2 --dry-run`
- **THEN** 第一次 `changed=true`，第二次 `changed=false`（文本 `already bookmarked`）；dry-run 输出 `changed=true` 但书签仍在

#### Scenario: anchor 校验
- **WHEN** 运行 `diffwalk bookmark add other.txt:1` 或 `diffwalk bookmark add --path a.txt --old 99`
- **THEN** 退出 1 并说明路径不在变更集或行不在该文件 diff 中，不写入书签

#### Scenario: clear 输出
- **WHEN** 范围有两个书签时运行 `diffwalk bookmark clear --json`
- **THEN** 输出 `{action:"cleared",scope,count:2}`，随后 `list` 输出 `no bookmarks`

### Requirement: diffwalk bookmark 参数与退出码
`bookmark` 的 `--scope` 仅 `list` 接受，`add`/`remove`/`clear` MUST 拒绝并退出 2；`list --scope` 与 `--base`/`--head`/`--compare` 互斥（退出 2）；用法错误退出 2，仓库或范围错误退出 1；`help`/`-h`/`--help` MUST 打印 usage 并以 0 结束；未知子命令退出 2。

#### Scenario: 写命令拒绝 --scope
- **WHEN** 运行 `diffwalk bookmark add --scope KEY a.txt:2` 或 `diffwalk bookmark clear --scope KEY`
- **THEN** 退出 2 并说明仅 list 支持 `--scope`

#### Scenario: help 与错误
- **WHEN** 运行 `diffwalk bookmark help` 或 `diffwalk bookmark bogus`
- **THEN** 前者 stdout 含 `usage:` 且退出 0，后者退出 2

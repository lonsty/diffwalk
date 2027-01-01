# Design

## 决策

- `cmd/diffwalk/comment.go` `parseFlagsMulti`：所有调用方均含 bool flag 表，在
  `parseFlagsMulti` 入口为 boolFlags 追加 `"help"`（去重）并识别 `-h` 与 `--help`：
  单横线 `-h` 当前走位置参数分支，改为在 `a == "-h"` 时置 `p.bools["help"]=true`。
  `cases`：`a == "--help"` 已被 `--` 前缀解析为 bool（若调用方 boolFlags 含 help）或
  未知 flag；统一在解析前处理 `-h`/`--help` → 设置 `bools["help"]`。
- 各子命令在 `parseFlags*` 成功后首行：`if pf.bools["help"] { fmt.Fprint(c.stdout, <group>Usage); return 0 }`。
  涉及：comment 的 cmdList/cmdExport/cmdSessions/cmdSend/cmdScopes/cmdSummary/cmdReview/
  cmdShow/cmdReply/cmdEdit/cmdAdd/cmdMove/cmdResolve/cmdDelete；ignore 的
  cmdCheck/cmdRules/cmdPath/cmdInit；mark 的 cmdList/cmdSet/cmdClear/cmdPrune；
  config 的 cmdPath/cmdShow/cmdInit/cmdSet/cmdUnset（config 解析器是否共用 parseFlags？
  如为独立 parseFlags 则同样处理）；stats 已有（`pf.bools["help"]` 在 parseFlags 后）。
  注意 `--help` 只输出该组 usage（如 `commentUsage`），不细化到子命令专属段落。
- `hasHelpFlag(args)`：扫描 `--` 之前的参数，遇 `-h`/`--help` 返回 true。`parseFlagsMulti`
  入口先调用它，命中即置 `bools["help"]=true` 并直接返回（不清洗其它 flag、不报缺失值或
  未知 flag 错误）；`--` 之后不识别。各调用方在解析后检查该 bool 输出组 usage。
- `cmdSet`(mark add/remove) 在 `extractMarkPaths` 之前同样用 `hasHelpFlag`，使
  `--path --help` 走帮助而不是 `--path needs a value`。
- 测试：`cmd/diffwalk/subcommand_help_test.go` 遍历「组+子命令」列表调用 `--help`/`-h`，
  断言 exit 0、stdout 含该组 usage 首行（如 `diffwalk comment list`）、stderr 为空，
  且不被仓库缺失影响（在非 git 目录运行仍 exit 0）。

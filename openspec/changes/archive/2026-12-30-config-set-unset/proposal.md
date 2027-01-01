# Proposal: config set / unset 子命令

## 背景

`diffwalk config` 目前只有 `path`/`show`/`init`；用户修改某项设置只能手动编辑
`~/.config/diffwalk/config`。成熟 CLI（git config、npm config set）提供
`set`/`unset` 来脚本化读写配置，同时保留注释与其它键。

## 目标

- 新增 `diffwalk config set KEY VALUE`：校验 key（base/compare/layout/theme/
  icons/whitespace）与 value（复用 config 包的 `validateValue` 规则）；文件不存在
  时先以 `config.Template` 为基底再写入该键；已有该键则原位替换，保留其它行与注释；
  写入原子替换（临时文件 + rename，0644）。支持 `--dry-run`（打印
  `would set <key> = <value>` 且不写文件）与 `--json`/`--jsonl`（`{key,value,
  changed,dryRun?}`）。
- 新增 `diffwalk config unset KEY [KEY...]`：删除指定键的赋值行，保留注释；键不存在
  时 changed=false 且退出 0；任一键未知退出 2 且不写文件；支持 `--dry-run` 与
  `--json`/`--jsonl`（`{keys,removed,changed,dryRun?}`）。
- README Configuration / Config CLI、`configUsage`、shell completion（config 子命令
  与键值提示）同步；新增 `cmd/diffwalk/config_set_cli_test.go`。

## 非目标

- 不改配置文件语法、键名与 `config show` 输出；不改 TUI 读取方式。

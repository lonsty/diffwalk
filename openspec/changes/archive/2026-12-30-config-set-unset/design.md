# Design: config set / unset

## 决策

- `cmd/diffwalk/config_cli.go` 增加 `set`/`unset` 分支与 usage。
- set：
  - key 必须在 `config.Keys` 中，否则 exit 2。
  - value 校验用 `config.Validate(key, value)`（导出现有 validateValue 的封装，
    返回归一化值：所有值写回小写（布尔词如 TRUE→true，compare/layout/theme 小写，base 原样））。`base` 为空视为非法。
  - 编辑文件：读现有文本（不存在用 `config.Template`），逐行扫描：去掉行首空白后若
    以 `key` 开头且 `=` 两侧切出的键等于目标 key，则替换为 `key = value`（保留行首
    无缩进规范化）；否则原样保留。没有匹配行则在末尾追加 `key = value\n`（确保前一行
    以换行结尾）。
  - changed=false 当替换/追加后的文本与原文一致（dry-run 也报告 changed 表示会变）。
  - 原子写：`os.MkdirAll(dir)` + `os.CreateTemp(dir, ".config.tmp-*")` + Write +
    chmod 0644 + rename；失败删临时文件。
- unset：多键；未知键 exit 2 不写；删除所有匹配行；其余内容不变；无匹配则
  changed=false 且文件不存在时不创建文件。
- `--json`/`--jsonl` 输出结构：set `{path,key,value,changed,dryRun?}`；unset
  `{path,keys,removed,changed,dryRun?}`。
- 测试 `config_set_cli_test.go`：set 新键（文件不存在走模板）、改已有键保留注释与
  其它键、布尔归一化、dry-run 不写、json、未知键/非法值 exit 2 不改文件、unset
  单键/多键/不存在 no-op/未知键、completion 包含 set/unset。

# Design

## 决策

- `cmd/diffwalk/doctor.go` `collect()` 在 `checkEnv` 之后追加 `checkConfig()` 与
  `checkHistory()`，固定顺序变为 version, git, delta, repo, ignore, store, claude,
  env, config, history：
  - `checkConfig()`: `config.Path()` 为空 → warn `cannot resolve the config path`；
    文件不存在 → ok `absent (<path>); defaults|overrides: ...`；存在但
    `config.LoadFile(path)` 报错 → warn `config invalid: <err>` 并附 env 覆盖；
    成功 → ok `config: <path>` 并列出有效覆盖（复用 `config show` 的 `resolveSetting`：
    env 优先、非法 env 值忽略、`NO_COLOR` 令 theme 为 `mono (env)`、无覆盖为
    `; defaults`）。env 检查保持不变。
  - `checkHistory()`: 路径 `store.HomeDir()/history.json`；不存在 →
    ok `absent (<path>)`；存在则按 ui history 文件格式直接解析
    `{version int, histories map[string][]string}`：JSON 解析失败 → fail
    `<path>: <err>`；version != 1 → warn `unsupported history version <N> (not
    overwritten): <path>`；否则 ok `<path> (<K> inputs, <N> entries)`。
- status 取值沿用 "ok"/"warn"/"fail"（doctorCheck 现有常量）。
- 测试 helper 与 doctor_test.go 一致（`runDoctor`）；测试内用 t.Setenv 隔离 HOME、
  XDG_CONFIG_HOME、DIFFWALK_HOME 与 DIFFWALK_* 覆盖项。
- spec：`cli-diagnostics` 新增 doctor 检查项要求（config/history，缺省 ok、损坏
  fail/warn、历史版本不兼容 warn）。README Doctor 段更新。

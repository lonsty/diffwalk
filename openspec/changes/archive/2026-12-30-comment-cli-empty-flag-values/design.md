# Design

- `parseFlagsMulti` 目前 value 分支：
  ```go
  p.values[key] = val   // --key=val
  ...
  p.values[name] = args[i+1]
  ```
  在 `parseFlagsMulti` 末尾（或设置时）对 `values`（排除 `message`）检查 `strings.TrimSpace(v) == ""` 返回 `fmt.Errorf("flag --%s needs a value", k)`。注意确定性的报错顺序：按输入顺序检查更直观——在赋值处直接检查（`--key=` 的 val 与独立参数值），错误信息包含 `flag --NAME needs a value`。`--message` 跳过：让 cmdReply/cmdEdit 的空判断给出专用文案（`reply message is empty` / `comment message is empty`），保持既有测试断言。
- 检查位置：`--key=val` 分支赋值前；`isValue[name]` 分支取 `args[i+1]` 后赋值前。这样错误按参数出现顺序报出，且无须额外遍历 map。
- `commentUsage` 增补：`Explicitly empty flag values (e.g. --scope=) are usage errors (exit code 2).`；README 的 `Compute`/CLI 段落说明同样一句。
- 测试：已有 `--scope=` 用例？（检查 `TestCommentCLI*` 是否依赖空值当作未提供的旧行为——`--scope ""` 在测试里若调用 `show`/`list --scope ""` 需检查；grep 确认后更新）。

## Review 修正

- 说明：显式 ID `resolve`/`reopen` 带 `--scope=` 时，解析层的空值错误先于 `only applies with --all` 组合检查（两者都退出码 2，空值提示更具体）；不改变解析层统一拒绝空值的原则。
- 测试：对主要用例断言精确的 `flag --<name> needs a value` 文案（而非泛泛 `needs a value`），并补充独立参数形式 `--message ""` / `--message "  "` 保持命令专用空消息错误。

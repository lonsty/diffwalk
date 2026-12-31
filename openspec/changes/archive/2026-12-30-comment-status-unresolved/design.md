# Design

- `cliStatusTypes(raw []string)`：case 增加 `unresolved`；返回展开后的集合：遇到 `unresolved` 追加 `open`、`outdated`（去重）；错误信息改为 `unknown --status %q (use open, resolved, outdated or unresolved)`。因为所有调用方都把返回值构建为 `filterSet[st]=true`，展开后 `commentStatusType(...)` 的三态判定无需改动。
- `exportSelection(filter)` 直接用 filter map，展开后自然匹配 open/outdated。
- `cmdSend` 中的 status 校验：找到现有校验循环（`if st != "open"` 风格）——展开后 unresolved 会先被展开为 open/outdated，导致校验看到 outdated 而拒绝（正确行为，但文案显示 outdated 可能困惑）；因此在 `cmdSend` 里对原始 `pf.multi["status"]` 做 pre-check：若含 `unresolved`，输出既有 `--status unresolved is not supported: only open comments can be sent`（复用循环文案）。
- 所有 `--status needs a value (use open, resolved or outdated)` 文案统一为 `(use open, resolved, outdated or unresolved)`。
- completion：`--status(open|resolved|outdated)` → `--status(open|resolved|outdated|unresolved)` 全部替换。

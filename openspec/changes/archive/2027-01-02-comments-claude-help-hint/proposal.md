# Proposal

## Why

TUI 里 `?` 是全局帮助键（任何页面按 `?` 都会打开 keymap 覆盖层），但 footer 提示只在树页、diff 页、仓库选择页显示 `? help`，评论总览页（comments）与 Claude 会话页（claude sessions）完全不提示 `?`：用户到了这两个页面就看不到帮助入口，只有熟悉 keymap 才知道能按 `?`。三页已有 `tree-help`/`repo-help`/`diff-help` 行（`Usage: false`，不进 `--help` 键表），两个缺提示的页面应保持一致。

## What Changes

- keymap 新增 `comments-help` 与 `claude-help`（Keys `?`，HintKey `?`，Short `help`，Long `show the keymap`，Usage false），与 `tree-help`/`repo-help`/`diff-help` 同形。
- `comments` 页 footer Hint 末尾加入 `hint("comments-help")`（放在 `comments-cancel` 之前，与树页把 help 放在末尾），`claude sessions` 页 footer Hint 末尾加入 `hint("claude-help")`（放在 `claude-cancel` 之前）。
- 更新 `hint_builder_test.go` 两个页面的期望 hint 组、补 `? help` 存在断言；README 底部 key 表 / hint 说明如有枚举页 footer 则同步（自动生成的 README 键表不含 hint 列表，不涉及）。
- 更新 `terminal-ui` spec：记录评论总览页与 Claude 会话页 footer 也提供 `? help`。

## Impact

只增加两个页面的 footer 末尾 `? help` 提示；`?` 键行为、帮助覆盖层、`--help` 键表（Usage false 不进）、其它页面 hint 不变。

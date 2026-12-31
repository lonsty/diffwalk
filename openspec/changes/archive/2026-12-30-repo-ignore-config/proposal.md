# Proposal: 仓库级忽略规则文件 .diffwalkignore

## Why

低关注文件规则目前只有全局配置 `$XDG_CONFIG_HOME/diffwalk/ignore`（或内置默认），是"每个用户一套"的；但一个仓库的生成文件/锁文件约定属于仓库本身（类似 `.gitattributes`、`rustfmt.toml`、`.editorconfig`），应该随仓库提交、团队共享。成熟工具（git 的 `.gitignore` + 全局 excludes、editorconfig、prettier 的 `.prettierignore`）都提供"仓库内配置叠加在全局/默认之上"的层级。本轮新增仓库根目录下的 `.diffwalkignore`，其规则追加在全局（或默认）规则之后，按"后匹配覆盖先匹配"对仓库生效。

## What Changes

- 规则分层：基础规则仍为全局配置文件（存在则整体替换内置默认，否则内置默认）；若仓库根目录存在可读的 `.diffwalkignore`，把它的规则**追加**在基础规则之后（同一仓库路径匹配时后出现的本地规则胜出，因此可用 `!pattern` 取消全局/默认规则）。本地文件缺失表示不追加；本地文件存在但不可读或是目录时报错（与全局配置不可读的语义一致）。
- `internal/diff` 新增 `RepoIgnoreName = ".diffwalkignore"`、`RepoIgnorePath(repoDir)`、`ParseIgnoreRulesWithSource(text, source)`、`LoadEffectiveIgnoreRules(globalPath, repoDir) (*IgnoreRules, error)` 与 `(*IgnoreRules).Merge(other)`；规则携带 `source`（`default`/`file`/`repo`），`IgnoreRuleInfo` 与 `IgnoreMatch` 增加 `source` 字段。
- 所有读取规则的位置统一改用 `LoadEffectiveIgnoreRules(global, repoDir)`：TUI（仓库选择器下无 repo 时仅全局/默认）、TUI 生成默认配置后的重载、`ignore check/rules`、`mark`/`comment review`/`stats` 的变更列表、`--debug-diff`、`doctor`。
- `diffwalk ignore check` 的决定规则来源（`source` 字段/文本）可以是 `repo`；`ignore rules`/`ignore path` 在仓库内额外报告本地文件路径与是否存在（JSON `repoPath`/`repoExists`/`repoRules`，文本追加 `repo:` 行）；`ignore init` 仍只写全局文件。
- `doctor` 的 `ignore` 检查同时验证仓库内 `.diffwalkignore`：不可读/目录记为 `fail`，存在且可读 detail 同时列出全局与本地路径。
- `--debug-diff --json` 的 `ignore` 对象增加 `repoPath`/`repoExists`（`omitempty`/有值时）。
- README 低关注文件与 Ignore CLI 小节、用法文本更新；spec delta 写入 `ignore-config`；新增/更新测试覆盖分层覆盖、否定覆盖、不可读本地文件、rules/path 报告、mark/stats/debug/doctor 生效、TUI 加载。

## Assumptions

- `.diffwalkignore` 只读仓库根目录一层，不做子目录嵌套规则（保持可预测）。
- 本地文件行号使用本地文件自身的行号，来源通过 `source: repo` 区分。
- 本地文件存在时不做"替换默认"而是叠加，这是本轮设计核心；全局文件仍按原语义替换默认。

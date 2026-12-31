# Design: repo-ignore-config

## Decisions

1. `internal/diff/ignore.go`：
   - 常量 `RepoIgnoreName = ".diffwalkignore"`；`RepoIgnorePath(repoDir string) string`（repoDir 为空返回 ""）。
   - `ignoreRule` 增加 `source string`；`IgnoreRuleInfo`/`IgnoreMatch` 增加 `Source string `json:"source,omitempty"``。
   - `ParseIgnoreRules(text)` 行为不变（规则 source 为空串）；新增 `ParseIgnoreRulesWithSource(text, source)`。`DefaultIgnoreRules()` 用 source `"default"` 解析；`LoadIgnoreRules(path)` 文件存在时用 source `"file"` 解析（不存在仍返回默认规则+nil；不可读返回默认+err）。
   - `(*IgnoreRules) Merge(other *IgnoreRules) *IgnoreRules`：返回新集合，先 r 的规则后 other 的规则（保留各自行号与 source；nil 安全）。
   - `LoadEffectiveIgnoreRules(globalPath, repoDir string) (*IgnoreRules, error)`：加载全局（或默认），再尝试仓库本地文件（存在则 `ParseIgnoreRulesWithSource(text, "repo")` 并合并；stat 非 NotExist 或读取失败返回合并后的部分并返回错误，errors.Join 合并全局与本地错误）。本地不存在不报错。
2. `cmd/diffwalk/ignore.go`：
   - `activeIgnoreSource()` 保留（全局）；新增 `repoIgnoreSource(repo *git.Repository) (ignoreSource, error)`（path=RepoIgnorePath(repo.Dir), source=repo|missing）。
   - `cmdCheck`：先 discover repo，再取全局 source 与本地 source，调用 `LoadEffectiveIgnoreRules(src.Path, repo.Dir)`；item.Source 优先取 `m.Source`（非空），否则 src.Source。
   - `cmdRules` / `cmdPath`：尝试 discover repo（失败则忽略，非仓库仍可用）；JSON 增加 `repoPath`（omitempty）/`repoExists`/`repoRules`（omitempty）；`rules` 的 rules 数组包含本地规则（带 source "repo"），文本在有仓库时追加 `repo: <path>` 与 `repo exists: yes|no`；`path` 同样追加 repo 行。
   - `ignore init` 不变。
3. 其他调用方：`cmd/diffwalk/mark.go changedFilesForSpec`、`cmd/diffwalk/stats.go statsChangedFiles`、`cmd/diffwalk/main.go` runDebugDiff、`cmd/diffwalk/doctor.go checkIgnore`（collect 保留 checkRepo 的 repo 传给它）、`internal/ui/model.go loadIgnore` 改用 `LoadEffectiveIgnoreRules(global, repoDir)`（repo 为 nil 时 repoDir=""）。
4. `debugIgnoreJSON` 增加 `RepoPath string `json:"repoPath,omitempty"``、`RepoExists bool `json:"repoExists,omitempty"``。
5. `doctor checkIgnore(repo *git.Repository)`：全局检查同前；若 repo!=nil 且本地文件存在：stat/读取错误 → `fail`；成功 → detail 追加 `; repo: <path>`。
6. 文档：README `## Low-attention files` 与 `## Ignore CLI`；`ignoreUsage`、`main.go` usageTail 低关注说明。
7. 测试：`internal/diff/ignore_test.go`（Merge 顺序/否定覆盖/行号与 source、LoadEffective 缺失/存在/不可读）；`cmd/diffwalk/ignore_test.go`（check 命中 repo 规则 source=repo、否定覆盖默认、rules/path 报告 repo 字段、不可读本地文件报错、mark/stats/debug 使用本地规则、doctor fail/ok）；`internal/ui/ignore_ui_test.go`（TUI 加载仓库本地规则并覆盖默认）。

# Design

## 分层加载 API

```go
type IgnoreLayers struct {
    Global *IgnoreRules // global file rules, or built-in defaults when missing
    Repo   *IgnoreRules // local .diffwalkignore rules, nil when missing
    Effective *IgnoreRules // Global followed by Repo (Merge)
}
func LoadIgnoreLayers(globalPath, repoDir string) (IgnoreLayers, error)
```

- 全局层：`LoadIgnoreRules(globalPath)`；错误仍与默认规则一起返回（与现状一致）。
- 本地层：仅当 `RepoIgnorePath(repoDir)` 非空；stat 非 NotExist/目录/读失败分别与全局错误 `errors.Join` 返回；成功解析用 `ParseIgnoreRulesWithSource(text, "repo")` 并置 `Repo`，错误时 `Repo` 为 nil。
- `Effective` 始终由 `Global.Merge(Repo)`（Repo 为 nil 时即 Global 副本）构成，即使有错误也返回可用基础规则，调用方自行决定是否忽略错误（`check` 报错退出 2；`rules` 报错退出 1）。
- `LoadEffectiveIgnoreRules` 保留签名，内部调用 `LoadIgnoreLayers` 返回 `layers.Effective, err`，行为与原实现一致。

## 仓库模板与写入

- `RepoIgnoreTemplate()` 返回注释模板：标题 `# diffwalk repository ignore rules (.diffwalkignore)`，说明本地规则追加在全局/内置默认之后、`!pattern` 可覆盖、`/` 结尾匹配目录、语法同 .gitignore，以及示例（`# Example:` 注释掉的规则不加任何实际规则）。模板必须能被 `ParseIgnoreRules` 解析且规则数为 0（除非用户取消注释示例——示例保持注释）。
- `WriteRepoIgnoreFile(repoDir string) error`：`repoDir == ""` 返回错误；路径 `RepoIgnorePath(repoDir)`；`os.OpenFile(..., O_WRONLY|O_CREATE|O_EXCL, 0o644)`；已存在 wrap `os.ErrExist`（含路径）；写/关闭错误传播；不创建父目录（仓库根已存在）。
- CLI `ignore init --repo`：discover repo（复用 `discoverFromDir(c.dir)`），失败 `diffwalk ignore init: <err>` 退出 2；成功后 `wrote <repoPath>` 退出 0；已存在 `diffwalk ignore init: ignore repo config already exists: <path>` 退出 1；未知/多余参数退出 2。

## rules 单次读取

`cmdRules` 收集 `src, srcErr := activeIgnoreSource()` 与 `repoDir`；调用 `diff.LoadIgnoreLayers(src.Path, repoDir)`；若 `repoDir != ""`，`repoPath` 来自 `diff.RepoIgnorePath(repoDir)`，`repoExists` 来自 layers（通过文件存在性检测：`repoIgnoreSourceDir` 仅做 stat，可保留用于报告路径/存在性，或直接从 layers 与 os.Stat 推导；不重复读取文件内容）。为保持错误语义（目录/不可读不能当成不存在），`LoadIgnoreLayers` 已包含 stat 错误，`cmdRules` 只需判定错误文本；报告 `RepoExists` 的规则：本地层存在且无错误时为 true；用 `repoIgnoreSourceDir` 的 stat 结果（不读文件）即可，保持现有行为。
`infos := layers.Effective.Rules()`；`repoRules := layers.Repo.Rules()`（nil 时为空数组或省略 `repoRules`：现有 `omitempty` 在无本地文件时省略，保持）；JSON/text 字段不变。

## 兼容性与风险

- 合并后的 `rules` 顺序不变（全局/默认后接本地规则），规则行号与来源保持原样。
- 现有测试 `TestIgnoreRulesPathReportRepoFile` 检查 `repoRules` 仅在本地文件存在时出现；保持 `omitempty`。
- 不改变 `check`/TUI/`mark`/`stats`/`doctor` 的规则语义，仅内部走同一层 API。

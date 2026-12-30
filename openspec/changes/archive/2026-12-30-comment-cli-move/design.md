# Design

## 复用 `add` 的行解析

把 `cmdAdd` 中「路径在变更集 + FileDiff + parseUnifiedDiffAnchors + 定位行 + blob」抽成：

```go
type lineTarget struct {
    old, new int
    quote    string
    blob     string
}

func (c *commentCLI) resolveLineTarget(sub string, repo *git.Repository, spec scopeSpec, path string, hasNew bool, lineNum int) (lineTarget, bool)
func (c *commentCLI) anchorToken(sub string, pf parsedFlags) (path string, hasNew bool, lineNum int, ok bool)
func (c *commentCLI) rejectExplicitScope(sub string, pf parsedFlags) bool
func anchorConflict(spec scopeSpec, existing map[string]map[string]comment.Comment, path string, old, new int, exclude ...string) (id string, outdated, resolved bool, loc string, conflict bool)
func (c *commentCLI) reportAnchorConflict(sub, action, id string, outdated, resolved bool, loc string)
```

`resolveLineTarget` 失败时自己写 stderr（带调用方 sub 前缀），返回 false。行匹配与 UI raw diff 语义一致：上下文行 old+new、新增行仅 new、删除行仅 old（修改行的 `-` 与 `+` 分别按删除/新增）；hunk 头计数界定 hunk 边界，`diff.suppressBlankEmpty` 的空行按上下文行前进双计数。

## move 规则

- 参数：`parseFlags(args, []string{"path", "new", "old", "as", "scope", "base", "head", "compare"}, []string{"json"})`；位置参数恰好 1 个 id（`len(pf.pos) != 1` → 2）。
- 校验顺序与 add 一致：位置参数、scope 拒绝（先于 openRepoDB）、`--path`、`--new`/`--old` 互斥与正整数、`requireActor`。
- `db.GetComment(id)` 不存在 → `failLookup` exit 1。
- 若评论 path 与 `--path` 不同，move 会把评论移到新文件（TUI `UpdateAnchor(id, path, ...)` 支持换 path）；目标锚点冲突检查使用新 path。
- 评论必须属于推导出的当前 scope（`CommentScope(id) == spec.key`），否则 exit 1（move 后评论留在当前范围）；
- 冲突检查：`LoadCommentsChecked(spec.key)`；排除自身 id 后同 path 同 `AnchorKey` 的其它评论存在 → exit 1 点名；outdated 且 resolved 的冲突评论提示删除（而非解决）。
- `db.UpdateAnchor(id, path, old, new, quote, blob)` → err → exit 1。
- 输出：`moved <id> (<path> <location>)`（`comment.LocationShort`）；`--json` `toCLIComment(updated, spec.key, false, false)`。
- resolved 评论允许 move（解决状态保留）。

## 测试

`TestCommentCLIMove`：
- 对已有评论 move 到另一行：id、消息、resolved 保留，quote/blob 更新为新行，outdated=false，show 验证。
- move 到 occupied 目标锚点 → code 1 且数据库未变。
- 缺失 id → code 1；缺 path/new/old、同时 new/old、`--scope`、缺 `--as`、位置参数错误 → 2/1。
- `--old` 删除行锚点；`--json` 输出同 show 对象。

# Design

## runDebugDiff 重构

把现有计算抽出成结构体 `debugInfo`，文本与 JSON 两条渲染路径共用同一份数据，避免两套逻辑漂移：

```go
type debugFile struct {
	Path         string `json:"path"`
	OldPath      string `json:"oldPath,omitempty"`
	Status       string `json:"status"`
	Added        int    `json:"added"`
	Deleted      int    `json:"deleted"`
	LowAttention bool   `json:"lowAttention"`
}
type debugRef struct {
	Label string `json:"label"`
	Rev   string `json:"rev"`
}
type debugScopeInfo struct {
	Key  string `json:"key"`
	Kind string `json:"kind"`
}
type debugStoreInfo struct {
	Path      string `json:"path"`
	Available bool   `json:"available"`
	Error     string `json:"error,omitempty"`
}
type debugFileCounts struct {
	Path     string `json:"path"`
	Total    int    `json:"total"`
	Open     int    `json:"open"`
	Resolved int    `json:"resolved"`
	Outdated int    `json:"outdated"`
}
type debugCommentsInfo struct {
	Total    int               `json:"total"`
	Open     int               `json:"open"`
	Resolved int               `json:"resolved"`
	Outdated int               `json:"outdated"`
	Files    []debugFileCounts `json:"files"`
	Error    string            `json:"error,omitempty"`
}
type debugInfo struct {
	RepoRoot  *string           `json:"repoRoot"`
	Repos     []debugRepoInfo   `json:"repos,omitempty"`
	Compare   string            `json:"compare,omitempty"`
	MergeBase string            `json:"mergeBase,omitempty"`
	Base      debugRef          `json:"base"`
	Head      debugRef          `json:"head"`
	GitDiff   []string          `json:"gitDiff,omitempty"`
	Ignore    debugIgnoreInfo   `json:"ignore"`
	Files     []debugFile       `json:"files"`
	Scope     debugScopeInfo    `json:"scope"`
	Store     *debugStoreInfo   `json:"store,omitempty"`
	Comments  *debugCommentsInfo `json:"comments,omitempty"`
}
```

- flags：在 runDebugDiff 中对 args 扫描 `--json`（默认 false），其余传入 `parseCompareFlag`。`--json` 出现在位置参数中（如 ref 名就是 --json）不合理，按开关处理。
- 仓库外分支：json 输出 `{repoRoot:null, repos:[...]}` 并 return 0；getwd 失败照旧 stderr+1。
- 文本输出保持现有每一行完全一致；JSON 时只输出编码结果，错误（未知 compare 等）仍走 stderr 与非 0。
- 评论计数逻辑复用现有 `writeDebugScopeSummary` 的推导代码，抽取 `collectDebugComments(repo, mode, scopeBase, scopeHead, files, comments)` 返回 counts；文本渲染函数与 JSON 共用。
- 失败场景：评论读取失败时 `comments: {error: "..."}`（其余计数为 0、files 为 `[]`）；store 打开失败时 `store.available=false,error=...` 且 comments 省略；scope 不可用时 `scope.key=""` 且 comments 省略。
- 保持现有行为：store 打开失败文本仍 exit 0。

## 测试

`main_test.go`：
- `TestDebugDiffJSONRepoOutput`：解析 JSON 断言 repoRoot/compare/base.label/head.label/files 内容（a.txt M、docs/new.md R oldPath、yarn.lock lowAttention=true）/scope.kind/scope.key/store.available/comments.total=0/files=[]。
- `TestDebugDiffJSONWithComments`：种子评论后断言 comments 计数与 files 分文件计数，与文本模式同一断言值；outdated 场景。
- `TestDebugDiffJSONStoreUnavailable`：store.available=false、error 非空、comments 省略，exit 0。
- `TestDebugDiffJSONOutsideRepo`：repoRoot 为 null、repos 含扫描结果。
- `TestDebugDiffJSONDoesNotChangeTextMode`：带/不带 --json 的文本输出与原先完全一致（直接比较无 --json 输出含关键行）。

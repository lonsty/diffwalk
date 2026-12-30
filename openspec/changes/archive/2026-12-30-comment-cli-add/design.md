# Design

## 子命令与参数

`commentCLI.run` 新增 `case "add": return c.cmdAdd(rest)`。

`cmdAdd` 使用 `parseFlags(args, []string{"path", "new", "old", "as", "message", "scope", "base", "head", "compare"}, []string{"json"})`。

校验顺序：
1. 解析标志错误 → 2。
2. 位置参数 `len(pf.pos) > 0` → `unexpected argument %q` → 2。
3. `--path` 必填（空值已由 parseFlags 拒绝）：`--path is required` → 2。
4. `--new` 与 `--old` 必须且仅能出现一个：都未出现或都出现 → 2，错误信息说明 `need --new N or --old N`（或 `--new and --old are mutually exclusive`）。
5. 行号解析：`strconv.Atoi` 且 `> 0` 否则 `--new needs a positive line number` / `--old ...` → 2。
6. `requireActor`（缺 `--as` → 2）。
7. `--message` 必填；`-` 读 stdin；`strings.TrimSpace(msg)` 为空 → 2（`comment message is empty`）。
8. 显式 `--scope` 拒绝：`add cannot tell the change set for an explicit --scope; drop --scope (or pass --base/--head instead)` → 1。
9. `deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])` 失败 → 1，带 stderr 前缀。

## 锚点解析与校验

新增 `type diffAnchor struct { old, new int; quote string }` 与 `parseUnifiedDiffAnchors(raw string) []diffAnchor`：
- 复用 unified diff 解析规则（与 `internal/ui/comment_meta.go` 的 `parseRawUnifiedMeta` / `parseRawDiffLineTexts` 语义一致）：
  - 遇 `@@` 解析 `parseHunkStart`（`-old[,count] +new[,count]`，count 缺省 1，start 缺省 0；只取两个起始行号，count 不需要）；
  - `\` 开头跳过；hunk 内 `+` 行 `new++`、`-` 行 `old++`、` ` 行双增；`old`/`new` 由 hunk 起始行号开始递增；
  - 每行记录 `quote = strings.TrimSuffix(line[1:], "\r")`。
- 用 `repo.ListChanged(spec.mode, spec.baseRev, spec.head.Rev(), nil)` 取变更集；`findChangedFile(files, path)` 查找 `f.Path == path`，找不到 → `path %q is not in the change set` → 1。
- 取 raw diff：`repo.FileDiff(spec.mode, spec.baseRev, spec.head.Rev(), path, f.OldPath, false)`（失败 → 1）。注意 `repo.Cmd` 的输出已去末尾换行？`RawOut` 保留；`FileDiff` 使用 `Output()` 返回完整 stdout，末尾有 `\n`；按 `\n` 切分并处理 `\r`。
- 查找匹配行：
  - `--new N`：找 `a.new == N` 的 anchor（包含新增行与上下文行）；若同时存在多条？unified diff 中 new 行号唯一，取第一条。
  - `--old M`：找 `a.old == M`。
  - 找不到 → `line new:%d is not in this file's diff` / `line old:%d ...` → 1。
- 记录 `old, new`：若用 `--new`，`old = a.old`、`new = a.new`（上下文行两者都有）；若用 `--old`，`old = a.old`、`new = a.new`（删除行 new=0）。即直接使用匹配到的 anchor 的 old/new，与 TUI diff 页解析出的锚点完全一致。
- `quote = a.quote`。
- `blob`：new>0 时 `repo.Fingerprints(spec.head.Rev(), []string{path})[path]`；否则 `repo.Fingerprints(spec.base, []string{f.OldPath 或 path})[oldPath]`。取不到（空）→ 仍按原值写入？TUI `anchorBlobFor` 返回空时评论下次算 outdated。为一致性直接写入返回值（空/"missing" 也写入，`ComputeOutdated` 会判 outdated）。正常存在文件一定得到 blob。
- 重复锚点：`comments := db.LoadComments(spec.key)`；遍历所有路径（同 path）的评论检查 `comment.AnchorKey(c.Old, c.New) == comment.AnchorKey(old, new)`。若找到：计算 `outdatedMap(spec, comments)` 判断该 id 是否 outdated；
  - active：`line %s already has comment %s; use reply %s --as ... (or edit/resolve)` → 1；
  - outdated：`line %s has an outdated comment %s; resolve or delete it in TUI (m) first` → 1。
  这里 `line %s` 使用 `comment.LocationShort(&comment.Comment{Old: old, New: new})` 得到 `new 2` / `old 1`。
- 写入：`db.CreateComment(store.NewComment{Scope: spec.key, Mode: spec.mode.String(), Kind: spec.kind, Base: spec.base, Path: path, Old: old, New: new, Quote: quote, Blob: blob, Body: body}, actor)`。错误 → 1。
- 输出：
  - `--json`：`toCLIComment(cm, spec.key, false, false)` 经 `json.NewEncoder(c.stdout)` 缩进输出。
  - 文本：`added %s (%s %s, open)\n` 其中 location `new N` / `old M`：`fmt.Fprintf(c.stdout, "added %s (%s %s, open)\n", cm.ID, cm.Path, comment.LocationShort(&cm))`。

## 测试

`cmd/diffwalk/comment_test.go` 新增 `TestCommentCLIAdd`：
- 在 `newCLIRepo` 上 `add --path a.txt --new 2 --as Claude --message "hi"` 成功，标准输出 `added <id> (a.txt new 2, open)`，`show --json` 字段校验（old=0,new=2,quote="TWO",blob 非空,author=Claude,source=claude,messages[0].body="hi",scope=list 同 key）。
- 上下文行 `--new 1` 记录 old=1,new=1 与 quote "one"。
- 删除行 `--old N`：新建独立 fixture 提交删除行，验证 old=N,new=0,quote 正确。
- 重复锚点拒绝（active 提示含既有 id 与 `reply`，outdated 提示见下文单独测试可省略或加入）。
- 错误路径：缺 --path / --new / --old、同时给 --new --old、`--new 0`、`--new abc`、缺 --message、空 --message、`--message -` 多行、缺 --as、位置参数、`--path nope.txt`（不在变更集）、`--new 99`（不在 diff）、`--scope x`（退出 1）、`--base master --head feature/x` 成功；失败断言 `list --count` 未变。
- `--json` 输出可反序列化为 `cliComment` 且 ID 与文本一致。

## 文档与规格

- `commentUsage` 增加 `add` 行与说明（行必须位于 diff 内、同锚点唯一、`--scope` 不支持）。
- README `Comment CLI` 代码块与要点列表增加 `add`。
- `openspec/specs/comment-cli/spec.md` 增加需求 `comment add 子命令新建行内评论`。

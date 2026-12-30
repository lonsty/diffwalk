# Design

- `parseFlagsMulti` 的 multi 标志加入 `"path"`（`list` 与 `export`）。解析函数 `cliPathFilter(raw []string) []string`：去空白、去空段（但 `--path=` 空值报错退出码 2，与 `--status=` 一致：`pf.bools["__seen_path"] && len(pf.multi["path"]) == 0`）。
- 匹配 `matchesCommentPath(path string, filters []string) bool`：无 filters 返回 true；对每个 f（`strings.TrimSuffix(f, "/")`）判断 `path == f` 或 `strings.HasPrefix(path, f+"/")`。
- `cmdList`：收集 items 前跳过不匹配；空结果分支保持现有逻辑，但若 `len(pathFilters) > 0` 则不输出 stored scopes 提示（同时也要避免 `len(comments)==0` 判断：使用过滤前计数或直接条件 `len(pathFilters)==0`）。
- `cmdExport`：`exportSelection` 增加路径过滤参数或先在调用处过滤 comments map（按 path 键过滤后再交给 `exportSelection`）。`countCommentsIn` 统计自然一致。
- 测试：复用 `newCLIRepo`，在 `a.txt` 与 `dir/b.txt` 两个路径写评论（需创建 dir/b.txt 并提交），验证 `--path a.txt`、`--path dir`、`--path dir/`、`--path a.txt,dir`、`--path missing`、`--status open --path a.txt`、`export --path dir`。

- 路径归一化：`cleanPathFilter` 去除前导 `./`、折叠重复 `/`、去除尾部 `/`；归一化为空（`/`、`.`、空）的过滤值不匹配任何评论，避免 `--path /` 被当作全匹配或误触空提示。

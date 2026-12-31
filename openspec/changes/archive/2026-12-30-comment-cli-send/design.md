# Design

## 依赖

`cmd/diffwalk` 新增 import `github.com/lonsty/diffwalk/internal/claude`。复用：
- `claude.DefaultSessions(cwd)`（尊重 `CLAUDE_CONFIG_DIR`）
- `sess.MatchQuery(q)`、`sess.Sendable()`、`sess.DisplayName()`
- `claude.Alive(sess)`、`claude.Send(sess, text)`

## sessions 子命令

```go
func (c *commentCLI) cmdSessions(args []string) int
```
- flags: value `match`, bool `json`；位置参数报错 2。
- 发现：`discoverIn(c.dir)` 得 cwd（不在仓库内则用 c.dir/当前目录）；调用 `claude.DefaultSessions(cwd)`。
- 过滤：`--match` 非空时保留 `MatchQuery` 为真；`--match=` 空值被 parseFlags 拒绝（退出码 2）。
- 文本：`<name>  <id>  <status or ->  <ShortHome(cwd) or ->` + 不可发送时 `  (not sendable)`；空输出 `no running Claude sessions`。
- JSON：`cliSession{PID int, SessionID string, Name string, CWD string, Status string, Sendable bool}`，name 用 DisplayName，空数组 `[]`。

## send 子命令

```go
func (c *commentCLI) cmdSend(args []string) int
```
- flags: value `to`, `scope`, `base`, `head`, `compare`; bool `json`, `dry-run`; multi `status`, `path`, `author`, `text`（与 export 相同校验）。位置参数报错 2。`--to` 必填（缺失退出码 2）。
- 复用 `resolveCommentScope` + `outdatedMap`，选集合：`exportSelection(filtered, outdated, known, filterSet, includeResolved=false)`，再 `comment.Format`（与 `export` 非 resolved 部分一致；`--status resolved` 不会产生正文，与 export 相同：只发送 `selected` 内 open 评论数量 `countCommentsIn(selected)`；Filter 选项用 `FormatWithOptionsCount` 取 rendered 计数）。
- 目标解析 `resolveSendTarget(sessions []claude.Session, to string) (claude.Session, error)`：
  1. 精确匹配 `SessionID == to`；
  2. 否则收集 `DisplayName() == to || strings.HasPrefix(SessionID, to) || strconv.Itoa(PID) == to`（对 `to` 做 TrimSpace）；
  3. 0 → 错误“no running Claude session matches ... (running: ...)”；
  4. >1 → 错误“multiple sessions match ...: ...”; 错误统一由调用方退出码 1（多匹配按“需要更精确目标”也归 1，避免与用法错误混淆？统一 1，文档写清）。
- 发送顺序：先 `writeCommentsCopy`（`.git/diffwalk/comments.md` 原子写，`repo.GitDir()/diffwalk/comments.md`），写失败退出码 1；再检查 `Sendable()` 与 `Alive()`，不满足退出码 1 并输出原因；最后 `claude.Send`。`--dry-run` 只做选择与目标解析（校验 session 可发送性？不校验 Alive，只检查 Sendable 并报告）——不写副本不连接。
- 输出：
  - 文本成功：`sent N comment(s) to <name> (<short id>) · copy <path>`；dry-run：`would send N comment(s) to <name> (<short id>)`。
  - JSON：`cliSendResult{Action:"sent", Session, SessionID, PID, Copy, Count, DryRun omitempty}`。
- 无 open 评论：文本/JSON 都输出 `no open comments` 到 stdout（JSON 时为 `{action:"none", count:0}`? 简化：统一退出码 1，stderr `diffwalk comment send: no open comments`）。

## 测试

- 构造 fake config dir：`sessions/` 下写 `<pid>.json`（当前进程 PID、`procStart` 可留空使 `procStartTime` 校验跳过存活时间子进程；`messagingSocketPath` 指向 `net.Listen("unix", sock)` 真实套接字）与 `<pid>.<sha256>.key`（`{"peerToken":"tok"}` 或缺失测 not sendable）。
- 发送测试从 `ln.Accept()` 读两行 JSON，断言 auth token 与 user content 等于导出文本。
- `r.run` 基础上加 `env`（t.Setenv CLAUDE_CONFIG_DIR）。

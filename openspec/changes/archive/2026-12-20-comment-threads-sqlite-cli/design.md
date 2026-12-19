# Design

## Context

现状见 proposal.md「Why」。与实现直接相关的代码事实：

- `internal/ui/store.go` 的 `ReviewStore` 每次修改用 `json.Marshal` 重写整个 `.git/diffwalk/state.json`，评论与审阅标记混在同一文件；`reviewIdentity`/`reviewBaselineCommit`/`resolvedCommit` 目前在 UI 包内。
- 评论领域模型 `internal/comment.Comment` 为单条 `Text`、`Resolved bool`，ID 为仓库内 `c<N>`，`ValidID`/`IDNum`/`SortedIDs` 按数字排序；outdated 列表 `outdatedTargets`/`outdatedAllTargets` 也按 `IDNum` 排序。
- TUI 的评论状态是 `model.comments map[path]map[id]comment.Comment`，每次修改调用 `m.persistComments()` 整表写回。
- `cmd/diffwalk/main.go` 只有 flag 解析与 `--debug-diff`，无子命令分发。
- 依赖已有 `github.com/charmbracelet/bubbletea`、`internal/git`、`internal/diff`；数据库驱动选用纯 Go 的 `modernc.org/sqlite`（无 CGO，`go test -race` 无需 C 编译器；当前机器 `CGO_ENABLED=1` 但用户环境未必，纯 Go 更稳妥）。

## Goals / Non-Goals

**Goals:**
- 单一 SQLite 存储承载评论线程、消息、解决记录与审阅标记，支持 TUI 与多个 CLI 进程并发读写。
- 评论线程领域模型与全局唯一 ID；删除旧 JSON 与旧 `c<N>` 逻辑，不留兼容分支。
- 完整 CLI 子命令与 TUI 回复体验，二者共享同一存储与领域逻辑。
- 导出/发送 Markdown 包含线程与 CLI 提示，agent 可直接回复、解决或保持打开。

**Non-Goals:**
- 不迁移旧 `.git/diffwalk/state.json` 与旧评论 ID。
- 不做跨设备同步、远端平台（GitHub PR 等）同步或评论通知。
- 不引入后台轮询/文件监听让 TUI 被动刷新（CLI 写入由用户 `r` 或下一次 TUI 操作/重载看到）。
- 不改 outdated 判定规则、三类型计数口径、MR 身份/范围键公式。

## Decisions

### 1. 存储驱动与连接配置

使用 `modernc.org/sqlite`（database/sql 驱动名 `sqlite`）。打开时执行：

- `PRAGMA journal_mode=WAL`：并发读写；
- `PRAGMA busy_timeout=5000`：锁冲突等待而非立即失败；
- `PRAGMA foreign_keys=ON`：级联删除评论消息；
- `db.SetMaxOpenConns(1)` 用于写连接（或每次操作独立事务 + `BEGIN IMMEDIATE`）：SQLite 单写者模型下避免同进程内锁竞争。

备选：`mattn/go-sqlite3` 需 CGO 且交叉编译麻烦，拒绝；bbolt/纯 JSON 文件无 SQL 查询与事务，无法解决多进程覆盖问题，拒绝。

### 2. Schema

```sql
CREATE TABLE IF NOT EXISTS repos (
  repo_key   TEXT PRIMARY KEY,       -- git common dir 绝对路径
  name       TEXT NOT NULL,
  root       TEXT NOT NULL,          -- 最近一次见到的 worktree 根
  created_at INTEGER NOT NULL        -- Unix 毫秒
);
CREATE TABLE IF NOT EXISTS scopes (
  repo_key     TEXT NOT NULL REFERENCES repos(repo_key) ON DELETE CASCADE,
  scope_key    TEXT NOT NULL,        -- reviewIdentity 原格式：<prefix><base>...<feature> 或 <prefix><src>..<tgt>
  mode         TEXT NOT NULL,        -- two-dot | three-dot
  kind         TEXT NOT NULL,        -- mr | range
  base_commit  TEXT NOT NULL DEFAULT '',
  updated_at   INTEGER NOT NULL,
  PRIMARY KEY (repo_key, scope_key)
);
CREATE TABLE IF NOT EXISTS marks (
  repo_key    TEXT NOT NULL,
  scope_key   TEXT NOT NULL,
  path        TEXT NOT NULL,
  fingerprint TEXT NOT NULL,
  PRIMARY KEY (repo_key, scope_key, path),
  FOREIGN KEY (repo_key, scope_key) REFERENCES scopes(repo_key, scope_key) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS comments (
  id              TEXT PRIMARY KEY,
  repo_key        TEXT NOT NULL,
  scope_key       TEXT NOT NULL,
  path            TEXT NOT NULL,
  old_line        INTEGER NOT NULL DEFAULT 0,
  new_line        INTEGER NOT NULL DEFAULT 0,
  quote           TEXT NOT NULL DEFAULT '',
  blob            TEXT NOT NULL DEFAULT '',
  resolved        INTEGER NOT NULL DEFAULT 0,
  resolved_by     TEXT NOT NULL DEFAULT '',
  resolved_source TEXT NOT NULL DEFAULT '',
  resolved_at     INTEGER,           -- NULL 表示未解决
  author          TEXT NOT NULL,     -- 根评论作者
  source          TEXT NOT NULL,     -- human | claude
  created_at      INTEGER NOT NULL,
  updated_at      INTEGER NOT NULL,
  FOREIGN KEY (repo_key, scope_key) REFERENCES scopes(repo_key, scope_key) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS comments_scope ON comments(repo_key, scope_key);
CREATE TABLE IF NOT EXISTS messages (
  comment_id TEXT NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
  seq        INTEGER NOT NULL,       -- 1 = 根评论正文
  author     TEXT NOT NULL,
  source     TEXT NOT NULL,
  body       TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (comment_id, seq)
);
```

- `scopes` 承载原 `Meta.BaseCommit` 与范围元数据；原 `Ranges` 成为 `marks`；原 `Comments` 成为 `comments` + `messages`。
- 范围键公式、仓库内范围隔离与 two-dot/three-dot 前缀规则原样保留，仅把范围键放进 `(repo_key, scope_key)` 二元键中。
- 每个写操作单事务完成；创建评论时在同一事务插入 `comments` 行与 `seq=1` 的 `messages` 行，回复时在同一事务 `INSERT messages` 并更新 `comments.updated_at`，`reply --resolve/--reopen` 同时更新 `resolved*` 字段。

### 3. 仓库身份

`git rev-parse --path-format=absolute --git-common-dir`（老版本 git 无 `--path-format` 时回退 `git rev-parse --git-common-dir` 并相对 worktree 根转绝对路径）。写入/更新 `repos` 行（`name = 仓库目录名`，`root = worktree 根`）。同一仓库所有 worktree 得到同一 `repo_key`；不同仓库互不可见。

备选：用 origin remote URL 作为键——无远端仓库与 fork 同 URL 场景不稳定，拒绝；用 worktree 根路径——多 worktree 不共享，拒绝。

### 4. 评论 ID

`NewID()`：`c` + 8 位小写 base32（字母表 `abcdefghijklmnopqrstuvwxyz234567`），每字符 5 bit 来自 `crypto/rand`（共 40 bit，单库冲突概率可忽略）；插入时若主键冲突（`UNIQUE constraint`）重试最多 8 次。删除 `comment.ValidID` 的 `c<N>` 规则，改为 `ValidID` 校验 `^c[a-z2-7]{8}$`；删除 `IDNum`/`SortedIDs` 数字排序，评论排序改为 `created_at ASC, id ASC`（outdated 循环、导出、列表、计数均同）。

### 5. 领域模型

`internal/comment`：

```go
type Source string
const (
    SourceHuman Source = "human"
    SourceClaude Source = "claude"
)

type Message struct {
    Seq       int
    Author    string
    Source    Source
    Body      string
    CreatedAt time.Time
}

type Comment struct {
    ID        string
    Old, New  int
    Quote     string
    Blob      string
    Resolved  bool
    ResolvedBy string
    ResolvedSource Source
    ResolvedAt *time.Time
    Author    string
    Source    Source
    CreatedAt time.Time
    UpdatedAt time.Time
    Messages  []Message // seq 升序；Messages[0] 为根正文
}
```

- `Text` 字段删除，UI/导出统一读 `Messages`；`RootText()` 辅助函数返回 `Messages[0].Body`。
- `ComputeOutdated`、`Count`、`AnchorKey`、`LocationShort` 等逻辑不变，只读取线程字段。
- `comment.Format` 更新：头部保留 `repo: ... | source: ... | target: ... | compare: ... | comments: N`，下一行输出 CLI 提示（`reply: diffwalk comment reply <id> --as <name> --message <text> [--resolve]` / `resolve: diffwalk comment resolve <id> --as <name>`），每条评论标题 `### [<id>] new:N`，引用行，然后每条消息 `**<author>** (<time>):` 后跟正文（根消息与回复同格式，按 seq 排列）。

### 6. 包边界

- 新增 `internal/store`：`Open(homeDir)`、schema 迁移（`CREATE TABLE IF NOT EXISTS`）、`Repository` 身份与范围键推导（从 `internal/ui/store.go` 迁移 `reviewIdentity`/`reviewBaselineCommit`/`resolvedCommit`/`resolvedTargetKey`/`modePrefix`）、仓库/范围/审阅标记/评论线程的读写方法（`LoadComments`, `CreateComment`, `SetRootText`, `AddReply`, `SetResolved(id, resolved, actor)`, `DeleteComment`, `Reattach`, `LoadMarks`, `SaveMarks`, `LoadCommentsByScope`, `ListScopes`, `GetThread` 等，全部事务内完成）。
- `internal/ui/store.go` 的 `ReviewStore` 整体删除，model 直接持有 `*store.DB` 或由 model 构造的薄适配；不再有 `state.json` 读写代码与 `cleanStoreComments`/`nextCommentID`。
- `internal/git` 增加：`CommonDir()`、`UserIdentity()` 返回 git 配置作者名（`git config user.name`，回退 `git config user.email`，再回退 `$USER`）。
- `cmd/diffwalk/comment.go` 实现 CLI 子命令，复用 `internal/store` 与 `internal/comment`，不经 UI 包。

### 7. 作者与来源

- TUI 在 `New(repo, ...)` 时读取一次 `git.UserIdentity()` 存入 model（字段 `actor store.Actor{Name, Source: SourceHuman}`）。
- CLI 所有写入要求 `--as <name>`，构造 `Actor{Name: --as, Source: SourceClaude}`；缺少 `--as` 返回非零退出码与错误。来源恒为 `claude`（规格要求携带来源作为 user，如 Claude）。
- 解决/重新打开由谁执行就写谁的 `resolved_by`/`resolved_source`/`resolved_at`；重新打开时三者清空或 `resolved_at` 置 NULL。

### 8. CLI 结构

`main.go` 在 flag 解析前检查 `os.Args[1] == "comment"`，转交 `runCommentCLI(args)`；不污染交互式参数解析。

子命令：`list [--json] [--scope KEY] [--base REF] [--target REF] [--compare MODE]`、`show <id> [--json]`、`reply <id> --as NAME --message TEXT|- [--resolve|--reopen]`、`resolve <id> --as NAME`、`reopen <id> --as NAME`、`delete <id> --as NAME`。

- 范围推导：与 TUI 相同流程——`base = --base || DIFFWALK_BASE || repo.AutoBase()`，目标默认 working tree（`--target` 指定 ref），`compare = --compare || DIFFWALK_COMPARE || two-dot`，解析两端后调用 `reviewIdentity` 得 `scope_key`。
- `list` 需要派生 outdated 状态时复用 `comment.ComputeOutdated`（读取当前范围两端 blob/文件行），因此默认需在 git 仓库内运行；不在仓库内而给出 `--scope` 时仍可从数据库列出（outdated 无法判定时按 false 输出）。
- `reply/resolve/reopen/delete/show` 通过 `comments.id` + `repo_key` 定位，跨仓库返回错误。
- 手写参数解析（与现有 `parseCompareFlag` 风格一致，不引第三方 flag 库）。

### 9. TUI 并发与重读

- 所有 TUI 评论修改改为调用 `store` 的原子方法（事务内基于数据库当前行做 read-modify-write），随后从数据库重载当前范围的评论线程到 `m.comments` 并重算 outdated。这样即使 CLI 在两次操作间写入，也不会被 TUI 的内存快照覆盖。
- `r` 刷新当前文件、`reload`、打开 diff 文件时同样从数据库重读当前范围。
- 范围键、基线、审阅标记读写保持现有流程，只是底层换为 `store`。
- 失败（数据库不可写等）不崩溃：写失败设置状态栏 notice，内存中的 `m.comments` 仍保留本次修改结果供当前会话使用。

### 10. TUI 回复编辑器与卡片

- diff 页新增键位条目 `diff-reply`（键 `a`，Short `reply`，Long `reply to the comment thread on the current line`，Ctx `ctxDiff`），加入 `keymap.go` 单一来源表，自动进入页脚、帮助页、`--help`、README 键位表。
- `commentEditor` 增加 `mode editorMode`（`editorComment | editorReply`）与 `replyTo string`（评论 ID）。`a` 在无 active 评论时提示 `no comment on this line`；有则打开空回复编辑器（内联位置、软换行、鼠标让出、丢弃确认、输入隔离全部复用）。`Enter` 保存时：
  - `editorComment`：沿用现有 `setComment` 语义（新建评论写根消息与 `author/source`；编辑更新根消息正文；空内容删除评论）。
  - `editorReply`：空内容关闭不追加；否则 `store.AddReply` 追加消息、记录 `actor`，重载线程并重建 diff 显示。
- 卡片渲染：标题行 `╭─ ◆ c7k2m6qxa · new 2 · 作者`（resolved 时 `✓ resolved · Claude · c7k2m6qxa · new 2`）；正文按消息渲染，每条首行或前缀显示作者（`author:`），回复用相同背景；折叠摘要含首条消息摘要与 `N messages`（>1 时）。高度计算遍历全部消息的 wrap 行数。悬停/双击折叠/`z`/`}`/`{` 列表逻辑基于线程评论不变。
- 解决/重新打开 `x` 经 store 写入当前 `actor`；CLI 解决的结果在下次重载后显示解决人。

### 11. 导出与发送

`exportText()` 与 `claude.Send` 继续使用 `comment.Format`；格式按决策 5 更新。提示行放在头部与第一个文件标题之间。`comments.md` 副本与剪贴板逻辑不变。

## Risks / Trade-offs

- [modernc.org/sqlite 体积大、编译慢] → 唯一新依赖；CI 缓存 Go 模块，构建时间可接受；不需要 CGO 使 CI 更简单。
- [WAL 模式产生 `-wal`/`-shm` 旁文件] → 同在 `~/.diffwalk/` 下，不影响工作区；每次连接保持 WAL，无需清理。
- [随机 8 字符 ID 冲突] → 插入主键冲突时重试；40 bit 空间对单机评论量足够。
- [CLI 中 outdated 计算需仓库上下文] → 在仓库内运行默认推导；`--scope` 无仓库时 outdated 输出 false，文档说明。
- [TUI 内存中失败兜底与数据库不一致] → 写失败时提示，后续重读以数据库为准；不崩溃不阻塞界面符合既有持久化失败要求。
- [测试大量依赖 `m.comments` 内存 map 与 `c<N>`] → 测试统一改用新 ID 断言与 `$DIFFWALK_HOME` 临时目录；删除旧 `store_test.go` 中 state.json 相关用例并改写为 SQLite 存储测试。

## Migration Plan

无迁移。首次运行自动创建 `~/.diffwalk/` 与 schema；旧 `.git/diffwalk/state.json` 被忽略且不再读取。回滚方式为切回旧版本二进制（旧版本继续读写旧 JSON）。

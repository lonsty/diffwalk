# Design

## Context

当前 `internal/ui/tree.go renderRow` 的顺序是：

1. 树连接线（每层 3 列，`r.Depth` 层 + `└─ `/`├─ `）。
2. 固定两列前缀：已审阅文件输出 `fg(Reviewed, "✓ ")`，其余所有行输出 `"  "` —— 这使目录行与未审阅文件行在分支线后也缩进两列。
3. 目录：图标 + 名称 `/`，右侧 `N` 或 `reviewed/total`。
4. 文件：图标 + 状态字母 `A/M/D/R` + 名称，右侧 `+x -y` 统计。

`TreeNode` 有 `Files`/`Reviewed` 聚合，`FileEntry` 有 `Status`、`Added`、`Deleted`、`LowAttention`、`Reviewed`；评论存于 `m.comments[path][anchorKey]`（`Comment` 含 `Resolved`）。

## Goals / Non-Goals

**Goals:**
- 去掉所有行共用的两列前缀，目录与文件都紧贴分支线后的图标，树更紧凑。
- 建立统一的行尾右侧“状态区”：固定顺序、统一符号与颜色语义，承载已审阅、评论数、低关注与变更统计；行尾右对齐到 `width-1`，行宽保持稳定。
- 不改变已有交互（移动/展开/审阅/打开 diff/评论/过滤/鼠标映射）与框架高度。

**Non-Goals:**
- 不改 diff 页、ref picker、repo picker、header/footer 布局。
- 不新增独立操作键（评论仍在 diff 页编辑；树行只展示计数）。
- 不引入多行 tree 行或可换行状态区。

## Decisions

### D1：移除左侧标记列

- `renderRow` 删除步骤 2 的 `if !n.IsDir && ... Reviewed { b.add("✓ ") } else { b.add("  ") }`，分支线后直接渲染目录/文件图标。
- 目录行与文件行因此共享同一缩进基准；目录图标与文件图标对齐，树结构紧凑。
- 鼠标行映射、视口（`treePrefixLines`）与行宽不依赖该列，无需坐标偏移变化；更新测试中对列位置的假设。

### D2：统一右侧状态区

**参考做法（成熟应用）：**
- **GitHub PR 文件树**：文件行右侧留一列放 viewed 复选框（`✓`）与评论数（`💬 3`）；图标与数字之间有空格，状态与文件信息分开对齐。
- **lazygit / ranger / 终端文件树**：文件行左对齐紧凑排列（分支线后直接图标，不设固定标记列），状态信息靠右对齐成一列，名称在剩余宽度内截断。
- **k9s / htop**：右侧列是“同一种分隔符连接的一串指标”，每项一个 token，统一暗色分隔，不靠颜色或空格差异表达分组。
- **本应用 header 统计**（`17 files · 0 reviewed · 3 hidden`）与目录计数（`1/2`）已建立 ` · ` 分隔与 `resolved/total` 惯例，文件行沿用同一套语言。

**最终格式：** 状态区是**扁平 token 列表**，每项一个 token，**所有 token 之间都用同一种暗色 ` · `（`theme.Faint`）分隔**（不再只在组间加一次）；图标之后统一跟一个空格，与文件树 `icon M name`、仓库行 `icon name` 的图标约定一致，避免 Nerd Font 宽字形与数字重叠。

固定顺序（文件行）：
1. **已审阅**：`✓`（`theme.Reviewed`）。
2. **评论计数**：评论图标 + 空格 + 计数，沿用目录 `reviewed/total` 惯例：
   - 全部未解决：`<icon> N`（`CommentMeta`）；
   - 部分已解决：`<icon> resolved/total`（`CommentMeta`）；
   - 全部已解决：`<icon> total/total`（`CommentFold` 暗色）。
   - 图标：`Icons` 开启时为 Nerd Font `nf-fa-comments`（`iconComment`），`DIFFWALK_ICONS=0` 时回退为 `◆`，不输出 PUA 码点。
3. **低关注**：`low`（`LowAttention`），`LowAttention` 暗色文本已同时区分。
4. **变更统计**：`+x -y` / `bin` / `A` / `D`（复用 `statOf`；已审阅/低关注行保持 faint）。

示例：`✓ · <icon> 2/3 · low · +57 -11`；只有一项时无分隔符；没有任何状态则不渲染状态区。

- 目录行右侧保持 `N` 或 `reviewed/total`（现有逻辑），不渲染文件级状态区。
- 状态区整体右对齐到 `width-1`；状态区过宽时名称在剩余宽度内截断（`clip`），测试覆盖窄宽度不溢出。

### D3：评论按文件计数

- 新增辅助函数按 `m.comments[path]` 统计总数/未解决数（仅在需要时计算，避免每帧遍历过多；可对当前可见树行按需查 map，`m.comments` 已按路径索引，查找 O(1)）。
- 树行在 `renderRow` 读取 `m.comments[n.File.Path]` 计数，树不保存副本。

### D4：主题与测试

- 复用既有 `Theme` 字段（`Reviewed`/`CommentMeta`/`CommentFold`/`LowAttention`），不新增主题字段；若需评论符号颜色可直接复用。
- 测试：
  - `TestTreeReviewedMarker` 改为断言已审阅文件行右侧出现 `✓`（不再要求行首），未审阅行不出现；行宽稳定。
  - 新增状态区测试：有评论文件显示评论计数；低关注文件（showAll）状态；目录行不显示文件状态；窄宽度不溢出；鼠标点击行映射不变。
  - 更新因移除前缀列而改变列位置的测试（`viewport_test.go`、`hover_test.go` 若涉及）。

## Risks / Trade-offs

- [状态区变长会挤压文件名] → 状态区右对齐、名称在剩余宽度内截断；窄终端仍有 `width-1` 约束，测试覆盖最小宽度（如 40/60 列）。
- [去掉行首两列改变视觉惯例] → 分支线本身已表达层级，右侧状态区让“紧凑树 + 状态仪表”分离，符合 lazygit/bottom/ranger 等紧凑树风格。

## Migration Plan

无数据迁移；纯 UI 展示变化。

## Open Questions

（无——评论图标与 `resolved/total` 格式、统一 ` · ` 分隔已在 D2 定稿。）

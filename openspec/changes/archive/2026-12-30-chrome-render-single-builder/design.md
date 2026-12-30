# Design

- **keyHint**：旧实现 `bold(fg(Body,keys))` = `\033[1m` + open + keys + `\033[39m` + `\033[22m`，再 `" "` + `fg(Dim,desc)` = open2 + desc + `\033[39m`。用 `strings.Builder` 预分配 `len(keys)+len(desc)+len(open)+len(open2)+16`，空 open 时跳过开始/重置。`desc==""` 时仅键帽。`hintGroup(groups ...string)` 用 `strings.Join` 仍是单次分配；改为预计算总长的 builder 写入 `  ` 分隔，避免切片逃逸（调用方已有变参切片）。
- **pageTitle / fitPageTitle**：`pageTitle` 用 builder：首个段 `" " + bold(fg(Body,text))`，其余先写 `fg(Faint," › ")`，再按 raw/body/default 写段。`fitPageTitle` 的 `full := m.pageTitle(segs...)` 保留；预算裁剪仍在慢路径用 builder 组装保留段。`segsTitle` 调用不变。
- **chip 渲染**：`chipSpanParts` 旧实现多层拼接：keycap = `bold(fg(Body,k))`；`inside := underline(m.chipInsideStyled(p))` = `\033[4m` + fg(Body,name) + (fg(Dim,"@")+fg(Hash,hash))? + (fg(Dim,"⇣N"))? + `\033[24m`；`out := fg(Faint,"‹") + inside + fg(Faint,"›") + m.chipSuffix(...)`。全部改为一个 builder 写入相同字节（含 `sgrFgOpen` 为空的 mono 路径）；`chipInsideStyled`、`chipSuffix` 保留供其他调用者与测试复用（可改为写 builder 的 helper `writeChipInsideStyled(b,p)`/`writeChipSuffix(b,p,icons)`）。
- **chipRenderedSpans 窄终端缩名**：保持原预算与两阶段缩名顺序，渲染阶段调用 builder 版本；`chipSpansWidth` 继续用 plain 宽度函数（不改变退化行为）。
- **测试**：新增 `internal/ui/chrome_render_single_builder_test.go`：
  - `refKeyHint`/`refPageTitle`/`refChipSpanParts`/`refHeaderChips` 旧实现；
  - 覆盖 themes（dark/light/mono/自定义）、icons true/false、宽度 10..200、hoverChip 0/1/2、picker editing 各侧、MR/range/WT/detached/pinned 组合，逐字节比较。
  - `BenchmarkRenderHeader` 对照旧实现（可选）。

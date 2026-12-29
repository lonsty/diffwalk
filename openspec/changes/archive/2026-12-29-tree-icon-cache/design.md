# Design

## Context

`iconFor(path, useIcons)`（style.go）返回图标或 `" "`：`filepath.Base`、`iconByName[name]`、`iconByExt[strings.ToLower(filepath.Ext(name))]`、默认图标。`renderRow` 在 `tree.go:691` 调用。model 按值复制，故用值字段 map（与 `lowerPaths` 同模式）或共享指针；`lowerPaths` 用值字段 map 并在 rebuild 比较 `len(m.lowerPaths) != len(m.files)` 重建。

## Goals / Non-Goals

**Goals:**

- 每帧渲染不再对可见文件行做 `filepath.Base/Ext/ToLower` 查表。
- 输出一致。

**Non-Goals:**

- 不改图标表内容/查找规则、不改主题或渲染布局。

## Decisions

- 在 `changeListState` 增加 `iconCache map[string]string`；`rebuild()` 中当 `len(m.iconCache) != len(m.files)` 时重建（同一 rebuild 的 `len(m.lowerPaths)` 检查相邻）；map 值由 `iconFor(f.Path, m.opts.Icons)` 生成。
- `renderRow` 中调用 `m.iconForPath(f.Path)`：命中 map；缺失现场调用 `iconFor` 返回（value receiver 不回写，测试直接构造模型不缓存但正确；或回写 map 若 map 已存在且长度等于 files 时？直接返回即可，且 rebuild 后会在缓存）。
- 备选：缓存放在 repoNode 上需改结构体；map 更局部与 lowerPaths 经验一致。
- 注意 `m.opts.Icons` 可能切换？Options 启动后不变；tests 直接改 `m.opts.Icons` 后重建/渲染：如果 cache 未重建会陈旧。检查测试：comment_counts_test 设置 `m.opts.Icons = false` 后调用 firstFileRow/renderRow。若 cache 在 diffModelWithLines 的 New 时 built？New rebuild 之前 opts 已知；测试设置 Icons=false 后若 cache 已按 Icons=true 建立会返回错误图标（不过此时原有 iconFor 直接调用会正确）。因此 cache key 需含 Icons，或缓存仅保存 lookup 结果（图标不带开关），再决定 Icons false 返回 " "。更简单：缓存 path -> 图标查表结果（Icons=true 时），渲染时 `if !m.opts.Icons { return " " }`，这样开关切换安全。或缓存仅存 iconFor(path, true)。
- 采用缓存 path -> iconFor(path, true) 的结果，`iconForPath` 在 `!m.opts.Icons` 返回 " "，否则命中/计算 iconFor(path, true)。

## Risks / Trade-offs

- [测试切换 opts.Icons] → 如上处理：缓存不含开关态，开关在调用时判定。
- [文件集变化] → rebuild 重建；直接构造路径回退。

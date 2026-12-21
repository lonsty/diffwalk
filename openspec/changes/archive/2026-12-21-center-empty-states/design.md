# Design

## 问题定位

当前空状态渲染调用点：

| 页面 | 位置 | 现状 |
| --- | --- | --- |
| 仓库选择页 | `repo_picker.go viewRepoPicker` | `centerLines` 放在正文顶部，无垂直居中 |
| Claude 会话页 | `claude_sessions.go viewClaudePicker` | 同上 |
| ref picker | `picker.go viewPicker` | 分支列/提交列顶部 `" no ..."` 左对齐文本 |
| 帮助页搜索无匹配 | `help.go helpLines/viewHelp` | 文本靠顶部左对齐 |
| diff 无变更/加载失败 | `diff.go viewDiff` | `centerBlock(..., w, diffRows)`，其中 `w = m.diffWidth()`（最小 40），窄终端错位 |
| 文件树 | `tree.go viewTree` | `centerBlock(..., w, remaining)` 在根行下方剩余区域居中（正确） |

## 方案

1. **统一 helper**：沿用 `layout.go` 中已有的 `centerLines(lines, width)`（水平居中）与 `centerBlock(lines, width, height)`（水平+垂直居中，块高不足时上下各留空行）。不新增重复实现；更新注释说明这是空状态/空块的统一居中展示。

2. **各页接入**：
   - 仓库选择页 / Claude 会话页：空态块改用 `centerBlock(block, w, bodyH)` 铺满整个正文高度；去掉“从第 0 行开始”的注释。
   - ref picker：空列（`len(vis)==0` 或 `len(commits)==0`）用 `centerBlock(block, leftW/rightW, bodyH-1)`（列头占 1 行）渲染，文案去掉前导空格；非空列保持原有行渲染与视口逻辑不变。
   - 帮助页：在 `viewHelp` 检测无匹配（查询非空且 `helpLines()` 仅含无匹配说明）后用 `centerBlock(lines, m.width, bodyH)` 居中渲染；`helpLines()` 行数、`helpTotalLines`、滚动夹紧与 Tail/Hint 口径保持不变（无匹配时行数小于 bodyH，无滚动）。
   - diff：`viewDiff` 的 `centerBlock` 宽度改用 `m.width`，垂直高度仍为 `diffRows`（保留 outdated 信息卡预留）；错误块与“no changes in this file”两块都居中。
   - 文件树：现状已满足“剩余正文区域居中”，不改变根行位于正文首行的既有行为。

3. **窄终端行为**：`centerLines` 对超宽行 `pad=0`，`scaffold` 按终端宽度裁剪并强制固定行数；不会 panic 或撑破框架。居中宽度统一用可见终端宽度（`m.width`），避免按 `diffWidth()` 最小 40 计算导致偏移。

4. **规格更新**：
   - `terminal-ui` 新增“空状态说明统一居中展示”要求（ADDED）。
   - `terminal-ui`「正文不重复 header 信息」MODIFIED：保留全部场景，调整无会话空态的描述为居中显示。
   - `claude-session-send`「会话选择器页面」MODIFIED：保留全部场景，仅调整无会话时空态居中描述。

## 风险与取舍

- [垂直居中会改变现有测试 `TestEmptyStatesStartAtBodyLineZero` 的断言] → 按新规格改为断言居中（左右 padding 差 ≤1、上下空行差 ≤1），并保留“不重复 header 标题”的检查。
- [帮助页无匹配居中与滚动/计数联动] → 仅 `viewHelp` 渲染时居中，`helpLines()` 行数不变，避免影响 `helpTotalLines`、Tail、Hint 与滚动夹紧逻辑。
- [ref picker 列为空时列宽可能很窄] → 空态文本经 `centerBlock` 后由 `clip`/`scaffold` 裁剪，行宽与总行数不变；非空列渲染路径不变，鼠标坐标映射不受影响。

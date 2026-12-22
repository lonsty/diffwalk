## MODIFIED Requirements

### Requirement: 快捷项设定后的 ref 展示
系统 SHALL 在通过快捷项设定两端后保持 ref chip 显示语义：`²` 的 base 为固定提交、head 为当前分支时，范围身份为同分支 commit range（`..` 分隔），base chip 将 `分支@短hash ⇣N` 写在 `‹›` 内，head chip 为 `‹分支› 󰉋`；`¹` head 为 working tree 时显示 `‹分支› 󰉋`（`DIFFWALK_ICONS=0` 为 `wt`）。分离 HEAD 或无分支名时 MUST 在 `‹›` 内显示提交短 hash 或 `detached`（head 为工作区时带 `󰉋`）。chips 名称 MUST 使用中性主体色，前方分别带 `b` 与 `h` 快捷键键帽，点击键帽、chip 主体或后缀均打开对应端 picker。

#### Scenario: 最近 n 个提交的 chip 显示
- **WHEN** 用户选择 `²` 并输入 `3`，且当前分支为 `main`、工作区干净
- **THEN** chip 为 `b ‹main@<HEAD~3 短hash>⇣3› .. h ‹main›`（`..` 同分支 range）

#### Scenario: 最近 n 个提交且工作区不干净
- **WHEN** 用户选择 `²` 并输入 `1`，当前分支为 `main`，工作区有未提交改动
- **THEN** base chip 显示 `main@<HEAD~1 短hash>⇣1`，head chip 显示 `main`，head chip 后带 `󰉋` 后缀

#### Scenario: 最近提交到工作区与基线的 chip 显示
- **WHEN** 用户选择 `¹`
- **THEN** base chip 显示基线名，head chip 显示 `<分支名>› 󰉋`（无分支时 `‹detached› 󰉋`），分隔符为 `...`（不同分支 MR）或 `..`（同分支范围）

#### Scenario: chip 前显示快捷键键帽
- **WHEN** 树页 header 渲染
- **THEN** base chip 前显示 `b` 键帽、head chip 前显示 `h` 键帽，点击键帽打开对应端 picker，与点击 chip 等效

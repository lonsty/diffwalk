## ADDED Requirements

### Requirement: 重新加载后已离开变更集的 diff 文件自动关闭
当变更列表重新加载（`r`、`R` fetch 完成后重载或 ref 切换重载）完成时，若 diff 页正在显示的文件已不在新的变更列表中，系统 MUST 关闭 diff 页面返回文件树，并在状态栏给出可见提示 `<path> is no longer in the change set`，MUST NOT 继续停留在该文件的 diff 页显示 `no changes in this file`。文件仍在变更列表时 MUST 保持现有刷新行为。diff 页按 `r` 仅刷新当前文件的行为不受此规则影响。

#### Scenario: 重载后文件离开变更集
- **WHEN** 用户正在查看某文件的 diff，同时一个进行中的变更列表重新加载完成且该文件不再出现在新列表中
- **THEN** diff 页面关闭并回到文件树，状态栏提示 `<path> is no longer in the change set`，树与目录计数为新列表状态

#### Scenario: 重载后文件仍在变更集
- **WHEN** 进行中的重新加载完成且当前 diff 文件仍在新列表中
- **THEN** diff 页保持打开并刷新该文件内容，行为与既有实现一致

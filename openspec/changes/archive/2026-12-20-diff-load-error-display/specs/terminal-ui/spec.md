## ADDED Requirements

### Requirement: diff 加载失败显示错误与重试提示
diff 页加载当前文件失败时，系统 MUST 在页面正文显示可见错误块（`diff failed: <reason>`、当前文件与模式、`r retry · Esc back` 提示），并在状态栏显示 `diff failed: <reason>`；MUST NOT 显示空白正文或错误地显示 `no changes in this file`。按 `r` 重试时 MUST 清除错误并进入加载状态；成功加载或关闭 diff 后错误状态 MUST 清除。

#### Scenario: 加载失败显示错误
- **WHEN** 当前文件的 diff 加载返回错误
- **THEN** 正文居中显示 `diff failed: <reason>` 与 `r retry · Esc back`，状态栏显示同一错误文案，页面不显示 `no changes in this file`

#### Scenario: 按 r 重试清除错误
- **WHEN** diff 加载失败后用户按 `r`
- **THEN** 错误清除，页面进入加载状态并重新请求当前文件的 diff

#### Scenario: 成功后错误清除
- **WHEN** 重试或再次打开同一文件的 diff 加载成功
- **THEN** 页面正常渲染 diff，错误状态不再显示

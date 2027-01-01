# Proposal: 评论概览 `a` 内联回复

## 目标

在 comments overview 页增加 `a` 键：对光标选中的线程打开与 diff 页 `a` 相同的内联回复编辑器（`editorReply` 模式：线程历史只读显示 + 回复输入框、撤销/重做、Ctrl+O 外部编辑器、空回复不添加、Esc 取消等），保存后回复追加到该线程并刷新概览计数与行。

## 背景

diff 页可以用 `a` 回复，但概览页需要 `Enter` 跳到 diff 后才能回复；成熟 review 工具（GitHub/GitLab 评论列表）都在列表里直接回复。概览已有内联解析/删除/跳转，补上回复可闭环列表内分诊。

## 范围

- `keymap.go` 增加 `comments-reply`（`a`，ctxComments），README keymap 同步（`UPDATE_README=1`）。
- `comments_page.go` 增加 `commentsReply`：取选中行、`rereadComments()`、按 `(path,id)` 取最新线程，构造 `editorReply` 状态；无选中行/线程已消失时给提示不打开。
- 编辑器路由：`diffEditorOpen()`/`activeModal()` 让概览页的回复编辑器也拥有键盘/鼠标模态；`saveEditor` 回复时若 `m.editor.path` 不在 diff 页也能用 `addReply`（`addReply` 需要能按 editor.path 查找，而不只是 `m.diffPath`）。
- 编辑器渲染：在概览页正文底部渲染现有编辑器盒体（复用 `editorBoxLayout`/`renderEditorRowLayout` 需要的 diffDisplay 结构较复杂，改为渲染一个简化的编辑器盒体函数或在概览正文末尾按行插入编辑器行）。
- 新增测试覆盖打开/保存/空回复/Esc 取消/按键不泄漏/存储写入。

## 非目标

- 不改 diff 页编辑器行为；不做概览内直接编辑根消息（依然在 diff 页 `i`）。

---
status: accepted
---

# 使用自定义纯文本渲染组件替代 termui 的 widgets.Paragraph

我们保留 `termui/v3` 作为终端事件与画布底座, 但移除 `widgets.Paragraph`, 改用自定义的纯文本 `Drawable` 组件按 `go-runewidth` 显示列宽直接向 `ui.Buffer` 逐 cell 绘制正文.

## Considered Options

- **继续使用 `widgets.Paragraph`**: 该组件强制调用 `ParseStyles` 解析 `[text](style)` 语法 (会破坏小说中常见的 `[]` 与 `()` 文本并触发 `termui/v3@v3.1.0` 解析 bug), 内部 `WrapCells` 按 rune 数量而非显示列宽折行, 且 `Block.SetRect` 即使在 `Border = false` 时也会扣除上下左右各 1 格内边距, 导致终端拉扁到 1-2 行高时无法显示内容.
- **整体替换 `termui/v3` (如改用 `tcell` 或 `bubbletea`)**: 改造成本远大于收益, 且本项目仅需要极简的键盘/缩放事件与纯文本绘制能力.

## Consequences

- 彻底消除 `[]` 符号乱码、吞字与窄终端静默丢行问题.
- 无边框模式下可利用终端完整宽高 (`0..termW`, `0..termH`), 终端最低压缩到 1 行高仍可正常阅读首行.

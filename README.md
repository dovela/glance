# Glance

<img src="https://github.com/TimothyYe/glance/blob/master/demo/glance.png?raw=true" width="120" />

一款基于命令行跨平台文本小说阅读工具，996与10107程序员摸鱼划水必备神器。

![](https://github.com/TimothyYe/glance/blob/master/demo/demo.gif?raw=true)

[English Version](#)

## 功能亮点

* 纯 Go 开发，无外部系统命令（如 `fold`）依赖，跨平台且不破坏 UTF-8 多字节字符。
* 终端窗口宽度自适应实时折行，支持窄分屏终端阅读与右侧空白边距微调记忆。
* 支持 `-n` / `--lines` 一次显示多行，支持自动识别常见中文编码（UTF-8 / UTF-16 / GB18030 / GBK）。
* 对 Vimer 友好，支持 Vim 风格翻页、整屏翻页与精准行跳转，进度按原文锚点持久化。
* 支持 Boss Key（锁定伪装态并自动暂停翻页）与自动定时翻页模式。

## 安装步骤

推荐使用源码编译安装，或前往 [GitHub Releases](https://github.com/TimothyYe/glance/releases) 下载对应平台的最新可执行文件：

```bash
git clone https://github.com/TimothyYe/glance.git
cd glance
go build -o ~/.local/bin/glance ./cmd
```

> 注：原 README 中的 `brew tap timothyye/tap && brew install timothyye/tap/glance` 指向的旧 tap 已无人维护（仍停留在 `glance-mac64-0.1` 版本），请勿使用该方式安装。

## 支持平台
* Mac OS
* Linux
* Windows (计划中)

## 支持格式
* TXT (已支持)
* PDF (计划中)
* epub (计划中)

## 使用参数

```bash
glance [flags] <file.txt>
```

* `-n`, `--lines` 指定同时显示的可见行数（默认 `1` 行）
* `--encoding` 指定文本编码（默认 `auto`，自动识别 UTF-8 / UTF-16 / GB18030 / GBK，支持手动指定 `utf-8`, `gb18030`, `gbk`, `utf-16`）

## 快捷键说明

* `?` 显示与隐藏帮助菜单
* `q` 或者 `ctrl+c` 退出程序并保存阅读进度
* `j`, `ctrl+n`, `<Down>` 或者 `<Enter>` 显示下一行内容
* `k`, `ctrl+p` 或者 `<Up>` 显示上一行内容
* `<Space>`, `<PageDown>` 或者 `ctrl+f` 向下翻整屏
* `<PageUp>` 或者 `ctrl+b` 向上翻整屏
* `+` / `=` 减小右侧空白边距（正文变宽）并记忆到 `~/.glance/config.json`
* `-` / `_` 增大右侧空白边距（正文变窄，最少保留 1 个汉字宽度）并记忆到 `~/.glance/config.json`
* `t` 开启或暂停自动定时翻页
* `p` 显示与隐藏当前阅读进度
* `b` Boss Key，隐藏当前内容并锁定伪装 Shell 提示符（再次按 `b` 恢复）
* `f` 显示与隐藏边框
* `c` 切换显示字体颜色

## 跳转命令

Glance支持与Vim相同的快捷跳转命令，方便在阅读时快速定位以及跳转到想要阅读的位置。例如:

* `G` 跳转到最后一行  
* `50G` 跳转到第50行
* `gg` 跳转到第一行
* `20j` 向下跳转20行
* `30k` 向上跳转30行

## 主要改动说明

* **UTF-8 显示列宽折行（替代外部 `fold`）**：移除 `exec.Command("fold", ...)`，改为纯 Go + `go-runewidth` 按终端显示列宽折行，彻底修复 Linux 下 GNU `fold` 按字节硬切导致中文乱码的问题。
* **自定义纯文本渲染组件（修复 `#4` / `#6` / `#10`）**：替换 `termui` 的 `widgets.Paragraph`，跳过 `ParseStyles` 与 `WrapCells`，彻底解决正文含 `[]` / `()` 乱码、丢尾字及超宽行被省略/丢行的问题；无边框模式下终端压扁到 1 行高仍可正常显示。
* **宽度自适应与右侧边距记忆**：监听 `<Resize>` 实时重排正文，在 VSCode / agent app 等窄终端中不再遮挡文字；运行时可通过 `+` / `=` 与 `-` / `_` 按列微调右侧空白边距（最小保留 1 个汉字宽度）并自动持久化到 `~/.glance/config.json`。
* **多行显示与整屏翻页（`#6`）**：新增 `-n` / `--lines` 启动参数控制可见行数，补充 `<Space>` / `<PageDown>` / `<C-f>` 与 `<PageUp>` / `<C-b>` 整屏翻页。
* **阅读锚点持久化与路径规范化**：原文段落存储与折行视图解耦，进度改用与窗口宽度无关的原文锚点（`v2:<paragraph>:<runeOffset>`）并按规范化绝对路径存储，同时向后兼容读取旧版纯数字进度文件。
* **编码自动识别与空文件保护（`#5`）**：自动识别 `UTF-8 (BOM)`、`UTF-16 (BOM)`、`GB18030` / `GBK` 并支持 `--encoding` 手动指定；空文件或纯空白文件直接给出错误提示不再 panic。
* **稳定性与交互修正**：自动翻页定时器迁入主事件 `select` 循环消除并发竞态与 goroutine 泄漏；修复 `1G` / `50G` / `20j` / `30k` / 单按 `g` 跳转异常；Boss Key 激活时锁定伪装态并自动暂停/恢复定时器与边框状态；补齐 `cmd` / `core` / `lib` / `reader` 单元测试。

## 开发环境集成展示

Glance可以运行在任何支持Terminal的开发软件及环境中，包括并不仅限于JetBrains全家桶, Vim, Tmux, Emacs……

* GoLand
![](https://github.com/TimothyYe/glance/blob/master/demo/goland.png?raw=true)

* Spacemacs
![](https://github.com/TimothyYe/glance/blob/master/demo/spacemacs.png?raw=true)

* VSCode
![](https://github.com/TimothyYe/glance/blob/master/demo/vscode.png?raw=true)

* Tmux
![](https://github.com/TimothyYe/glance/blob/master/demo/tmux.png?raw=true)

## Issue 与 PR

欢迎提交issue与merge request。

## 协议

本开源软件基于[Apache License 2.0](#)。

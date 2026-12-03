# Go + Go-Gui 内置组件总览演示

## ⚠️ 先说运行环境：Intel Mac 跑不起来

go-gui 从 **v0.99.0** 起砍掉了 darwin/amd64：macOS 后端改用 purego 调 AppKit / Metal，float 和 struct 传参依赖 arm64 trampoline，只在 Apple Silicon 上成立。在 Intel Mac 上，任何走到 `backend.Run` 的程序都会在**链接阶段**失败：

```
relocation target .../gui/backend.macOS_requires_arm64__Intel_Macs_are_not_supported not defined
```

这不是性能问题，也不是少装了什么，改代码绕不过去。`go vet`、交叉编译到 arm64、`gui/backend/soft` 离屏渲染都不受影响，只有真正开窗口不行。

想看到窗口，三条路：

- 换 Apple Silicon 的 Mac（本 demo 就是按 v0.101 写的，直接能跑）
- 换 Linux（X11）或 Windows，已在 Ubuntu 22.04 上验证过
- 把依赖降到 **v0.98.0** 及更早：那时的 macOS 后端是 cgo + Objective-C，Intel Mac 能编译能跑，但组件和 API 与 v0.101 有出入，代码要改

## 简介

一个窗口，左边是目录，右边是这一组的内置组件：文本、按钮、选择、输入、展示、数据、图形、容器，八组轮流看一遍，就是 go-gui 的组件清单。

点目录切换分组，组件都是活的：开关能拨、滑块能拖、标签页能切、树能展开。

## 快速开始

### 环境要求

- Go 1.26+
- macOS 需要 Apple Silicon（Intel Mac 见开头说明）

### 运行

```bash
# 下载依赖
go mod download

# 编译并运行
go run .
```

## 注意事项

- **左边是切换分组，不是滚动定位**。八个分组一次只画一组，右侧内容区仍然可以滚动，日期选择器那组比窗口高。这样点目录的行为是确定的，不用算偏移量。
- **没有 Textarea**。go-gui 的多行文本就是 `gui.Input` 加上 `Mode: gui.InputMultiline`，「输入」组里的 `Multiline` 就是它。要滚动必须给 `ID`，滚动位置以这个 ID 为键。
- **不少 Cfg 没有 `Width`**。`Select` 和 `Combobox` 用 `MinWidth`，`ListBox` 用 `MinWidth`，`TabControl` 连宽高都没有，只能套一层固定尺寸的盒子。写的时候容易照着别的组件乱填字段。
- **`NumericInput` 只给 `Value` 不显示**。它要的是 `Text`，`Value` 是内部换算用的。
- **菜单、对话框、命令面板不在这个画廊里**。`Menubar`、`ContextMenu`、`CommandPalette`、`Form`、原生的打开/保存对话框，还有系统托盘，都是窗口级或应用级的能力，画在一个格子里看不出效果。托盘单独做了一个 demo。
- **没画进来的还有**：`ColorPicker` 一族（色轮、色板、色道滑块）、`DockLayout`、`Splitter`、`VirtualList`、`DataGrid`、`OverflowPanel`、`FlipPanel`、`DrawCanvas`、`DatePickerRoller`、`CommandButton`。它们要么需要一块足够大的区域才看得出效果，要么得配合别的东西才有意义，硬塞进一行里反而看不清。
- 日历控件跟随系统 locale，英文环境里显示 `December 2026`。

## 教程

1. **框架是「每帧重建」的**

   go-gui 没有「改某个控件」的 API。`SetView` 只登记一个函数，之后每帧都调用它，用当前状态重新拼出整棵视图树。所以状态放在 `WindowCfg.State` 里，视图里用 `gui.State[App](w)` 取出指针：

   ```go
   app := gui.State[App](w)
   t := gui.CurrentTheme()
   ```

   主题也从 `CurrentTheme()` 拿，组件配色跟着它走，切浅色/深色不用改代码。

2. **左目录 + 右内容**

   最外层是一个 `Row`：左边 `Width: 180` 的 `Column` 放八个按钮，右边 `Sizing: FillFill` 的 `Column` 放内容。目录项的点击只改一个字符串：

   ```go
   OnClick: func(ctx gui.EventCtx) {
       gui.State[App](ctx.Window).Section = id
   }
   ```

   下一帧 `gallery` 按这个字符串 `switch` 出对应的分组函数，选中的目录项换成 `ButtonPrimary`，其余是 `ButtonGhost`。

3. **一行组件怎么写**

   每个分组都是一串 `item`：左边 92 宽的标签列，右边是组件本身。标签列是 `Sizing: FixedFit`，宽度固定，所以组件永远从同一条竖线开始。

   ```go
   func item(t gui.Theme, label string, content gui.View) gui.View {
       return gui.Row(gui.ContainerCfg{
           Sizing: gui.FillFit,
           Spacing: gui.SpacingMedium,
           VAlign: gui.VAlignTop,
           Content: []gui.View{
               gui.Column(gui.ContainerCfg{Width: 92, Sizing: gui.FixedFit, Content: []gui.View{
                   gui.Text(gui.TextCfg{Text: label, TextStyle: t.TextStyleBodySmall}),
               }}),
               content,
           },
       })
   }
   ```

   `VAlign` 一定要 `Top`。用 `Middle` 时，行高按最高那一行算，列表、表格这类会自己撑高的组件和别人对不齐，看着像叠在一起。

4. **受控组件的值都在 App 里**

   开关、滑块、下拉、标签页、树、面包屑，都是「传值 + 回调」：值从 `App` 读，回调里写回 `App`。没有内部状态，也没有 `setState`。

   ```go
   gui.Toggle(gui.ToggleCfg{
       Label:    "同意条款",
       Selected: app.Check,
       OnClick: func(ctx gui.EventCtx) {
           gui.State[App](ctx.Window).Check = !app.Check
       },
   })
   ```

   `!app.Check` 里的 `app` 是这一帧取出的快照，取反再写回即可，不用先读一次状态。

5. **几个容易踩的 Cfg**

   - 分隔线不是独立组件，`gui.Separator(gui.SeparatorCfg{})` 就一条细线，放在「文本」组最后。
   - 表格用 `gui.TR` 装行、`gui.TH`/`gui.TD` 装单元格，表头就是第一行的 `TH`。
   - 富文本用 `gui.RTF` 包一层 `gui.RichText{Runs: ...}`，`gui.RichRun` 可以给每段单独设样式。
   - Markdown 是窗口方法 `w.Markdown(...)`，不是包级函数，因为它要缓存渲染结果。
   - 颜色用 `gui.ColorFromHexString` 解析，返回 `(Color, bool)`，不能直接写进 cfg 字面量，所以文件末尾有个 `blue()` 包一层。
   - `gui.Circle` 就是个宽高相等的 `Container`，不是专门的类型。

6. **想加一个组件怎么办**

   在对应分组的 `item` 列表里加一行：标签写组件名，右边 `gui.XXX(gui.XXXCfg{...})`。需要交互就在 `App` 里加一个字段，回调里写回去。分组本身不用动，`switch` 里已经接好了。
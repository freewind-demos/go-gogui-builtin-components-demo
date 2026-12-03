package main

import (
	// gui 是 go-gui 的核心包：窗口、控件、主题都在这里。
	"github.com/go-gui-org/go-gui/gui"
	// backend 负责创建系统窗口并跑事件循环。
	"github.com/go-gui-org/go-gui/gui/backend"
)

// App 是界面状态。受控组件（分段控件、开关、下拉…）的值都存在这里。
type App struct {
	Segment string   // 分段控件选中的值
	Check   bool     // 复选框是否勾选
	Switch  bool     // 开关是否打开
	Radio   bool     // 单选按钮是否选中
	Size    string   // 单选组选中的值
	Slider  float32  // 滑块的当前值
	Input   string   // 单行输入框的文字
	Note    string   // 多行输入框的文字
	City    string   // 下拉框选中的城市
	Lang    string   // 组合框选中的语言
	ListSel []string // 列表里被选中的项
	Tab     string   // 当前标签页
	Crumb   string   // 面包屑选中的层级
	Open    bool     // 展开面板是否打开
	Section string   // 当前显示的分组
}

func main() {
	// 深色主题，组件在深色底上层次更清楚。
	gui.SetTheme(gui.ThemeDark)

	w := gui.NewWindow(gui.WindowCfg{
		// 所有示例组件的状态都放进这个结构体。
		State: &App{
			Segment: "周",
			Switch:  true,
			Size:    "中",
			Slider:  40,
			City:    "上海",
			Lang:    "Go",
			Tab:     "tab-1",
			Crumb:   "docs",
			Section: "text",
		},
		// 窗口标题。
		Title: "go-gui - 内置组件总览",
		// 尺寸给得宽一点，左边导航加右边组件列表刚好放得下。
		Width:  1080,
		Height: 780,
		// OnInit 只跑一次，把视图函数交给窗口。
		OnInit: func(w *gui.Window) {
			w.SetView(view)
		},
	})

	// 进入事件循环。
	backend.Run(w)
}

// view 每帧调用一次，用当前状态重新拼出整个界面。
func view(w *gui.Window) gui.View {
	// 取出状态和主题。
	app := gui.State[App](w)
	t := gui.CurrentTheme()

	// 左右两栏：左边是固定的目录，右边是可滚动的组件区。
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFill,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			// 左侧目录。
			sidebar(t, app),
			// 右侧组件列表。
			gallery(w, t, app),
		},
	})
}

// sidebar 是左侧固定宽度的目录，点一项就切换右侧显示的分组。
func sidebar(t gui.Theme, app *App) gui.View {
	return gui.Column(gui.ContainerCfg{
		// 固定宽度、全高。
		ID:      "sidebar",
		Width:   180,
		Sizing:  gui.FixedFill,
		Padding: gui.PaddingMedium,
		Spacing: gui.SpacingSmall,
		// 面板底色，和右侧内容区区分开。
		Color: t.ColorPanel,
		Content: []gui.View{
			// 目录标题。
			gui.Text(gui.TextCfg{Text: "组件", TextStyle: t.TextStyleTitle}),
			// 每个按钮切换一个分组，选中的那个用主色填充。
			navItem(t, "文本", "text", app.Section),
			navItem(t, "按钮", "button", app.Section),
			navItem(t, "选择", "choice", app.Section),
			navItem(t, "输入", "input", app.Section),
			navItem(t, "展示", "display", app.Section),
			navItem(t, "数据", "data", app.Section),
			navItem(t, "图形", "graphics", app.Section),
			navItem(t, "容器", "container", app.Section),
		},
	})
}

// navItem 是一个目录项：点击后把 App.Section 换成对应的分组。
func navItem(t gui.Theme, label, id, current string) gui.View {
	// 当前分组用实心按钮，其余用幽灵按钮。
	variant := gui.ButtonGhost
	if id == current {
		variant = gui.ButtonPrimary
	}
	return gui.Button(gui.ButtonCfg{
		Label:   label,
		Variant: variant,
		Sizing:  gui.FillFit,
		OnClick: func(ctx gui.EventCtx) {
			// 只改状态，下一帧整个界面按新分组重建。
			gui.State[App](ctx.Window).Section = id
		},
	})
}

// gallery 是右侧内容区：一次只显示一个分组，内容高了可以滚动。
func gallery(w *gui.Window, t gui.Theme, app *App) gui.View {
	// 按当前分组挑一个生成函数。
	var body gui.View
	switch app.Section {
	case "button":
		body = buttonSection(t, app)
	case "choice":
		body = choiceSection(t, app)
	case "input":
		body = inputSection(t, app)
	case "display":
		body = displaySection(w, t)
	case "data":
		body = dataSection(t, app)
	case "graphics":
		body = graphicsSection(t)
	case "container":
		body = containerSection(t, app)
	default:
		body = textSection(w, t)
	}

	return gui.Column(gui.ContainerCfg{
		// 滚动状态以这个 id 为键。
		ID: "gallery",
		// 占满剩余宽度和高度。
		Sizing: gui.FillFill,
		// 开启滚动：日期选择器这类分组比窗口高。
		Scrollable: true,
		Padding:    gui.PaddingLarge,
		Spacing:    gui.SpacingLarge,
		Color:      t.ColorBackground,
		// 只放当前分组。
		Content: []gui.View{body},
	})
}

// section 是「标题 + 卡片」的分组容器。
func section(t gui.Theme, title string, rows []gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingMedium,
		Content: []gui.View{
			// 分组标题。
			gui.Text(gui.TextCfg{Text: title, TextStyle: t.TextStyleTitle}),
			// 卡片：一块圆角面板，把这一组组件包起来。
			gui.Column(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Padding: gui.PaddingMedium,
				Spacing: gui.SpacingMedium,
				Color:   t.ColorPanel,
				Radius:  gui.RadiusMedium,
				Content: rows,
			}),
		},
	})
}

// item 是一行组件：左边固定宽度的名字，右边是组件本身。
func item(t gui.Theme, label string, content gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingMedium,
		VAlign:     gui.VAlignTop,
		Content: []gui.View{
			// 名字列固定 92 宽，保证每行的组件左对齐。
			gui.Column(gui.ContainerCfg{
				Width:      92,
				Sizing:     gui.FixedFit,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: label, TextStyle: t.TextStyleBodySmall}),
				},
			}),
			// 组件本体。
			content,
		},
	})
}

// inline 把几个组件横着排在一行里。
func inline(children ...gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingSmall,
		VAlign:     gui.VAlignMiddle,
		Content:    children,
	})
}

// blue 返回演示用的品牌蓝，解析失败时退回零值颜色。
func blue() gui.Color {
	c, _ := gui.ColorFromHexString("#3B82F6")
	return c
}

// boxed 给没有宽高字段的组件套一个固定尺寸的盒子。
func boxed(width, height float32, content gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FixedFixed,
		Width:      width,
		Height:     height,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content:    []gui.View{content},
	})
}

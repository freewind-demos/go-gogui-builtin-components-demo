package main

import (
	// time 用给日期输入框的默认值。
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

// textSection 是「文本」分组：文字的几种层级、徽标、富文本和 Markdown。
func textSection(w *gui.Window, t gui.Theme) gui.View {
	return section(t, "文本", []gui.View{
		// 主题自带的四级文字样式。
		item(t, "Display", gui.Text(gui.TextCfg{Text: "显示级标题", TextStyle: t.TextStyleDisplay})),
		item(t, "Title", gui.Text(gui.TextCfg{Text: "标题", TextStyle: t.TextStyleTitle})),
		item(t, "Body", gui.Text(gui.TextCfg{Text: "正文，默认字重。", TextStyle: t.TextStyleBody})),
		item(t, "Code", gui.Text(gui.TextCfg{Text: "func main() {}", TextStyle: t.TextStyleCode})),
		// 徽标：数字、封顶数字、纯圆点三种形态。
		item(t, "Badge", inline(
			gui.Badge(gui.BadgeCfg{Label: "6"}),
			gui.Badge(gui.BadgeCfg{Label: "120", Max: 99}),
			gui.Badge(gui.BadgeCfg{Dot: true}),
		)),
		// 富文本：同一行里混排不同样式。
		item(t, "RTF", gui.RTF(gui.RTFCfg{
			RichText: gui.RichText{Runs: []gui.RichTextRun{
				gui.RichRun("粗体 ", t.TextStyleBody.Bold()),
				gui.RichRun("斜体 ", t.TextStyleBody.Italic()),
				gui.RichRun("普通", t.TextStyleBody),
			}},
		})),
		// Markdown 是窗口级方法，直接给源码就行。
		item(t, "Markdown", w.Markdown(gui.MarkdownCfg{
			Source: "**Markdown** 里可以放 `行内代码`，也可以放列表：\n\n- 第一项\n- 第二项",
			Style:  gui.DefaultMarkdownStyle(),
			Mode:   gui.Some(gui.TextModeWrap),
		})),
		// 分隔线属于文本分组：它只是一条细线。
		gui.Separator(gui.SeparatorCfg{}),
	})
}

// buttonSection 是「按钮」分组：四种层级、文本按钮、分段控件。
func buttonSection(t gui.Theme, app *App) gui.View {
	return section(t, "按钮", []gui.View{
		// 同一个 Button，用 Variant 换层级。
		item(t, "Button", inline(
			gui.Button(gui.ButtonCfg{Label: "普通"}),
			gui.Button(gui.ButtonCfg{Label: "主要", Variant: gui.ButtonPrimary}),
			gui.Button(gui.ButtonCfg{Label: "危险", Variant: gui.ButtonDanger}),
			gui.Button(gui.ButtonCfg{Label: "幽灵", Variant: gui.ButtonGhost}),
			gui.Button(gui.ButtonCfg{Label: "禁用", Disabled: true}),
		)),
		// 文本按钮：去掉底板，只剩文字和悬停反馈。
		item(t, "TextButton", gui.TextButton("文本按钮", func(gui.EventCtx) {})),
		// 分段控件：一排互斥选项，选中值由状态决定。
		item(t, "Segmented", gui.SegmentedControl(gui.SegmentedControlCfg{
			Items: []string{"日", "周", "月"},
			Value: app.Segment,
			OnSelect: func(v string, ctx gui.EventCtx) {
				// 把选择写回状态，下一帧高亮就换了。
				gui.State[App](ctx.Window).Segment = v
			},
		})),
	})
}

// choiceSection 是「选择」分组：勾选、开关、单选、单选组、滑块。
func choiceSection(t gui.Theme, app *App) gui.View {
	return section(t, "选择", []gui.View{
		// 复选框形态的 Toggle。
		item(t, "Checkbox", gui.Toggle(gui.ToggleCfg{
			Label:    "同意条款",
			Selected: app.Check,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Check = !app.Check
			},
		})),
		// 开关形态的 Toggle：LabeledSwitch 是它的便捷写法。
		item(t, "Switch", gui.LabeledSwitch("gallery-switch", "启用通知", app.Switch, func(ctx gui.EventCtx) {
			gui.State[App](ctx.Window).Switch = !app.Switch
		})),
		// 单个单选按钮。
		item(t, "Radio", gui.Radio(gui.RadioCfg{
			Label:    "选中我",
			Selected: app.Radio,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Radio = true
			},
		})),
		// 单选组：横排三个选项，只有一个能选中。
		item(t, "RadioGroup", gui.RadioButtonGroupRow(gui.RadioButtonGroupCfg{
			Items: []string{"小", "中", "大"},
			Value: app.Size,
			OnSelect: func(v string, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Size = v
			},
		})),
		// 滑块：0 到 100，步进 1。
		item(t, "Slider", gui.Slider(gui.SliderCfg{
			Value: app.Slider,
			Min:   0,
			Max:   100,
			Width: 240,
			OnChange: func(v float32, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Slider = v
			},
		})),
	})
}

// inputSection 是「输入」分组：单行、多行、数字、下拉、组合框、日期。
func inputSection(t gui.Theme, app *App) gui.View {
	return section(t, "输入", []gui.View{
		// 单行文本。
		item(t, "Input", gui.Input(gui.InputCfg{
			ID:          "gallery-input",
			Width:       240,
			Text:        app.Input,
			Placeholder: "单行输入",
			OnTextChanged: func(s string, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Input = s
			},
		})),
		// 多行文本：Mode 换成 InputMultiline，滚动要有 ID。
		item(t, "Multiline", gui.Input(gui.InputCfg{
			ID:          "gallery-note",
			Mode:        gui.InputMultiline,
			Scrollable:  true,
			Width:       320,
			Height:      84,
			Text:        app.Note,
			Placeholder: "多行输入",
			OnTextChanged: func(s string, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Note = s
			},
		})),
		// 数字输入：带步进按钮和本地化格式。
		item(t, "Numeric", gui.NumericInput(gui.NumericInputCfg{
			ID:    "gallery-numeric",
			Width: 160,
			Text:  "3.14",
		})),
		// 下拉单选。
		item(t, "Select", gui.Select(gui.SelectCfg{
			ID:       "gallery-select",
			MinWidth: 200,
			Items:    []string{"北京", "上海", "西安"},
			Selected: []string{app.City},
			OnSelect: func(v []string, ctx gui.EventCtx) {
				if len(v) > 0 {
					gui.State[App](ctx.Window).City = v[0]
				}
			},
		})),
		// 组合框：可以输入，也可以从列表里挑。
		item(t, "Combobox", gui.Combobox(gui.ComboboxCfg{
			ID:       "gallery-combo",
			MinWidth: 200,
			Items:    []string{"Go", "Rust", "Swift"},
			Value:    app.Lang,
			OnSelect: func(v string, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Lang = v
			},
		})),
		// 日期选择器：一整个月历。
		item(t, "DatePicker", gui.DatePicker(gui.DatePickerCfg{
			ID:    "gallery-calendar",
			Dates: []time.Time{time.Now()},
		})),
		// 日期输入：点击展开日历。
		item(t, "InputDate", gui.InputDate(gui.InputDateCfg{
			ID:    "gallery-date",
			Width: 180,
			Date:  time.Now(),
		})),
	})
}

// displaySection 是「展示」分组：进度、骨架、转圈、呼吸灯、提示、图形。
func displaySection(w *gui.Window, t gui.Theme) gui.View {
	return section(t, "展示", []gui.View{
		// 进度条：Percent 是 0..1。
		item(t, "Progress", gui.ProgressBar(gui.ProgressBarCfg{
			Percent:  0.62,
			TextShow: true,
			Width:    260,
		})),
		// 骨架屏：加载中的占位块。
		item(t, "Skeleton", gui.Skeleton(gui.SkeletonCfg{
			Width:  220,
			Height: 14,
		})),
		// SVG 转圈动画。
		item(t, "Spinner", gui.SvgSpinner(gui.SvgSpinnerCfg{
			Width:  28,
			Height: 28,
		})),
		// 数学曲线转圈：比 SvgSpinner 更有装饰性的加载指示。
		item(t, "MathSpin", gui.MathSpinner(gui.MathSpinnerCfg{
			ID:   "gallery-math",
			Size: 28,
		}, w)),
		// 思考球：AI 场景里表示「正在想」的动画。
		item(t, "Orb", gui.ThinkingOrb(gui.ThinkingOrbCfg{
			ID: "gallery-orb",
		})),
		// 呼吸灯：两段文字交替闪烁。
		item(t, "Pulsar", gui.Pulsar(gui.PulsarCfg{
			Text1: "运行中",
			Text2: "已停止",
		}, w)),
		// 提示气泡：鼠标悬停时浮出。
		item(t, "Tooltip", gui.WithTooltip(w, gui.WithTooltipCfg{
			Text:    "悬停才出现的提示",
			Content: []gui.View{gui.Button(gui.ButtonCfg{Label: "悬停我"})},
		})),
		// 位图：显示 assets/sample.png。
		item(t, "Image", gui.Image(gui.ImageCfg{
			Src:    "assets/sample.png",
			Width:  44,
			Height: 44,
		})),
		// 矢量图：一段内联 SVG。
		item(t, "Svg", gui.Svg(gui.SvgCfg{
			SvgData: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">` +
				`<circle cx="16" cy="16" r="13" fill="#3B82F6"/>` +
				`<rect x="9" y="14" width="14" height="4" fill="#FFFFFF"/></svg>`,
			Width:  32,
			Height: 32,
		})),
		// 色块：带棋盘格背景，能看出透明度。
		item(t, "Swatch", gui.ColorSwatch(gui.ColorSwatchCfg{
			ID:     "gallery-swatch",
			Width:  44,
			Height: 28,
			Color:  blue(),
		})),
		// 主题选择器：切换深色/浅色。
		item(t, "ThemePicker", gui.ThemePicker(gui.ThemePickerCfg{
			ID:        "gallery-theme",
			Focusable: true,
		})),
	})
}

// dataSection 是「数据」分组：列表、表格、树、标签页。
func dataSection(t gui.Theme, app *App) gui.View {
	return section(t, "数据", []gui.View{
		// 列表：可滚动，选中项由状态决定。
		item(t, "ListBox", gui.ListBox(gui.ListBoxCfg{
			ID:          "gallery-list",
			MinWidth:    240,
			Items:       []string{"列表 1", "列表 2", "列表 3", "列表 4"},
			SelectedIDs: app.ListSel,
			OnSelect: func(ids []string, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).ListSel = ids
			},
		})),
		// 表格：第一行用 TH 当时表头。
		item(t, "Table", gui.Table(gui.TableCfg{
			ID:          "gallery-table",
			Width:       380,
			BorderStyle: gui.TableBorderHorizontal,
			SizeBorder:  1,
			Data: []gui.TableRowCfg{
				gui.TR([]gui.TableCellCfg{gui.TH("组件"), gui.TH("分类")}),
				gui.TR([]gui.TableCellCfg{gui.TD("Button"), gui.TD("按钮")}),
				gui.TR([]gui.TableCellCfg{gui.TD("Select"), gui.TD("输入")}),
				gui.TR([]gui.TableCellCfg{gui.TD("Table"), gui.TD("数据")}),
			},
		})),
		// 树：层级结构，默认全部展开。
		item(t, "Tree", gui.Tree(gui.TreeCfg{
			ID:    "gallery-tree",
			Width: 260,
			Nodes: []gui.TreeNodeCfg{
				{ID: "gui", Text: "gui", Nodes: []gui.TreeNodeCfg{
					{ID: "gui-widget", Text: "widget"},
					{ID: "gui-layout", Text: "layout"},
				}},
				{ID: "backend", Text: "backend"},
			},
		})),
		// 标签页：每个页签自带内容。
		item(t, "Tabs", boxed(380, 132, gui.TabControl(gui.TabControlCfg{
			ID:       "gallery-tabs",
			Selected: app.Tab,
			Items: []gui.TabItemCfg{
				{ID: "tab-1", Label: "第一页", Content: []gui.View{
					gui.Text(gui.TextCfg{Text: "第一页的内容", TextStyle: t.TextStyleBody}),
				}},
				{ID: "tab-2", Label: "第二页", Content: []gui.View{
					gui.Text(gui.TextCfg{Text: "第二页的内容", TextStyle: t.TextStyleBody}),
				}},
			},
			OnSelect: func(id string, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Tab = id
			},
		}))),
	})
}

// containerSection 是「容器」分组：面包屑、展开面板。
func containerSection(t gui.Theme, app *App) gui.View {
	return section(t, "容器", []gui.View{
		// 面包屑：一层层往下走。
		item(t, "Breadcrumb", gui.Breadcrumb(gui.BreadcrumbCfg{
			ID:       "gallery-crumb",
			Selected: app.Crumb,
			Items: []gui.BreadcrumbItemCfg{
				{ID: "home", Label: "首页"},
				{ID: "docs", Label: "文档"},
				{ID: "api", Label: "API"},
			},
			OnSelect: func(id string, ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Crumb = id
			},
		})),
		// 展开面板：标题常驻，内容可折叠。
		item(t, "ExpandPanel", gui.ExpandPanel(gui.ExpandPanelCfg{
			ID: "gallery-expand",
			Head: gui.Text(gui.TextCfg{
				Text:      "点我展开",
				TextStyle: t.TextStyleBody,
			}),
			Content: gui.Text(gui.TextCfg{
				Text:      "面板里的内容面板里的内容面板里的内容",
				TextStyle: t.TextStyleBodySmall,
			}),
			Open: app.Open,
			OnToggle: func(ctx gui.EventCtx) {
				gui.State[App](ctx.Window).Open = !app.Open
			},
		})),
	})
}

// graphicsSection 是「图形」分组：矩形、圆、旋转、层叠。
func graphicsSection(t gui.Theme) gui.View {
	return section(t, "图形", []gui.View{
		// 矩形：最基础的填充块，可以带圆角。
		item(t, "Rectangle", gui.Rectangle(gui.RectangleCfg{
			Width:  140,
			Height: 48,
			Radius: 10,
			Color:  blue(),
		})),
		// 圆：容器的一种，宽高相等就是正圆。
		item(t, "Circle", gui.Circle(gui.ContainerCfg{
			Width:  40,
			Height: 40,
			Color:  blue(),
		})),
		// 旋转：把一个方块顺时针转 90°，右上角的小蓝块会跟着转过去。
		item(t, "Rotated", gui.RotatedBox(gui.RotatedBoxCfg{
			QuarterTurns: 1,
			Content: gui.Stack(gui.ContainerCfg{
				Width:  56,
				Height: 56,
				Content: []gui.View{
					// 底色方块。
					gui.Rectangle(gui.RectangleCfg{Width: 56, Height: 56, Radius: 10, Color: t.ColorInterior}),
					// 右上角的小蓝点，用来看出旋转方向。
					gui.Column(gui.ContainerCfg{
						Width:   56,
						Height:  56,
						Padding: gui.NewPadding(6, 6, 0, 0),
						Content: []gui.View{
							gui.Row(gui.ContainerCfg{
								Content: []gui.View{
									gui.Rectangle(gui.RectangleCfg{Width: 16, Height: 16, Radius: 4, Color: blue()}),
								},
							}),
						},
					}),
				},
			}),
		})),
		// 层叠：两个矩形叠在一起，后一个盖在前一个上面。
		item(t, "Stack", gui.Stack(gui.ContainerCfg{
			Width:  180,
			Height: 64,
			Content: []gui.View{
				gui.Rectangle(gui.RectangleCfg{Width: 180, Height: 64, Radius: 12, Color: t.ColorInterior}),
				gui.Rectangle(gui.RectangleCfg{Width: 72, Height: 64, Radius: 12, Color: blue()}),
			},
		})),
	})
}

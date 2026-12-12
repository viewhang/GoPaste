package app

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	// themeClassic 使用经典面板与卡片外观
	themeClassic = iota
	// themeGlass 使用 Liquid Glass 材质
	themeGlass
)

// glassHeaderHeight 设置玻璃主题整块顶栏的高度
const glassHeaderHeight = 102

// glassPanelRowHeight 设置玻璃主题记录行的高度
const glassPanelRowHeight = 64

// panelRowHeight 返回当前主题的记录行高度
func (a *App) panelRowHeight() float32 {
	if a.settings.Theme == themeGlass {
		return glassPanelRowHeight
	}
	return panelRowHeight
}

// themeBackground 为玻璃主题绘制中性底色并透出系统毛玻璃
func (a *App) themeBackground(e ui.Element, p palette) {
	c := ui.Current()
	if a.settings.Theme == themeGlass {
		background := p.bg
		if c.Vibrancy().Peek() {
			background = background.Alpha(0.72)
		}
		e.Style(style.Background(background))
	}
}

// themeSurface 按主题绘制普通或带中性染色的玻璃容器
func (a *App) themeSurface(e ui.Element, background style.Color) ui.Element {
	if a.settings.Theme == themeGlass {
		return e.Material(glass.Glass{Tint: background.Alpha(0.35)})
	}
	return e.Style(style.Background(background))
}

// themeControl 统一透明主题表单控件的底色、描边与交互反馈
func (a *App) themeControl(e ui.Element) ui.Element {
	if a.settings.Theme != themeGlass {
		return e
	}
	p := pal()
	return e.Style(style.Background(p.control), style.BorderWidth(1), style.BorderColor(p.hair),
		style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.Border)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)), style.Focused(style.BorderColor(style.Palette.Focus)))
}

// themeSwitch 让玻璃开关跟随指针移动，松手时提交状态，取消拖动时还原
func (a *App) themeSwitch(on *ui.Signal[bool]) ui.Element {
	if a.settings.Theme != themeGlass {
		return ui.Switch(on, "")
	}
	c := ui.Current()
	t := currentTheme()
	sw := ui.SwitchBase(on).Style(style.Width(t.Space(9)), style.Height(t.Space(5)), style.Radius(t.Space(2.5)))
	knobWidth, inset := t.Space(5), t.Space(0.375)
	motion := ui.Animation{Duration: 140 * time.Millisecond}
	target := func(v bool) float32 {
		if v {
			return 1
		}
		return 0
	}
	knob := ui.NewAnimated(target(on.Peek()), motion)
	trackColor := ui.NewAnimated(knob.Peek(), motion)
	raised := ui.NewAnimated(0, motion)
	settle := func(v bool) { knob.Set(target(v)); trackColor.Set(target(v)) }
	ui.Watch(on.Get, func(v, _ bool) { settle(v) })
	commit := func(v bool) {
		if v != on.Peek() {
			on.Set(v)
			sw.SetChanged()
		}
	}
	var start, x float32
	var dragging bool
	sw.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			dragging = false
			start, x = knob.Peek(), ev.Window.X
			raised.Set(1)
		case ui.PointerMove:
			dx := ev.Window.X - x
			if !dragging && math.Abs(float64(dx)) < 2 {
				return
			}
			dragging = true
			if c.Direction() == ui.RightToLeft {
				dx = -dx
			}
			pos := max(0, min(1, start+dx/(sw.Bounds().W-knobWidth-2*inset)))
			knob.Jump(pos)
			trackColor.Set(target(pos >= 0.5))
		case ui.PointerRelease, ui.PointerCancel:
			if dragging && ev.Kind == ui.PointerRelease {
				commit(knob.Peek() >= 0.5)
				// 在控件外松手时不会收到点击，下一次键盘操作仍须可用
				c.Post(func() { dragging = false })
			} else {
				dragging = false
			}
			raised.Set(0)
			settle(on.Peek())
		}
	})
	// 自定义拖动已提交时跳过同一次释放对应的点击
	sw.OnClick(func() {
		if !dragging {
			commit(!on.Peek())
		}
		dragging = false
	})
	ui.Effect(func() {
		knob.Get()
		raised.Get()
		trackColor.Get()
		sw.FocusVisible()
		sw.Repaint()
	})
	sw.Draw(func(painter *ui.Painter, r ui.Rect) {
		pos, lift, trackPos := knob.Peek(), raised.Peek(), trackColor.Peek()
		t := painter.Theme()
		track := ui.Rect{X: r.X, Y: r.Y + t.Space(0.5), W: r.W, H: r.H - t.Space(1)}
		painter.Fill(track, t.Border.Mix(t.Accent, trackPos), track.H/2)
		if sw.FocusVisible() {
			painter.Border(track, t.Focus, 1, track.H/2)
		}
		at := pos
		if c.Direction() == ui.RightToLeft {
			at = 1 - at
		}
		width, height := knobWidth+lift*t.Space(3.5), track.H-2*inset+lift*t.Space(2.25)
		center := r.X + inset + knobWidth/2 + at*(r.W-knobWidth-2*inset)
		knob := ui.Rect{X: center - width/2, Y: r.Y + (r.H-height)/2, W: width, H: height}
		painter.Shadow(knob, height/2, 0, 1, 3, 0, style.RGBA(0, 0, 0, 0.25))
		opacity := float32(1)
		if lift > 0 && !painter.Preferences().ReduceTransparency {
			scale, radius := painter.Scale(), height/2
			painter.Effect(glass.Effect, knob, [4]float32{radius, radius, radius, radius}, 0.5*scale, [5][4]float32{
				{3 * scale, 1.5 * scale, 0.35, 1},
				{},
				{0, 1, 1, 1},
				{0, 1},
			})
			opacity = 1 - lift
		}
		painter.Fill(knob, style.RGB(255, 255, 255).Alpha(opacity), height/2)
	})
	return sw
}

// themeButton 使用统一控件底色绘制普通按钮并保留点击和禁用行为
func (a *App) themeButton(label string) ui.Element {
	return a.themeControl(ui.Button(label))
}

// themePrimaryButton 按主题绘制带强调色的主要操作按钮
func (a *App) themePrimaryButton(label string) ui.Element {
	button := ui.PrimaryButton(label)
	if a.settings.Theme == themeGlass {
		button.Material(glass.Glass{Tint: currentTheme().Accent, Interactive: true})
	}
	return button
}

// themeTextInput 使用统一底色并保留输入框的提交与焦点事件
func (a *App) themeTextInput(value *ui.Signal[string]) *ui.TextInputElement {
	if a.settings.Theme != themeGlass {
		return ui.TextInput(value)
	}
	t := currentTheme()
	input := ui.TextInputBase(value)
	a.themeControl(input.Style(style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius)))
	return input
}

// themeNumberInput 保留输入中的临时文本，仅提交有效数字，失焦时恢复格式
func (a *App) themeNumberInput(value *ui.Signal[float64], lo, hi, step float64, label string) ui.Element {
	t := currentTheme()
	border := t.Border
	if a.settings.Theme == themeGlass {
		border = pal().hair
	}
	group := ui.Row().Style(style.Align(style.Stretch), style.Width(t.Space(32)), style.NoShrink(true)).Role(ui.RoleGroup)
	decimals := 0
	if raw := strconv.FormatFloat(step, 'f', -1, 64); strings.Contains(raw, ".") {
		decimals = len(raw) - strings.IndexByte(raw, '.') - 1
	}
	format := func() string { return strconv.FormatFloat(value.Peek(), 'f', decimals, 64) }
	text := ui.NewSignal(format())
	commit := func(v float64) {
		factor := math.Pow10(decimals)
		v = math.Round(max(lo, min(hi, v))*factor) / factor
		if v != value.Peek() {
			value.Set(v)
			group.SetChanged()
		}
	}
	advance := func(delta float64) { commit(value.Peek() + delta); text.Set(format()) }
	group.Children(func() {
		ui.Box().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			input := ui.TextInputBase(text)
			input.OnChange(func() {
				if v, err := strconv.ParseFloat(strings.TrimSpace(text.Peek()), 64); err == nil && v >= lo && v <= hi {
					commit(v)
				}
			}).OnSubmit(func() { text.Set(format()) })
			input.OnFocus(func(in bool) {
				if !in {
					text.Set(format())
				}
			})
			input.OnShortcut(0, ui.KeyUp, func() { advance(step) }).OnShortcut(0, ui.KeyDown, func() { advance(-step) })
			input.Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(t.Space(1.5), t.Space(6)+1, t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius),
				style.Background(t.Surface), style.BorderWidth(1), style.BorderColor(border),
				style.Hover(style.BorderColor(t.Border.Mix(t.Text, 0.25))), style.Focused(style.BorderColor(t.Focus)))
			a.themeControl(input.Element)
			input.Label(label).Range(lo, hi, value).Step(step)
		})
		ui.Row().Style(style.Position(style.Absolute), style.Top(1), style.Bottom(1), style.Right(1), style.Width(t.Space(3.5)+1), style.Align(style.Stretch)).Children(func() {
			ui.Box().Style(style.Width(1), style.NoShrink(true), style.Background(border))
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				button := func(up bool) {
					radius := max(float32(0), t.Radius-1)
					b := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(0), style.Grow(1), style.Padding(0), style.Hover(style.Background(t.SurfaceHover)), style.Pressed(style.Background(t.SurfacePressed)))
					icon := icoChevron
					if up {
						icon = icoChevronUp
						b.Style(style.Radius(0, radius, 0, 0)).Label("Increase").Disabled(func() bool { return value.Get() >= hi }).OnClick(func() { advance(step) })
					} else {
						b.Style(style.Radius(0, 0, radius, 0)).Label("Decrease").Disabled(func() bool { return value.Get() <= lo }).OnClick(func() { advance(-step) })
					}
					b.DrawOver(func(p *ui.Painter, r ui.Rect) {
						color := t.Text
						if p.Disabled() {
							color = t.TextMuted
						}
						size := t.Space(2.5)
						p.Icon(icon, ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, color)
					})
				}
				button(true)
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(border))
				button(false)
			})
		})
	})
	return group
}

// themeSegmented 按选项实际宽度过渡玻璃滑块，跟随系统减少动态效果设置
func (a *App) themeSegmented(selected *ui.Signal[int], labels ...string) ui.Element {
	if a.settings.Theme != themeGlass {
		return ui.Segmented(selected, labels...).Element
	}
	c := ui.Current()
	t, p := currentTheme(), pal()
	parts := ui.SegmentedBase(selected)
	group := parts.Group.Style(style.Align(style.Stretch), style.Padding(t.Space(0.5)), style.Gap(t.Space(0.5)), style.Radius(t.Radius),
		style.Background(p.control), style.BorderWidth(1), style.BorderColor(p.hair))
	offsets, widths := make([]float32, len(labels)), make([]float32, len(labels))
	group.Children(func() {
		for i, label := range labels {
			widths[i] = c.ShapeText(label, style.SingleLine(true), 0).Width + t.Space(6)
			if i > 0 {
				offsets[i] = offsets[i-1] + widths[i-1] + t.Space(0.5)
			}
			segment := parts.Segment().Label(label).Style(style.Padding(t.Space(1), t.Space(3)), style.Radius(t.Radius-t.Space(0.5)),
				style.When(func() bool { return i != selected.Get() }, style.Hover(style.Background(t.SurfaceHover))))
			segment.Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
		}
	})
	motion := ui.Animation{Duration: 140 * time.Millisecond}
	left := ui.AnimateTo(func() float32 { return offsets[selected.Get()] }, motion)
	size := ui.AnimateTo(func() float32 { return widths[selected.Get()] }, motion)
	ui.Effect(func() { left.Get(); size.Get(); group.Repaint() })
	group.Draw(func(p *ui.Painter, r ui.Rect) {
		inset := t.Space(0.5) + 1
		offset, width := left.Peek(), size.Peek()
		x := r.X + inset + offset
		if c.Direction() == ui.RightToLeft {
			x = r.X + r.W - inset - offset - width
		}
		glass.Paint(p, ui.Rect{X: x, Y: r.Y + inset, W: width, H: r.H - inset*2}, t.Radius-t.Space(0.5), glass.Glass{Tint: p.Theme().Surface})
	})
	return group
}

// themeSelect 使用统一控件底色绘制下拉选择并保留选项浮层与键盘行为
func (a *App) themeSelect(selected *ui.Signal[string], options []string) ui.Element {
	if a.settings.Theme != themeGlass {
		return ui.Select(selected, options)
	}
	t := currentTheme()
	parts := ui.SelectBase(selected)
	trigger := parts.Trigger.Style(style.Padding(t.Space(1.5), t.Space(3.5)), style.Gap(t.Space(1.5)), style.Radius(t.Radius), style.Justify(style.SpaceBetween), style.MinWidth(t.Space(35)))
	a.themeControl(trigger)
	trigger.Children(func() {
		ui.Text(selected).Style(style.SingleLine(true))
		ui.Icon(icoChevron).Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5)), style.TextColor(t.TextMuted))
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(style.Margin(t.Space(1), 0, 0), style.Padding(t.Space(1)), style.Radius(t.Radius+2), style.BorderWidth(1), style.BorderColor(style.Transparent),
			style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)})).Material(glass.Glass{})
		ui.ScrollView().Style(style.MaxHeight(240), style.Shrink(1)).Children(func() {
			for _, option := range options {
				item := parts.Item(option).Label(option).Style(style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius), style.Focused(style.Background(t.Selection)))
				item.Children(func() { ui.Text(option).Style(style.SingleLine(true)) })
			}
		})
	})
	return trigger
}

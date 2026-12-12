package app

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"gopaste/internal/locales"
	"gopaste/internal/types"
)

// palette 定义两种主题共用并随系统明暗外观切换的语义色板
type palette struct {
	bg      s.Color
	chrome  s.Color
	surface s.Color
	// control 统一透明主题表单控件的中性底色
	control s.Color
	raised  s.Color
	hover   s.Color
	border  s.Color
	hair    s.Color
	shadow  s.Color

	text  s.Color
	muted s.Color
	faint s.Color

	accent     s.Color
	accentText s.Color
	accentSoft s.Color
	accentLine s.Color
	danger     s.Color
	warning    s.Color
	success    s.Color
}

// currentTheme 读取本次挂载的主题快照，外观变化由窗口的 appearance 统一处理
func currentTheme() *ui.Theme { return ui.Untrack(ui.Current().Theme) }

// pal 按系统明暗外观提供容器、边界、三级文字与交互状态颜色
func pal() palette {
	return paletteFor(currentTheme().Dark)
}

// paletteFor 计算指定系统外观下的全部语义色
func paletteFor(dark bool) palette {
	p := palette{}
	if dark {
		p.bg = s.Hex("#1c1c1e")
		p.chrome = s.Hex("#222225")
		p.surface = s.Hex("#29292c")
		p.hover = s.Hex("#303034")
		p.border = s.Hex("#3c3c43")
		p.hair = s.Hex("#35353b")
		p.shadow = s.RGBA(0, 0, 0, 0.5)
		p.text = s.Hex("#f2f2f5")
		p.muted = s.Hex("#b0b0b9")
		p.faint = s.Hex("#9e9ea8")
		p.accent = s.Hex("#6cb6ff")
		p.accentText = s.Hex("#101828")
		p.accentSoft = s.Hex("#24364d")
		p.danger = s.Hex("#ff8d87")
		p.warning = s.Hex("#e7ba71")
		p.success = s.Hex("#72d794")
	} else {
		p.bg = s.Hex("#f5f5f7")
		p.chrome = s.Hex("#ededf0")
		p.surface = s.Hex("#ffffff")
		p.hover = s.Hex("#eaecef")
		p.border = s.Hex("#dadae0")
		p.hair = s.Hex("#e3e4e8")
		p.shadow = s.RGBA(0, 0, 0, 0.16)
		p.text = s.Hex("#202124")
		p.muted = s.Hex("#575b65")
		p.faint = s.Hex("#666a73")
		p.accent = s.Hex("#0066d6")
		p.accentText = s.Hex("#ffffff")
		p.accentSoft = s.Hex("#e6effb")
		p.danger = s.Hex("#c73532")
		p.warning = s.Hex("#8a5c13")
		p.success = s.Hex("#247647")
	}
	p.raised = p.hover
	p.control = p.surface.Mix(p.bg, 0.4)
	p.accentLine = p.accent
	return p
}

// applyTheme 统一当前主题的控件配色、间距、圆角与焦点状态
func (a *App) applyTheme() {
	c := ui.Current()
	c.SetThemes(appTheme(ui.LightTheme()), appTheme(ui.DarkTheme()))
}

// appTheme 保留对应明暗外观的字体并应用统一配色
func appTheme(current *ui.Theme) *ui.Theme {
	p := paletteFor(current.Dark)
	t := *current
	t.Radius = 9
	t.Spacing = 4
	if t.FontSize <= 0 || t.FontSize > 14 {
		t.FontSize = 12.5
	}
	t.Background, t.Surface = p.bg, p.surface
	t.SurfaceHover, t.SurfacePressed = p.hover, p.hover.Mix(p.text, 0.06)
	t.Text, t.TextMuted, t.Border = p.text, p.muted, p.border
	t.Accent, t.AccentText = p.accent, p.accentText
	t.AccentHover, t.AccentPressed = p.accent.Mix(p.text, 0.08), p.accent.Mix(p.text, 0.16)
	t.Selection, t.Focus = p.accentSoft, p.accent
	t.Danger, t.Warning, t.Success = p.danger, p.warning, p.success
	t.Scrollbar = p.muted.Alpha(0.6)
	return &t
}

// kindLabel 按当前语言返回剪贴板内容类型名称
func kindLabel(k types.Kind) string {
	switch k {
	case types.KindImage:
		return locales.ImageKind()
	case types.KindLink:
		return locales.LinkKind()
	case types.KindColor:
		return locales.ColorKind()
	case types.KindFile:
		return locales.FileKind()
	default:
		return locales.TextKind()
	}
}

// tint mixes a color into the surface, for chips and icon tiles.
func tint(fg, bg s.Color, amount float32) s.Color {
	return bg.Mix(fg, amount)
}

// onColor returns black or white, whichever reads better on c.
func onColor(c s.Color) s.Color {
	lum := 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	if lum > 0.42 {
		return s.Hex("#1a1d26")
	}
	return s.Hex("#ffffff")
}

func linear(v uint8) float64 {
	f := float64(v) / 255
	if f <= 0.03928 {
		return f / 12.92
	}
	return math.Pow((f+0.055)/1.055, 2.4)
}

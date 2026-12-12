package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"gopaste/internal/locales"
)

// hintDetails 显示可滚动和选择的完整操作反馈及文件夹授权入口
func (a *App) hintDetails(p palette) {
	c := ui.Current()
	ui.DialogBase(a.hintOpen, func(back, panel ui.Element) {
		back.Style(s.Background(s.RGBA(0, 0, 0, 0.12)))
		panel.Style(s.Width(func() float32 { return min(480, c.Size().Get().Width-24) }), s.MaxHeight(func() float32 { return c.Size().Get().Height - 16 }), s.Padding(16), s.Gap(12), s.Radius(12), s.Background(p.surface), s.BorderWidth(1), s.BorderColor(p.border), s.Shadow(s.BoxShadow{Y: 12, Blur: 34, Color: p.shadow}))
		a.themeSurface(panel, p.surface)
		if a.settings.Theme == themeGlass {
			panel.Style(s.BorderColor(s.Transparent))
		}
		ui.Text(locales.OperationDetails()).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(p.text))
		ui.ScrollView().Style(s.Shrink(1), s.MaxHeight(func() float32 { return c.Size().Get().Height - 126 })).Children(func() {
			ui.Text(a.hintFlash).Selectable().Style(s.FontSize(12), s.TextColor(p.text))
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			a.themeButton(locales.Done()).Disabled(a.choosingPasteFolder).OnClick(func() {
				a.hintOpen.Set(false)
			})
			if a.fileAuthorization != nil {
				ui.PrimaryButton(locales.AuthorizeFolder()).Disabled(a.choosingPasteFolder).OnClick(a.authorizePasteFolder)
			}
		})
	})
}

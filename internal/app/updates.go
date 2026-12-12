package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"gopaste/internal/locales"
)

// settingsUpdates 显示当前版本、更新镜像与自动下载安装偏好
func (a *App) settingsUpdates(p palette) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		a.card(p).Children(func() {
			version := mygo.App.Version()
			if version == "" {
				version = locales.DevelopmentVersion()
			}
			settingRow(p, locales.CurrentVersion(), version, func() {
				a.themeButton(locales.CheckUpdates()).OnClick(func() {
					updater.CheckForUpdates()
				})
			})
			ui.Divider()
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Text(locales.UpdateMirror()).Style(s.FontSize(12.5), s.TextColor(p.text))
				ui.Row().Style(s.Gap(8)).Children(func() {
					a.themeTextInput(a.updateMirrorInput).Placeholder("https://example.com").OnSubmit(a.saveUpdateMirror).Style(s.Grow(1)).Label(locales.UpdateMirrorAddress())
					a.themeButton(locales.Save()).OnClick(a.saveUpdateMirror)
				})
				ui.Text(locales.UpdateMirrorHint()).Style(s.FontSize(11), s.TextColor(p.muted))
				ui.Show(func() bool { return a.updateMirrorError.Get() != "" }, func() {
					ui.Text(a.updateMirrorError).Style(s.FontSize(11), s.TextColor(p.danger))
				})
			})
			if !a.updatesEnabled {
				return
			}
			ui.Divider()
			ui.DynamicOn(a.updatesChanged.Get, func(_ int) {
				automatic := ui.NewSignal(updater.AutomaticChecks())
				settingRow(p, locales.AutoCheckUpdates(), "", func() {
					a.themeSwitch(automatic).Label(locales.AutoCheckUpdates()).OnChange(func() { updater.SetAutomaticChecks(automatic.Peek()) })
				})
				ui.Divider()
				download := ui.NewSignal(updater.AutomaticDownloads())
				settingRow(p, locales.AutoInstallUpdates(), "", func() {
					a.themeSwitch(download).Label(locales.AutoInstallUpdates()).Disabled(func() bool { return !automatic.Get() }).OnChange(func() { updater.SetAutomaticDownloads(download.Peek()) })
				})
				if last := updater.LastCheck(); !last.IsZero() {
					ui.Text(locales.LastUpdateCheck(last.Local())).Style(s.FontSize(11), s.TextColor(p.muted))
				}
			})
		})
	})
}

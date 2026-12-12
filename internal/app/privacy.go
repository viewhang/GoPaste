package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"gopaste/internal/locales"
	"gopaste/internal/native"
	"gopaste/internal/types"
)

// settingsPrivacy 显示排除应用及机密内容、空白文本与图片大小规则
func (a *App) settingsPrivacy(p palette) {
	ui.Column().Style(style.Gap(20)).Children(func() {
		a.settingsExcludedApps(p)
		ui.Column().Style(style.Gap(8)).Children(func() {
			sectionTitle(p, locales.OtherRules())
			a.card(p).Children(func() {
				a.settingSwitch(p, locales.ExcludeConfidential(), "", func(s *types.Settings) *bool { return &s.ExcludeConfidential })
				ui.Divider()
				a.settingSwitch(p, locales.ExcludeWhitespace(), "", func(s *types.Settings) *bool { return &s.ExcludeWhitespace })
				ui.Divider()
				settingRow(p, locales.ImageSizeLimit(), locales.ImageSizeLimitHint(), func() {
					limit := ui.NewSignal(float64(a.settings.ImageLimitMiB))
					a.themeNumberInput(limit, 0, 65536, 1, locales.ImageSizeLimit()).OnChange(func() { a.setSetting(func(s *types.Settings) { s.ImageLimitMiB = int(limit.Peek()) }) })
					ui.Text("MiB").Style(style.MarginStart(6), style.TextColor(p.muted))
				})
			})
		})
	})
}

// settingsExcludedApps 显示交替底色的应用单选列表与底部添加、移除按钮
func (a *App) settingsExcludedApps(p palette) {
	selected := ui.NewSignal("")
	apps := ui.NewMemoFunc(func() []types.ExcludedApp {
		a.preferences.Get()
		installed := a.installedApps.Get()
		var apps []types.ExcludedApp
		for _, app := range a.settings.ExcludedApps {
			if app.Path = excludedAppPath(app, installed); app.Path != "" {
				apps = append(apps, app)
			}
		}
		return apps
	}, slices.Equal[[]types.ExcludedApp])
	ui.Column().Style(style.Gap(8)).Children(func() {
		sectionTitle(p, locales.ExcludedApps())
		box := ui.Column().Style(style.Radius(8), style.BorderWidth(1), style.BorderColor(p.border), style.Background(p.bg), style.Overflow(style.Clip))
		box.Children(func() {
			ui.List(apps.Get, func(app types.ExcludedApp) string { return app.ID }, func(app types.ExcludedApp, r ui.ListRow) {
				row := ui.Row().Style(style.Height(28), style.Padding(0, 10), style.Gap(8), style.Align(style.Center), style.TextColor(p.text), style.Background(func() style.Color {
					if r.Selected() {
						return p.accentSoft
					}
					if r.Index()%2 == 1 {
						return p.text.Alpha(0.035)
					}
					return style.Transparent
				}))
				row.Children(func() {
					if icon := a.fileIcon(app.Path); icon != nil {
						ui.Image(icon).Fit(ui.Contain).Style(style.Width(18), style.Height(18))
					}
					ui.Text(app.Name).Style(style.Grow(1), style.MaxLines(1), style.Ellipsis("…"), style.FontSize(12.5))
				})
			}).Select(selected).RowLabel(func(app types.ExcludedApp) string { return app.Name }).RowHeight(28).Style(style.Height(func() float32 { return float32(clampInt(len(apps.Get()), 3, 7)) * 28 })).Label(locales.ExcludedApps())
			ui.Box().Style(style.Height(1), style.Background(p.border))
			ui.Row().Style(style.Height(28), style.Padding(2, 4), style.Align(style.Center), style.Background(p.text.Alpha(0.035))).Role(ui.RoleToolbar).Children(func() {
				button := func(symbol string) ui.Element {
					b := ui.ButtonBase().Style(style.Width(26), style.Height(24), style.Padding(0), style.Radius(3), style.TextColor(p.muted), style.Hover(style.Background(p.hover)))
					b.Children(func() { ui.Text(symbol).Style(style.FontSize(18)) })
					return b
				}
				button("+").Label(locales.AddExcludedApp()).Tooltip(locales.AddExcludedApp()).Disabled(a.choosingExcludedApps).OnClick(a.chooseExcludedApps)
				ui.Box().Style(style.Width(1), style.Height(16), style.Margin(0, 3), style.Background(p.border))
				label := func() string {
					id := selected.Get()
					for _, app := range apps.Get() {
						if app.ID == id {
							return locales.RemoveExcludedApp(app.Name)
						}
					}
					return locales.RemoveExcludedApp(locales.AppFilter())
				}
				button("−").Label(label).Tooltip(label).Disabled(func() bool { return selected.Get() == "" }).OnClick(func() {
					id := selected.Peek()
					selected.Set("")
					a.setSetting(func(s *types.Settings) {
						s.ExcludedApps = slices.DeleteFunc(slices.Clone(s.ExcludedApps), func(app types.ExcludedApp) bool { return app.ID == id })
					})
				})
			})
		})
	})
}

// loadInstalledApps 在后台读取本机应用列表并在主线程更新设置界面
func (a *App) loadInstalledApps() {
	win := a.setWin
	go func() {
		apps, err := mygo.Shell.InstalledApps()
		if err != nil {
			mygo.Dialog.Error(locales.LoadAppsFailed(), err.Error())
			return
		}
		win.Update(func() { a.installedApps.Set(apps) })
	}()
}

// excludedAppPath 返回已安装排除应用的位置以显示应用与系统图标
func excludedAppPath(app types.ExcludedApp, installed []mygo.InstalledApp) string {
	if app.Path != "" {
		if _, err := os.Stat(app.Path); err == nil {
			return app.Path
		}
		return ""
	}
	for _, candidate := range installed {
		if strings.EqualFold(candidate.ID, app.ID) || !isDarwin &&
			(strings.EqualFold(filepath.Base(candidate.ID), app.ID) || strings.EqualFold(candidate.Name, app.Name)) {
			return candidate.Path
		}
	}
	return ""
}

// chooseExcludedApps 异步打开系统选择器并在主线程保存所选应用
func (a *App) chooseExcludedApps() {
	win := a.setWin
	a.choosingExcludedApps.Set(true)
	go func() {
		paths, err := chooseApps(win)
		win.Update(func() {
			a.choosingExcludedApps.Set(false)
			if err == nil && len(paths) > 0 {
				err = a.addExcludedApps(paths)
			}
			if err != nil {
				go mygo.Dialog.Error(locales.AddExcludedAppFailed(), err.Error())
			}
		})
	}()
}

// addExcludedApps 读取所选应用标识与位置，去重后保存排除列表
func (a *App) addExcludedApps(paths []string) error {
	apps := slices.Clone(a.settings.ExcludedApps)
	for _, path := range paths {
		id, err := native.AppIdentifier(path)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		app := types.ExcludedApp{ID: id, Name: name, Path: path}
		if i := slices.IndexFunc(apps, func(existing types.ExcludedApp) bool { return strings.EqualFold(existing.ID, id) }); i >= 0 {
			apps[i] = app
		} else {
			apps = append(apps, app)
		}
	}
	if !slices.Equal(apps, a.settings.ExcludedApps) {
		a.setSetting(func(s *types.Settings) { s.ExcludedApps = apps })
	}
	return nil
}

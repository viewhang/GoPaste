package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"gopaste/internal/locales"
	"gopaste/internal/native"
)

// settingsLanguage 按保存的语言偏好显示选项并通过 MyGo 应用语言
func (a *App) settingsLanguage(p palette) {
	settingRow(p, locales.Language(), "", func() {
		languages := mygo.App.Languages()
		choices := []string{locales.FollowSystem()}
		for _, tag := range languages {
			choices = append(choices, i18n.Autonym(tag))
		}
		current := locales.FollowSystem()
		if native.LocaleOverride() != "" {
			current = i18n.Autonym(i18n.Locale())
		}
		selected := ui.NewSignal(current)
		a.themeSelect(selected, choices).Label(locales.Language()).OnChange(func() {
			tag := ""
			for i, choice := range choices[1:] {
				if selected.Peek() == choice {
					tag = languages[i]
					break
				}
			}
			mygo.App.SetLocale(tag)
		})
	})
}

// refreshLanguage 刷新托盘菜单与已打开窗口的本地化标题
func (a *App) refreshLanguage(string) {
	a.refreshTray()
	if a.setWin != nil {
		a.setWin.SetTitle(locales.SettingsTitle())
	}
}

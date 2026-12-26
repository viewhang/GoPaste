//go:build !darwin

package clip

import "github.com/egoist/mygo"

// watchClipboard 通过 MyGo 接收 Windows 等平台的原生剪贴板通知
func watchClipboard(_ int64, _ bool, changed func()) func() {
	return mygo.Clipboard.OnChanged(changed)
}

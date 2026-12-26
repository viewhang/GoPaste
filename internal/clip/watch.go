// Package clip watches the system clipboard and turns what the user copies
// into records.
package clip

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"gopaste/internal/detect"
	"gopaste/internal/native"
	"gopaste/internal/store"
	"gopaste/internal/types"
)

// Watcher 监听剪贴板变化并串行保存通过排除规则的新内容
type Watcher struct {
	st       *store.Store
	onChange func(*types.Record)
	onError  func(error)
	// wake 只合并待检查信号，采集线程始终读取当前剪贴板
	wake chan struct{}
	// stop 取消当前系统监听，退出后不再响应电源状态变化
	stop   func()
	closed bool
	// paused 由用户控制，休眠与锁屏独立于用户的暂停设置
	paused, suspended, locked bool

	mu    sync.Mutex
	last  int64
	icons map[string][]byte
	// iconOrder 与 iconBytes 按加入顺序限制采集器持有的来源图标
	iconOrder []string
	iconBytes int
	// done 在采集退出后关闭，同一采集器只启动一次
	done chan struct{}
}

// New 创建剪贴板采集器并在采集线程回调记录变化或保存错误
func New(st *store.Store, onChange func(*types.Record), onError func(error)) *Watcher {
	return &Watcher{
		st: st, onChange: onChange, onError: onError,
		wake: make(chan struct{}, 1), icons: map[string][]byte{},
	}
}

// Start 在主线程建立来源基线，取消后停止监听并通知采集结束
func (w *Watcher) Start(ctx context.Context) <-chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.done != nil {
		return w.done
	}
	w.done = make(chan struct{})
	w.last, _ = native.ClipboardSource()
	w.paused = w.st != nil && w.st.Settings().Paused
	w.watchLocked()

	go func() {
		defer close(w.done)
		for ctx.Err() == nil {
			select {
			case <-ctx.Done():
			case <-w.wake:
				w.poll(ctx)
			}
		}
		// Windows 注销监听可能需要主线程，释放锁后再等待
		w.mu.Lock()
		w.closed = true
		stop := w.stop
		w.stop = nil
		w.mu.Unlock()
		if stop != nil {
			stop()
		}
	}()
	return w.done
}

// watchLocked 在主线程持锁切换系统监听，不改变上一次处理过的变化计数
func (w *Watcher) watchLocked() {
	if w.stop != nil {
		w.stop()
		w.stop = nil
	}
	if w.done == nil || w.closed || w.paused || w.suspended {
		return
	}
	w.stop = watchClipboard(w.last, w.locked, w.Check)
	// 检查注册期间的变化，避免新监听将刚发生的复制作为初始状态
	if native.ChangeCount() != w.last {
		w.Check()
	}
}

// Check 请求立即检查剪贴板，系统回调和面板呼出都无需等待后台写库
func (w *Watcher) Check() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// SetPaused 只在用户恢复记录时重置基线，跳过暂停期间的复制
func (w *Watcher) SetPaused(paused bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.paused == paused || w.done == nil {
		return
	}
	w.paused = paused
	if !paused {
		w.last = native.ChangeCount()
	}
	w.watchLocked()
}

// SetSuspended 休眠时停止监听，唤醒后保留上次计数并立即检查
func (w *Watcher) SetSuspended(suspended bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.suspended != suspended {
		w.suspended = suspended
		w.watchLocked()
	} else if !suspended {
		w.Check()
	}
}

// SetLocked 切换 macOS 锁屏检测间隔，切换前后沿用同一条采集基线
func (w *Watcher) SetLocked(locked bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.locked != locked {
		w.locked = locked
		w.watchLocked()
	}
}

// poll 串行处理采集结果和存储错误
func (w *Watcher) poll(ctx context.Context) {
	rec, err := w.captureClipboard(ctx)
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		if w.onError != nil {
			w.onError(err)
		}
		return
	}
	if rec == nil {
		return
	}
	if w.onChange != nil {
		w.onChange(rec)
	}
}

// captureClipboard 在主线程读取同一次剪贴板变化的来源与内容快照
func (w *Watcher) captureClipboard(ctx context.Context) (*types.Record, error) {
	var data transfer.Data
	var app native.App
	var err error
	mygo.RunOnMain(func() {
		// 直接使用来源快照中的变化计数去重，避免跨线程重复查询
		w.mu.Lock()
		if ctx.Err() != nil || w.paused || w.suspended {
			w.mu.Unlock()
			return
		}
		change, source := native.ClipboardSource()
		if change == w.last {
			w.mu.Unlock()
			return
		}
		w.last = change
		w.mu.Unlock()
		app = source
		formats := mygo.Clipboard.Formats()
		settings := w.st.Settings()
		if settings.Paused || excludedClipboard(formats, app, settings) {
			return
		}
		if containsFormat(formats, transfer.FileList) {
			data, err = mygo.Clipboard.Read(transfer.FileList, transfer.URIList)
		} else {
			data, err = mygo.Clipboard.Read(transfer.URIList, transfer.Text, transfer.HTML, transfer.Markdown, transfer.PNG,
				ownClipboardFormat, "org.nspasteboard.ConcealedType", "ExcludeClipboardContentFromMonitorProcessing")
		}
		if native.ChangeCount() != change {
			w.Check()
			data, err = transfer.Data{}, nil
		}
	})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if errors.Is(err, mygo.ErrClipboardChanged) || errors.Is(err, transfer.ErrFormat) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data.Items()) == 0 {
		return nil, nil
	}
	return w.capture(data, app)
}

// capture 应用排除规则、校验 PNG 并保存原始内容与来源图标
func (w *Watcher) capture(data transfer.Data, app native.App) (*types.Record, error) {
	settings := w.st.Settings()
	if settings.Paused || excludedClipboard(data.Formats(), app, settings) {
		return nil, nil
	}
	rec, image, err := w.build(data)
	if err != nil {
		return nil, err
	}
	if rec == nil || excludedContent(rec, settings) {
		return nil, nil
	}
	if len(image) > 0 {
		if _, err := detect.DecodePNG(image); err != nil {
			return nil, err
		}
		rec.PNGValidated = true
	}
	icon := w.fillSource(rec, app)
	saved, _, err := w.st.Capture(rec, image, icon)
	return saved, err
}

// excludedClipboard 判断本次内容是否来自自身写入、排除应用或已启用的机密规则
func excludedClipboard(formats []transfer.Format, app native.App, settings types.Settings) bool {
	return containsFormat(formats, ownClipboardFormat) || excludedApp(app.ID, settings.ExcludedApps) ||
		settings.ExcludeConfidential && confidentialContent(formats)
}

// excludedContent 按空白文本规则与已启用的图片大小上限判断是否跳过记录
func excludedContent(rec *types.Record, settings types.Settings) bool {
	switch rec.Kind {
	case types.KindImage:
		return settings.ImageLimitMiB > 0 && rec.Bytes > int64(settings.ImageLimitMiB)<<20
	case types.KindText:
		return settings.ExcludeWhitespace && strings.TrimSpace(rec.Text) == "" && detect.HTMLText(rec.HTML) == ""
	}
	return false
}

// confidentialContent 判断剪贴板是否包含 macOS 或 Windows 的机密内容标记
func confidentialContent(formats []transfer.Format) bool {
	return containsFormat(formats, "org.nspasteboard.ConcealedType") ||
		containsFormat(formats, "ExcludeClipboardContentFromMonitorProcessing")
}

// excludedApp 按应用标识判断来源是否位于用户的排除列表
func excludedApp(appID string, apps []types.ExcludedApp) bool {
	for _, app := range apps {
		if strings.EqualFold(appID, app.ID) {
			return true
		}
	}
	return false
}

// build 从内容快照生成记录并保留原始文本、HTML 与图片字节
func (w *Watcher) build(data transfer.Data) (*types.Record, []byte, error) {
	// Files first: copying files in Finder or Explorer also offers their
	// names as text, and an image preview on some sources.
	if paths, err := data.Files(); err == nil && len(paths) > 0 {
		return w.buildFiles(paths), nil, nil
	}

	formats := data.Formats()
	hasPNG := containsFormat(formats, transfer.PNG)
	hasHTML := containsFormat(formats, transfer.HTML)
	hasText := containsFormat(formats, transfer.Text) || containsFormat(formats, transfer.Markdown)

	if !hasPNG && !hasHTML && !hasText {
		return nil, nil, nil
	}

	var htmlStr, text string
	if hasHTML {
		if b, err := data.Read(transfer.HTML); err == nil {
			htmlStr = string(b)
		}
	}
	if hasText {
		// 同时提供两种格式时保留来源应用给出的纯文本
		format := transfer.Text
		if !containsFormat(formats, transfer.Text) {
			format = transfer.Markdown
		}
		if b, err := data.Read(format); err == nil {
			text = string(b)
		}
	}
	if text == "" && htmlStr != "" {
		text = detect.HTMLText(htmlStr)
	}

	// An image wins only when the payload is not real formatted text: a
	// spreadsheet range or a rich document also offers a bitmap.
	if hasPNG {
		png, err := data.Read(transfer.PNG)
		if err == nil && len(png) > 0 && !detect.HTMLHasText(htmlStr) && len([]rune(strings.TrimSpace(text))) < 200 {
			rec := &types.Record{Kind: types.KindImage, Text: ""}
			format, wpx, hpx, animated := detect.ImageInfo(png)
			rec.ImageFormat = format
			rec.ImageW, rec.ImageH = wpx, hpx
			rec.Animated = animated
			rec.Bytes = int64(len(png))
			return rec, png, nil
		}
	}

	if text == "" && htmlStr == "" {
		return nil, nil, nil
	}
	rec := &types.Record{}
	SetText(rec, text, htmlStr)
	return rec, nil, nil
}

// SetText 在采集和编辑时按相同规则识别文本，链接地址变化时清除旧预览
func SetText(rec *types.Record, text, html string) {
	oldURL := rec.URL
	rec.Text, rec.HTML, rec.Bytes = text, html, int64(len(text)+len(html))
	rec.Kind, rec.URL, rec.Color = types.KindText, "", ""
	trimmed := strings.TrimSpace(text)
	if len([]rune(trimmed)) <= 4096 && !strings.ContainsAny(trimmed, "\n\t") {
		if u, ok := detect.URL(trimmed); ok {
			rec.Kind, rec.URL = types.KindLink, u
		} else if c, ok := detect.Color(trimmed); ok {
			rec.Kind, rec.Color = types.KindColor, c
		}
	}
	if rec.URL != oldURL {
		rec.Title, rec.PreviewImage, rec.PreviewState = "", "", ""
	}
}

// buildFiles 读取文件元数据并保留原始路径引用
func (w *Watcher) buildFiles(paths []string) *types.Record {
	rec := &types.Record{Kind: types.KindFile}
	var total int64
	for _, p := range paths {
		ref := types.FileRef{Path: p, Name: filepath.Base(p)}
		if info, err := os.Stat(p); err == nil {
			ref.Dir = info.IsDir()
			ref.Size = info.Size()
			total += info.Size()
		} else {
			ref.Missing = true
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext == ".gif" {
			rec.Animated = true
		}
		rec.Files = append(rec.Files, ref)
	}
	rec.Bytes = total
	return rec
}

// fillSource 填写来源信息并缓存可随记录重新落盘的原始图标
func (w *Watcher) fillSource(rec *types.Record, app native.App) []byte {
	rec.Source = types.Source{AppName: app.Name, AppID: app.ID}
	if app.Self {
		rec.Source.AppName = "GoPaste"
	}
	if app.ID == "" {
		return nil
	}
	w.mu.Lock()
	icon := w.icons[app.ID]
	w.mu.Unlock()
	if len(icon) > 0 || app.Path == "" {
		return icon
	}
	png, err := mygo.Shell.FileIcon(app.Path, 64)
	if err != nil || len(png) == 0 {
		return nil
	}
	w.cacheIcon(app.ID, png)
	return png
}

// cacheIcon 只缓存小图标，超过字节或条数上限时移除最早加入的应用
func (w *Watcher) cacheIcon(id string, data []byte) {
	const budget = 2 << 20
	const maxIcons = 128
	if len(data) > budget || len(data) == 0 {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.icons[id]; ok {
		return
	}
	for w.iconBytes+len(data) > budget || len(w.icons) >= maxIcons {
		oldest := w.iconOrder[0]
		w.iconOrder = w.iconOrder[1:]
		w.iconBytes -= len(w.icons[oldest])
		delete(w.icons, oldest)
	}
	w.icons[id] = data
	w.iconBytes += len(data)
	w.iconOrder = append(w.iconOrder, id)
}

func containsFormat(list []transfer.Format, f transfer.Format) bool {
	for _, g := range list {
		if g == f {
			return true
		}
	}
	return false
}

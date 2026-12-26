package app

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"gopaste/internal/types"
)

// TestNoteKinds 验证各类记录都能从菜单添加备注、按备注搜索且粘贴数据逐字节保持不变
func TestNoteKinds(t *testing.T) {
	for _, rec := range []*types.Record{
		{Kind: types.KindText, Text: "常用回复", HTML: "<b>常用回复</b>"},
		{Kind: types.KindLink, Text: "https://example.com", URL: "https://example.com", Title: "项目文档"},
		{Kind: types.KindImage, ImageFormat: "png", ImageW: 64, ImageH: 64},
		{Kind: types.KindColor, Text: "#abc", Color: "#aabbcc"},
		{Kind: types.KindFile, Files: []types.FileRef{{Name: "附件", Path: t.TempDir(), Dir: true}}},
	} {
		t.Run(string(rec.Kind), func(t *testing.T) {
			a := NewApp()
			a.form.Set(formPanel)
			initTestStore(t, a)
			var image []byte
			if rec.Kind == types.KindImage {
				image = sampleIcon()
			}
			saved, _, err := a.st.Capture(rec, image, nil)
			if err != nil {
				t.Fatal(err)
			}
			a.reload()
			before, err := a.clipboardData(a.selected(), false)
			if err != nil {
				t.Fatal(err)
			}
			tt := ui.NewTester(a.view, panelWidth, panelHeight)
			defer tt.Close()
			if err := tt.RightClick(recordTitle(saved)); err != nil {
				t.Fatal(err)
			}
			if err := tt.ChooseMenuItem("添加备注"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Type("项目素材")
			tt.Key(0, ui.KeyEnter)
			a.query.Set("素材")
			tt.Frame()
			if len(a.vis.Peek()) != 1 || a.selected().ID != saved.ID || !tt.HasText("项目素材") {
				t.Fatal("未按备注找到原记录")
			}
			after, err := a.clipboardData(a.selected(), false)
			if err != nil || !slices.Equal(before.Formats(), after.Formats()) {
				t.Fatalf("粘贴格式改变：%v", err)
			}
			for _, format := range before.Formats() {
				want, err := before.Read(format)
				if err != nil {
					t.Fatal(err)
				}
				if got, err := after.Read(format); err != nil || !bytes.Equal(got, want) {
					t.Fatalf("备注改变了 %s 粘贴内容：%v", format, err)
				}
			}
		})
	}
}

// TestRecordNote 验证两种面板和主题下备注跟随目标号码，支持取消、修改与清空
func TestRecordNote(t *testing.T) {
	const phone = "13800000001"
	for _, form := range []int{formBar, formPanel} {
		for _, theme := range []int{themeClassic, themeGlass} {
			t.Run(fmt.Sprintf("%d-%d", form, theme), func(t *testing.T) {
				a := NewApp()
				a.form.Set(form)
				a.settings = types.DefaultSettings()
				a.settings.Theme = theme
				a.settings.CustomTabs = []types.Tab{{ID: "work", Name: "工作"}}
				a.tab.Set(1)
				initTestStore(t, a,
					&types.Record{ID: "other", Kind: types.KindText, Text: "13800000002", ListID: "work"},
					&types.Record{ID: "phone", Kind: types.KindText, Text: phone, ListID: "work"})
				w, h := panelMinWidth, panelMinHeight
				if form == formBar {
					w, h = 980, barHeight
				}
				tt := ui.NewTester(a.view, float32(w), float32(h))
				defer tt.Close()
				if err := tt.RightClick(phone); err != nil {
					t.Fatal(err)
				}
				if err := tt.ChooseMenuItem("添加备注"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				tt.Type("  物业王师傅  ")
				tt.Key(0, ui.KeyEnter)
				if a.prompt.Peek() != nil || !tt.HasText("物业王师傅") || !tt.HasText(phone) || a.recordAt(0).Note != "" {
					t.Fatalf("卡片没有正确显示号码与备注：%v", tt.Texts())
				}
				a.query.Set("物业")
				tt.Frame()
				if len(a.vis.Peek()) != 1 || a.selected().ID != "phone" || a.selected().Note != "物业王师傅" {
					t.Fatal("未按备注找到对应的号码")
				}
				a.openPreview()
				if form == formBar {
					tt.Resize(float32(w), float32(h+barPreview))
				}
				tt.Frame()
				edit := func() {
					t.Helper()
					if err := tt.Click("编辑备注"); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					tt.Key(ui.Cmd, ui.KeyA)
				}
				edit()
				tt.Type("取消修改")
				tt.Key(0, ui.KeyEscape)
				if a.prompt.Peek() != nil || a.detail.Peek().Note != "物业王师傅" {
					t.Fatal("取消编辑改变了备注")
				}
				edit()
				tt.Type("维修王师傅")
				tt.Key(ui.Cmd, ui.KeyS)
				if len(a.vis.Peek()) != 0 || a.detail.Peek().Note != "维修王师傅" || !tt.HasText("维修王师傅") {
					t.Fatal("编辑后未同步刷新搜索结果与预览")
				}
				edit()
				tt.Key(0, ui.KeyBackspace)
				if err := tt.Click("保存"); err != nil {
					t.Fatal(err)
				}
				if a.detail.Peek().Note != "" || !tt.HasText("添加备注") {
					t.Fatal("清空保存后仍显示原备注")
				}
			})
		}
	}
}

// TestEditFullText 验证编辑使用完整正文、未修改时保留原始 HTML、保存后刷新检索与去重
func TestEditFullText(t *testing.T) {
	a := NewApp()
	a.settings = types.DefaultSettings()
	a.settings.LinkPreview = false
	text := strings.Repeat("正文", 600) + "末尾"
	html := "<b style='color:red'>网页中的显示文字</b>"
	initTestStore(t, a, &types.Record{ID: "note", Kind: types.KindText, Text: text, HTML: html})
	a.editText(a.selected())
	d := a.prompt.Peek().draft
	if d.plain.Peek() != text {
		t.Fatal("草稿没有使用完整的原始纯文本")
	}
	a.acceptPrompt()
	if got, _ := a.st.Get("note"); got.HTML != html || got.Text != text {
		t.Fatal("未修改的内容被重新编码")
	}
	a.query.Set("末尾")
	a.filtered()
	a.editText(a.selected())
	a.prompt.Peek().draft.plain.Set("#abc")
	a.acceptPrompt()
	got, _ := a.st.Get("note")
	if len(a.vis.Peek()) != 0 || got.Kind != types.KindColor || got.Color != "#aabbcc" || got.HTML != "" {
		t.Fatal("保存后搜索、颜色识别或格式未更新")
	}
	rec, merged := a.st.Add(&types.Record{Kind: types.KindColor, Text: "#abc", Color: "#aabbcc"})
	if !merged || rec.ID != "note" {
		t.Fatal("再次复制编辑后的文本时未合并原记录")
	}
}

// TestEditFailureKeepsDraft 验证空内容和容量不足时原文与草稿均保留，修改后仍可保存
func TestEditFailureKeepsDraft(t *testing.T) {
	a := NewApp()
	a.settings = types.DefaultSettings()
	a.settings.HistoryLimitMiB = 1
	initTestStore(t, a, &types.Record{ID: "new", Kind: types.KindText, Text: strings.Repeat("a", 300<<10)},
		&types.Record{ID: "old", Kind: types.KindText, Text: "原文"})
	a.editText(a.recordAt(1))
	ps := a.prompt.Peek()
	// 两条记录单独均未超限，合并计量时旧记录会被裁剪
	for _, text := range []string{"", strings.Repeat("b", 300<<10)} {
		ps.draft.plain.Set(text)
		a.acceptPrompt()
		got, ok := a.st.Get("old")
		if !ok || got.Text != "原文" || a.prompt.Peek() != ps || ps.err.Peek() == "" || ps.draft.plain.Peek() != text {
			t.Fatal("保存失败后未保留原文、草稿或错误提示")
		}
	}
	ps.draft.plain.Set("修订")
	a.acceptPrompt()
	if got, ok := a.st.Get("old"); !ok || got.Text != "修订" || a.prompt.Peek() != nil || a.recordAt(1).ID != "old" {
		t.Fatal("修订后未在原位置保存")
	}
}

// TestEditClipboardText 验证两种面板只编辑文字，保存后粘贴新正文且不携带旧格式
func TestEditClipboardText(t *testing.T) {
	for _, form := range []int{formBar, formPanel} {
		for _, theme := range []int{themeClassic, themeGlass} {
			t.Run(fmt.Sprintf("%d-%d", form, theme), func(t *testing.T) {
				a := NewApp()
				a.form.Set(form)
				a.settings = types.DefaultSettings()
				a.settings.Theme = theme
				initTestStore(t, a, &types.Record{ID: "note", Kind: types.KindText, Text: "原文", HTML: "<b>原文</b>", Source: types.Source{AppName: "Notes"}, ListID: "work"})
				before, _ := a.st.Get("note")
				w, h := panelMinWidth, panelMinHeight
				if form == formBar {
					w, h = 980, barHeight
				}
				tt := ui.NewTester(a.view, float32(w), float32(h))
				defer tt.Close()
				click := func(label string) {
					t.Helper()
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
				}
				if err := tt.RightClick("原文"); err != nil {
					t.Fatal(err)
				}
				if err := tt.ChooseMenuItem("编辑文本"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if tt.HasText("富文本") || tt.HasText("纯文本") || tt.HasText("加粗") {
					t.Fatal("编辑器仍显示格式切换或富文本工具")
				}
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type("新内容")
				tt.Key(0, ui.KeyEnter)
				tt.Type("第二行")
				click("保存")
				got, ok := a.st.Get("note")
				if !ok || a.prompt.Peek() != nil || got.Text != "新内容\n第二行" || got.HTML != "" {
					t.Fatalf("多行文字没有按纯文本保存：%+v", got)
				}
				if got.Source != before.Source || got.ListID != before.ListID || !got.CreatedAt.Equal(before.CreatedAt) || got.Hash == before.Hash || got.Bytes != int64(len(got.Text)) {
					t.Fatal("编辑后记录元数据不正确")
				}
				if !tt.HasText("新内容") || tt.HasText("原文") {
					t.Fatalf("记录卡片未更新：%v", tt.Texts())
				}
				data, err := a.clipboardData(a.selected(), false)
				if err != nil {
					t.Fatal(err)
				}
				if text, err := data.Read(transfer.Text); err != nil || string(text) != got.Text || slices.Contains(data.Formats(), transfer.HTML) {
					t.Fatal("编辑后的粘贴内容与正文不一致或残留旧格式")
				}
				a.openPreview()
				// 测试窗口需手动模拟贴底预览向上展开的高度
				if form == formBar {
					tt.Resize(float32(w), float32(h+barPreview))
				}
				tt.Frame()
				click("编辑文本")
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type("丢弃")
				tt.Key(0, ui.KeyEscape)
				if a.prompt.Peek() != nil || a.detail.Peek().Text != got.Text {
					t.Fatal("取消编辑改变了预览")
				}
				click("编辑文本")
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type("  纯文本🙂  ")
				tt.Key(ui.Cmd, ui.KeyS)
				if r := a.detail.Peek(); a.prompt.Peek() != nil || r.Text != "  纯文本🙂  " || r.HTML != "" {
					t.Fatalf("纯文本未保留空格或未移除格式：%+v", r)
				}
			})
		}
	}
}

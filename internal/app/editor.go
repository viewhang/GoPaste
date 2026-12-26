package app

import (
	"errors"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"gopaste/internal/clip"
	"gopaste/internal/locales"
	"gopaste/internal/types"
)

// textDraft 将纯文本草稿与原记录分开，取消时不改动原文和格式
type textDraft struct {
	record *types.Record
	plain  *ui.Signal[string]
}

// noteAction 按当前记录是否有备注选择菜单与表单标题
func noteAction(r *types.Record) string {
	if r.Note == "" {
		return locales.AddNote()
	}
	return locales.EditNote()
}

// editNote 读取完整备注作为草稿，避免用卡片截断后的摘要覆盖原备注
func (a *App) editNote(r *types.Record) {
	r = a.fullRecord(r)
	if r == nil {
		a.toast(locales.RecordMissing())
		return
	}
	a.prompt.Set(&promptState{
		title: func() string { return noteAction(r) }, label: locales.Note,
		noteRecord: r, value: r.Note, okText: locales.Save, err: ui.NewSignal(""),
	})
}

// saveNote 只更新原记录的备注，清空输入后保存即删除备注
func (a *App) saveNote(r *types.Record, value string) error {
	note := strings.TrimSpace(value)
	if note == r.Note {
		return nil
	}
	_, err := a.saveRecordEdit(r.ID, func(rec *types.Record) { rec.Note = note })
	return err
}

// editableText 允许编辑文本及由文本识别出的链接和颜色
func editableText(r *types.Record) bool {
	return r.Kind == types.KindText || r.Kind == types.KindLink || r.Kind == types.KindColor
}

// editText 按需读取完整正文，用来源应用提供的纯文本初始化草稿
func (a *App) editText(r *types.Record) {
	r = a.fullRecord(r)
	if r == nil {
		a.toast(locales.RecordMissing())
		return
	}
	d := &textDraft{record: r, plain: ui.NewSignal(r.Text)}
	a.prompt.Set(&promptState{draft: d, okText: locales.Save, err: ui.NewSignal("")})
}

// textEditor 显示多行纯文本输入框并自动聚焦
func (a *App) textEditor(p palette, d *textDraft) {
	ui.Text(locales.EditText()).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(p.text))
	editor := ui.TextArea(d.plain).Label(locales.EditText())
	a.themeControl(editor).Style(s.Grow(1), s.Shrink(1), s.MinHeight(44)).AutoFocus()
}

// saveText 仅在正文改变后按纯文本原位保存，避免粘贴时使用旧 HTML
func (a *App) saveText(d *textDraft) error {
	text := d.plain.Peek()
	if text == d.record.Text {
		return nil
	}
	if text == "" {
		return errors.New(locales.TextRequired())
	}
	updated, err := a.saveRecordEdit(d.record.ID, func(r *types.Record) {
		clip.SetText(r, text, "")
	})
	if err != nil {
		return err
	}
	if a.settings.LinkPreview && updated.URL != "" && updated.URL != d.record.URL {
		a.queueLinkPreview(updated.ID, updated.URL)
	}
	return nil
}

// saveRecordEdit 在最新的完整记录上应用修改，提交成功后刷新搜索结果、卡片与预览
func (a *App) saveRecordEdit(id string, edit func(*types.Record)) (*types.Record, error) {
	updated, ok, err := a.st.UpdatePreview(id, nil, "", edit)
	if err != nil {
		return nil, errors.New(storageErrorMessage(err))
	}
	if !ok {
		return nil, errors.New(locales.RecordMissing())
	}
	a.reload()
	return updated, nil
}

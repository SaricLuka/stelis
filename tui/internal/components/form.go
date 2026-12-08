package components

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// FittedForm sizes a Huh form within the screen's content area.
type FittedForm struct {
	*huh.Form
	group *huh.Group
	size  formSize
}

type formSize struct {
	width, height, footerRows int
}

func NewFittedForm(theme huh.Theme, fields ...huh.Field) *FittedForm {
	group := huh.NewGroup(fields...)
	form := huh.NewForm(group).WithTheme(theme).WithShowHelp(false)
	return &FittedForm{Form: form, group: group}
}

func (form *FittedForm) Resize(width, height int) tea.Cmd {
	if width != form.size.width {
		form.WithWidth(width)
	}
	footerRows := blockRows(form.group.Footer())
	if footerRows > 0 {
		// Huh subtracts the footer height from its viewport and adds a blank
		// row above the footer when rendering. Keep at least one field row.
		height = max(height-1, footerRows+1)
	}
	size := formSize{width: width, height: height, footerRows: footerRows}
	if size == form.size {
		return nil
	}
	form.size = size

	form.WithHeight(height)
	// Huh rebuilds its viewport and scrolls to the focused field on Update.
	_, cmd := form.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return cmd
}

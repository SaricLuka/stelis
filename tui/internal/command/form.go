package command

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/tui/internal/components"
)

type promptForm struct {
	*components.FittedForm
	prompt    *Prompt
	shortcuts []components.FooterItem
}

func (f *promptForm) Resize(width, height int) tea.Cmd {
	return f.scope(f.FittedForm.Resize(width, height))
}

// Huh uses shared navigation messages. Keep them within the form that emitted them.
func (f *promptForm) scope(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg {
		switch msg := cmd().(type) {
		case tea.BatchMsg:
			for i, child := range msg {
				msg[i] = f.scope(child)
			}
			return msg
		case nil:
			return nil
		default:
			return Message{prompt: f.prompt, form: f, input: msg}
		}
	}
}

func (p *Prompt) startForm() tea.Cmd {
	fields := p.output.Form.Fields()
	form := components.NewFittedForm(huh.ThemeFunc(p.appearance.CredentialsForm), fields...)
	keys := huh.NewDefaultKeyMap()
	form.WithKeyMap(keys)
	submit := keys.Input.Submit
	shortcuts := []components.FooterItem{
		components.NewShortcut("Submit", submit.Help().Key, submit.Keys()...),
	}
	if len(fields) > 1 {
		shortcuts[0] = components.InputNavigation(keys.Input)
	}
	p.form = &promptForm{FittedForm: form, prompt: p, shortcuts: shortcuts}
	return form.Init()
}

func (p *Prompt) updateForm(msg tea.Msg) (bool, tea.Cmd) {
	_, cmd := p.form.Update(msg)
	if p.form.State != huh.StateCompleted {
		return false, p.form.scope(cmd)
	}
	if err := p.output.Form.Submit(); err != nil {
		p.output.Lines = []string{err.Error()}
		return false, p.startForm()
	}
	return true, nil
}

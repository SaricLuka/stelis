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
	p.form = &promptForm{FittedForm: form, prompt: p, shortcuts: formShortcuts(fields, keys)}
	return form.Init()
}

func formShortcuts(fields []huh.Field, keys *huh.KeyMap) []components.FooterItem {
	switch fields[0].(type) {
	case *huh.MultiSelect[int64]:
		multi := keys.MultiSelect
		return []components.FooterItem{
			components.NewListMovement(multi.Up, multi.Down),
			components.NewShortcut("Toggle", "Space", multi.Toggle.Keys()...),
			components.NewShortcut("Review", multi.Submit.Help().Key, multi.Submit.Keys()...),
		}
	case *huh.Confirm:
		confirm := keys.Confirm
		return []components.FooterItem{
			components.NewShortcut("Choose", confirm.Toggle.Help().Key, confirm.Toggle.Keys()...),
			components.NewShortcut("Submit", confirm.Submit.Help().Key, confirm.Submit.Keys()...),
		}
	}
	if len(fields) > 1 {
		return []components.FooterItem{components.InputNavigation(keys.Input)}
	}
	submit := keys.Input.Submit
	return []components.FooterItem{components.NewShortcut("Submit", submit.Help().Key, submit.Keys()...)}
}

func (p *Prompt) updateForm(msg tea.Msg) (bool, tea.Cmd) {
	_, cmd := p.form.Update(msg)
	if p.form.State != huh.StateCompleted {
		return false, p.form.scope(cmd)
	}
	output := p.output.Form.Submit()
	if output.failure != "" {
		p.output.Lines = []string{output.failure}
		return false, p.startForm()
	}
	p.form = nil
	return p.show(output)
}

// ConfirmDeletion defaults to Cancel, including when Enter is pressed immediately.
func ConfirmDeletion(heading, title, warning string, remove Output) Output {
	return Confirm(heading, title, warning, "Delete", remove)
}

// Confirm defaults to Cancel. Only an affirmative answer starts the next step's load.
func Confirm(heading, title, warning, action string, next Output) Output {
	var confirmed bool
	return Output{Heading: heading, Lines: []string{warning}, Form: &Form{
		Fields: func() []huh.Field {
			return []huh.Field{huh.NewConfirm().Title(title).Affirmative(action).Negative("Cancel").Value(&confirmed)}
		},
		Submit: func() Output {
			if !confirmed {
				return Output{}
			}
			return next
		},
	}}
}

package command

import (
	"context"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

type Prompt struct {
	ctx        context.Context
	cancelLoad context.CancelFunc
	appearance *theme.Appearance
	input      textinput.Model
	width      int
	commands   []Choice
	searching  bool
	options    components.MenuList
	output     Output
	form       *promptForm
}

// Message delivers a command result or form update to its originating prompt.
type Message struct {
	prompt *Prompt
	load   context.Context
	output Output
	form   *promptForm
	input  tea.Msg
}

func NewPrompt(ctx context.Context, commands Catalog, screen Screen, appearance *theme.Appearance, width int) *Prompt {
	prompt := &Prompt{
		ctx:        ctx,
		width:      width,
		appearance: appearance,
		input:      textinput.New(),
		searching:  true,
		options:    components.NewMenuList(nil, appearance, move),
	}
	available := commands.forScreen(screen)
	for _, cmd := range available {
		prompt.commands = append(prompt.commands, Choice{
			Label:  "/" + cmd.Name,
			Select: func() Output { return cmd.Open(available) },
		})
	}
	styles := prompt.input.Styles()
	styles.Focused.Prompt = appearance.Accent()
	styles.Focused.Text = appearance.Text()
	if appearance.HighContrast {
		styles.Cursor.Color = appearance.Text().GetForeground()
	}
	prompt.input.SetStyles(styles)
	prompt.resetInput("/")
	return prompt
}

func (p *Prompt) Resize(width int) {
	p.width = width
	// Both prompts use ASCII, so their byte length is also their column width.
	p.input.SetWidth(max(1, width-len(p.input.Prompt)))
}

// Result belongs to the active screen once the command finishes.
func (p *Prompt) Result() tea.Msg { return p.output.Result }

func (p *Prompt) Focus() tea.Cmd { return p.input.Focus() }

// CancelLoad also invalidates queued results when returning to the command list.
func (p *Prompt) CancelLoad() {
	if p.cancelLoad != nil {
		p.cancelLoad()
		p.cancelLoad = nil
	}
}

func (p *Prompt) Update(msg tea.Msg) (bool, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return p.handleKey(msg)
	case Message:
		return p.handleMessage(msg)
	default:
		if p.form != nil {
			return p.updateForm(msg)
		}
		return false, p.UpdateInput(msg)
	}
}

func (p *Prompt) handleKey(key tea.KeyPressMsg) (bool, tea.Cmd) {
	switch {
	case p.output.Saving:
		return false, nil
	case p.escapeShortcut().Matches(key):
		if p.searching {
			return true, nil
		}
		p.CancelLoad()
		p.output = Output{}
		p.form = nil
		p.searching = true
		p.resetInput("/")
		return false, p.Focus()
	case p.form != nil:
		return p.updateForm(key)
	case p.choiceShortcut().Matches(key):
		if choice, ok := p.options.SelectedItem().(Choice); ok {
			return p.show(choice.Select())
		}
	case move.Matches(key):
		return false, p.options.Update(key)
	default:
		return false, p.UpdateInput(key)
	}
	return false, nil
}

func (p *Prompt) handleMessage(msg Message) (bool, tea.Cmd) {
	if p != msg.prompt || p.form != msg.form {
		return false, nil
	}
	if msg.form != nil {
		return p.updateForm(msg.input)
	}
	// Esc can cancel a load and open another command on this same prompt.
	if msg.load == nil || msg.load.Err() != nil {
		return false, nil
	}
	p.CancelLoad()
	return p.show(msg.output)
}

func (p *Prompt) hasFilter() bool {
	return p.searching || len(p.output.Choices) > 0
}

func (p *Prompt) UpdateInput(msg tea.Msg) tea.Cmd {
	if !p.hasFilter() {
		return nil
	}
	value := p.input.Value()
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	if p.input.Value() != value {
		p.refreshOptions()
	}
	return cmd
}

func (p *Prompt) resetInput(prefix string) {
	p.input.Reset()
	p.input.Prompt = prefix
	p.Resize(p.width)
	p.refreshOptions()
}

func (p *Prompt) refreshOptions() {
	query := strings.ToLower(strings.TrimSpace(p.input.Value()))
	choices := p.output.Choices
	matches := strings.Contains
	if p.searching {
		choices = p.commands
		matches = strings.HasPrefix
		query = "/" + strings.TrimPrefix(query, "/")
	}

	var items []list.Item
	for _, choice := range choices {
		if matches(strings.ToLower(choice.Label), query) {
			items = append(items, choice)
		}
	}
	p.options.SetItems(items)
	p.options.ResetSelected()
}

func (p *Prompt) show(output Output) (bool, tea.Cmd) {
	p.searching = false
	if output.failure != "" {
		lines := []string{output.failure}
		if len(p.output.Choices) > 0 {
			p.output.Lines = lines
			return false, nil
		}
		output = Output{Heading: "Command error", Lines: lines}
	}
	p.output = output
	p.resetInput("Filter: ")
	switch {
	case output.Load != nil:
		ctx, cancel := context.WithCancel(p.ctx)
		p.cancelLoad = cancel
		return false, func() tea.Msg {
			return Message{prompt: p, load: ctx, output: output.Load(ctx)}
		}
	case output.Form != nil:
		return false, p.startForm()
	default:
		return output.Heading == "" && len(output.Choices) == 0, nil
	}
}

func (p *Prompt) Layout(view components.ScreenView, size tea.WindowSizeMsg, compactFooter bool) components.ScreenLayout {
	if p.form != nil {
		view = components.ScreenView{
			Header: p.output.Heading,
			Status: strings.Join(p.output.Lines, "\n"),
			Widget: p.form,
		}
		if !compactFooter {
			view.Footer = append(p.form.shortcuts, p.escapeShortcut())
		}
		return view.Layout(*p.appearance, size, nil)
	}
	panel := p.panel()
	if compactFooter {
		panel.Shortcuts = nil
	}
	return view.Layout(*p.appearance, size, &panel)
}

func (p *Prompt) panel() components.Panel {
	panel := components.Panel{Heading: p.output.Heading, Lines: p.output.Lines}
	if p.hasFilter() {
		panel.Input = p.input.View()
		panel.Options = &p.options
		if len(p.options.Items()) == 0 {
			message := "No matching choices."
			if p.searching {
				message = "No matching commands."
			}
			panel.Lines = append([]string{message}, panel.Lines...)
		}
	}
	if len(p.options.Items()) > 0 {
		panel.Shortcuts = append(panel.Shortcuts, move, p.choiceShortcut())
	}
	if !p.output.Saving {
		panel.Shortcuts = append(panel.Shortcuts, p.escapeShortcut())
	}
	return panel
}

func (p *Prompt) choiceShortcut() components.Shortcut {
	if p.searching {
		return openCommand
	}
	return selectOption
}

func (p *Prompt) escapeShortcut() components.Shortcut {
	if p.searching {
		return closePrompt
	}
	return components.BackEsc
}

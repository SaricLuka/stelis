package command

import (
	"context"
	"slices"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

type Prompt struct {
	ctx           context.Context
	cancel        context.CancelFunc
	cancelLoad    context.CancelFunc
	userCommands  Catalog
	adminCommands Catalog
	adminPage     bool
	screen        Screen
	appearance    *theme.Appearance
	input         textinput.Model
	width         int
	searching     bool
	options       components.MenuList
	output        Output
	form          *promptForm
}

// Message delivers a command result or form update to its originating prompt.
type Message struct {
	prompt  *Prompt
	catalog *catalogResult
	load    context.Context
	output  Output
	form    *promptForm
	input   tea.Msg
}

func NewPrompt(ctx context.Context, commands Catalog, screen Screen, appearance *theme.Appearance, width int) *Prompt {
	ctx, cancel := context.WithCancel(ctx)
	prompt := &Prompt{
		ctx:          ctx,
		cancel:       cancel,
		screen:       screen,
		userCommands: commands.forScreen(screen),
		width:        width,
		appearance:   appearance,
		input:        textinput.New(),
		searching:    true,
		options:      components.NewMenuList(nil, appearance, move),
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

// AdminLoader checks the session and supplies the admin page for this prompt.
type AdminLoader func(context.Context) (Catalog, tea.Msg)

type catalogResult struct {
	commands Catalog
	result   tea.Msg
}

func (p *Prompt) Init(load AdminLoader) tea.Cmd {
	focus := p.input.Focus()
	if load == nil {
		return focus
	}
	return tea.Batch(focus, func() tea.Msg {
		commands, result := load(p.ctx)
		return Message{prompt: p, catalog: &catalogResult{commands: commands, result: result}}
	})
}

// Close cancels both the role lookup and any in-flight command.
func (p *Prompt) Close() { p.cancel() }

func (p *Prompt) Resize(width int) {
	p.width = width
	// Both prompts use ASCII, so their byte length is also their column width.
	p.input.SetWidth(max(1, width-len(p.input.Prompt)))
}

// Result belongs to the active screen once the command finishes.
func (p *Prompt) Result() tea.Msg { return p.output.Result }

// cancelRequest also invalidates queued results when returning to the command list.
func (p *Prompt) cancelRequest() {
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
	case Open.Matches(key):
		return true, nil
	case p.escapeShortcut().Matches(key):
		if p.searching {
			return true, nil
		}
		p.cancelRequest()
		p.output = Output{}
		p.form = nil
		p.searching = true
		p.resetInput("/")
		return false, p.input.Focus()
	case p.form != nil:
		return p.updateForm(key)
	case p.canSwitchPage() && switchPage.Matches(key):
		p.adminPage = !p.adminPage
		p.resetInput("/")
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
	if p != msg.prompt || p.ctx.Err() != nil {
		return false, nil
	}
	if catalog := msg.catalog; catalog != nil {
		// A pending write must deliver its own result before the prompt closes.
		if catalog.result != nil && !p.output.Saving {
			return p.show(Output{Result: catalog.result})
		}
		p.adminCommands = catalog.commands.forScreen(p.screen)
		return false, nil
	}
	if p.form != msg.form {
		return false, nil
	}
	if msg.form != nil {
		return p.updateForm(msg.input)
	}
	// Esc can cancel a load and open another command on this same prompt.
	if msg.load == nil || msg.load.Err() != nil {
		return false, nil
	}
	p.cancelRequest()
	return p.show(msg.output)
}

func (p *Prompt) canSwitchPage() bool {
	return p.searching && len(p.adminCommands) > 0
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
	var items []list.Item
	if p.searching {
		query = "/" + strings.TrimPrefix(query, "/")
		commands := p.userCommands
		if p.adminPage {
			commands = p.adminCommands
		}
		for _, cmd := range commands {
			label := "/" + cmd.Name
			if strings.HasPrefix(strings.ToLower(label), query) {
				items = append(items, Choice{Label: label, Select: func() Output {
					return cmd.Open(slices.Concat(p.userCommands, p.adminCommands))
				}})
			}
		}
	} else {
		for _, choice := range p.output.Choices {
			if strings.Contains(strings.ToLower(choice.Label), query) {
				items = append(items, choice)
			}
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
			view.Footer = append(p.form.shortcuts, components.BackEsc, closeToggle)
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
	if p.canSwitchPage() {
		panel.FooterStatus = "user 1/2"
		if p.adminPage {
			panel.FooterStatus = "admin 2/2"
		}
		panel.Shortcuts = append(panel.Shortcuts, switchPage)
	}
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
		if !p.searching {
			panel.Shortcuts = append(panel.Shortcuts, closeToggle)
		}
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

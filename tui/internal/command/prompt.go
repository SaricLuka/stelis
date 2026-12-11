package command

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

type Prompt struct {
	input       textinput.Model
	commands    Catalog
	output      Output
	suggestions components.MenuList
}

func NewPrompt(commands Catalog, screen Screen, appearance *theme.Appearance, width int) *Prompt {
	prompt := &Prompt{
		input:       textinput.New(),
		commands:    commands.forScreen(screen),
		suggestions: components.NewMenuList(nil, appearance, move),
	}
	prompt.input.Prompt = "/"
	styles := prompt.input.Styles()
	styles.Focused.Prompt = appearance.Accent()
	styles.Focused.Text = appearance.Text()
	if appearance.HighContrast {
		styles.Cursor.Color = appearance.Text().GetForeground()
	}
	prompt.input.SetStyles(styles)
	prompt.Resize(width)
	prompt.refreshSuggestions()
	return prompt
}

func (p *Prompt) Resize(width int) {
	p.input.SetWidth(max(1, width-1)) // Leave one column for the slash.
}

func (p *Prompt) HandleKey(key tea.KeyPressMsg) (bool, tea.Cmd) {
	switch {
	case closePrompt.Matches(key):
		return true, nil
	case run.Matches(key):
		p.output = p.commands.run(p.input.Value())
		return p.output.Heading == "", p.output.Cmd
	case complete.Matches(key):
		p.complete()
		return false, nil
	case move.Matches(key):
		if p.output.Heading == "" {
			return false, p.suggestions.Update(key)
		}
		return false, nil
	default:
		return false, p.UpdateInput(key)
	}
}

func (p *Prompt) UpdateInput(msg tea.Msg) tea.Cmd {
	value, cursor := p.input.Value(), p.input.Position()
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	edited := p.input.Value() != value
	if edited {
		p.output = Output{}
	}
	if edited || p.input.Position() != cursor {
		p.refreshSuggestions()
	}
	return cmd
}

type commandSuggestion struct {
	value       string
	commandName bool
}

func (s commandSuggestion) FilterValue() string {
	if s.commandName {
		return "/" + s.value
	}
	return s.value
}

// wordBounds finds the current word using rune offsets, as used by Bubbles.
// The prefix ends at the cursor, while completion replaces the whole word.
func wordBounds(value []rune, cursor int) (start, end int) {
	start, end = cursor, cursor
	for start > 0 && !unicode.IsSpace(value[start-1]) {
		start--
	}
	for end < len(value) && !unicode.IsSpace(value[end]) {
		end++
	}
	return start, end
}

func (p *Prompt) refreshSuggestions() {
	value := []rune(p.input.Value())
	cursor := p.input.Position()
	start, _ := wordBounds(value, cursor)
	previous := strings.Fields(string(value[:start]))
	commandName := len(previous) == 0
	var choices []string
	if commandName {
		choices = p.commands.Names()
	} else if command := p.commands.Lookup(previous[0]); command != nil && command.Choices != nil {
		choices = command.Choices(previous[1:], p.commands)
	}

	prefix := strings.ToLower(string(value[start:cursor]))
	items := make([]list.Item, 0, len(choices))
	for _, choice := range choices {
		if strings.HasPrefix(strings.ToLower(choice), prefix) {
			items = append(items, commandSuggestion{value: choice, commandName: commandName})
		}
	}
	slices.SortFunc(items, func(a, b list.Item) int { return strings.Compare(a.FilterValue(), b.FilterValue()) })
	p.suggestions.SetItems(items)
	p.suggestions.ResetSelected()
}

func (p *Prompt) complete() {
	suggestion, ok := p.suggestions.SelectedItem().(commandSuggestion)
	if p.output.Heading != "" || !ok {
		return
	}
	value := []rune(p.input.Value())
	start, end := wordBounds(value, p.input.Position())
	choice := suggestion.value
	if suggestion.commandName && end == len(value) {
		// Completing a command with argument choices starts its first argument.
		if cmd := p.commands.Lookup(choice); cmd != nil && cmd.Choices != nil {
			choice += " "
		}
	}
	p.input.SetValue(string(value[:start]) + choice + string(value[end:]))
	p.input.SetCursor(start + len([]rune(choice)))
	p.refreshSuggestions()
}

func (p *Prompt) Focus() tea.Cmd { return p.input.Focus() }

func (p *Prompt) Value() string { return p.input.Value() }

type suggestionPosition struct {
	selected int
	total    int
}

func (p suggestionPosition) String() string {
	return fmt.Sprintf("%d/%d", p.selected, p.total)
}

func (p *Prompt) Panel() components.Panel {
	panel := components.Panel{Input: p.input.View()}
	total := len(p.suggestions.Items())
	switch {
	case p.output.Heading != "":
		panel.Heading, panel.Lines = p.output.Heading, p.output.Lines
	case total == 0:
		panel.Lines = []string{"No matches"}
	default:
		panel.Options = &p.suggestions
		panel.Shortcuts = append(panel.Shortcuts, suggestionPosition{
			selected: p.suggestions.Index() + 1,
			total:    total,
		})
	}
	panel.Shortcuts = append(panel.Shortcuts, move, run, complete, closePrompt)
	return panel
}

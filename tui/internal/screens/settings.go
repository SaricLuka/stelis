package screens

import "github.com/SaricLuka/stelis/tui/internal/backend"

type settingsScreen struct{}

func (settingsScreen) view() screenView {
	return screenView{
		header: string(settings),
		body:   "Backend: " + backend.DefaultURL,
	}
}

package screens

import (
	"context"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/backend"
)

type healthResult string

type healthScreen struct {
	checking bool
	status   string
}

func (s *healthScreen) start(ctx context.Context) tea.Cmd {
	if s.checking {
		return nil
	}
	s.checking = true
	s.status = "Checking server health…"
	return func() tea.Msg {
		version, err := backend.CheckHealth(ctx)
		if err != nil {
			return healthResult(err.Error())
		}
		if strings.ContainsFunc(version, unicode.IsControl) {
			return healthResult("The server returned an invalid version.")
		}
		return healthResult("Server is healthy. Version " + version + ".")
	}
}

func (s *healthScreen) update(result healthResult) {
	s.checking = false
	s.status = string(result)
}

func (s *healthScreen) view() screenView {
	return screenView{
		header: string(health),
		body:   s.status,
	}
}

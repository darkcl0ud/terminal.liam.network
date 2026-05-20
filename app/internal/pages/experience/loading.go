package experience

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"terminal.liam.network/internal/constants"
)

type ExperienceLoaderMsg struct {
	complete bool
	err      error
}

func (m Model) updateLoading(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case ExperienceLoaderMsg:
		if msg.complete {
			m.phase = phaseReady
			m.err = msg.err
		} else {
			err := m.fetchExperience()
			return m, func() tea.Msg {
				return ExperienceLoaderMsg{complete: true, err: err}
			}
		}
	}
	return m, nil
}

func (m Model) viewLoading() string {
	var b strings.Builder
	b.WriteString("\n" + constants.Styles.Dim.Render("Loading experience...") + "\n")
	return b.String()
}

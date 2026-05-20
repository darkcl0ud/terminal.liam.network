package article

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"terminal.liam.network/internal/constants"
)

type ArticleLoaderMsg struct {
	complete bool
	err      error
	ID       string
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) updateLoading(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case ArticleLoaderMsg:
		if msg.complete {
			m.phase = phaseReady
			m.err = msg.err
		} else {
			err := m.fetchArticle(msg.ID)
			return m, func() tea.Msg {
				return ArticleLoaderMsg{complete: true, err: err}
			}
		}
	}
	return m, nil
}

func (m Model) viewLoading() string {
	var b strings.Builder
	b.WriteString("\n" + constants.Styles.Dim.Render("Loading articles...") + "\n")
	return b.String()
}

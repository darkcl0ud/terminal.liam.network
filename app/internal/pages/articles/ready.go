package articles

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/messages"
	"terminal.liam.network/internal/tools"
)

func (m Model) updateReady(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Back):
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.HomePage}
			}
		case key.Matches(msg, keys.Down):
			if len(m.articles)-1 > m.cursor {
				m.cursor++
			}
		case key.Matches(msg, keys.Up):
			if len(m.articles)-1 >= m.cursor && m.cursor != 0 {
				m.cursor--
			} else {
				m.cursor = 0
			}
		case key.Matches(msg, keys.Select):
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.ArticlePage, ReferenceId: m.articles[m.cursor].ID}
			}
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) viewReady() string {
	var b strings.Builder
	b.WriteString("\n" + constants.Styles.Title.Render("Articles") + "\n\n")

	if m.err != nil {
		b.WriteString(constants.Styles.Dim.Render(m.err.Error()) + "\n")
	} else {
		for idx, a := range m.articles {

			date := tools.ArticleDateExtractor(a.ID)
			item := constants.Styles.SecondaryTitle.Render(a.Title) + "  " + constants.Styles.Dim.Render(date) + "\n" + a.Summary
			if idx == m.cursor {
				item = constants.Styles.Selected.Render("▸ "+a.Title) + "  " + constants.Styles.Dim.Render(date) + "\n" + a.Summary
			}
			b.WriteString(item + "\n\n")
		}
	}

	b.WriteString("\n" + constants.Styles.Dim.Render(
		fmt.Sprintf("%s/%s · %s · %s",
			keys.Up.Help().Key, keys.Down.Help().Key,
			keys.Back.Help().Key+" "+keys.Back.Help().Desc,
			keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
		),
	) + "\n")

	return b.String()
}

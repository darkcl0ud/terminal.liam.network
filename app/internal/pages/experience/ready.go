package experience

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/messages"
)

func (m Model) updateReady(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.jobs)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Back):
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.HomePage}
			}
		case key.Matches(msg, keys.Select):
			m.phase = phaseJob
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.Certifications):
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.CertificationsPage}
			}
		}
	}
	return m, nil
}

func (m Model) viewReady() string {
	var b strings.Builder

	b.WriteString("\n" + constants.Styles.Title.Render("Experience") + "\n\n")

	if m.err != nil {
		b.WriteString(" " + constants.Styles.Dim.Render(m.err.Error()) + "\n")
		b.WriteString("\n " + constants.Styles.Dim.Render(
			fmt.Sprintf("%s · %s · %s",
				keys.Back.Help().Key+" "+keys.Back.Help().Desc,
				keys.Certifications.Help().Key+" "+keys.Certifications.Help().Desc,
				keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
			),
		) + "\n")
		return b.String()
	}
	if len(m.jobs) == 0 {
		b.WriteString(" " + constants.Styles.Dim.Render("No experience entries found.") + "\n")
		b.WriteString("\n " + constants.Styles.Dim.Render(
			fmt.Sprintf("%s · %s · %s",
				keys.Back.Help().Key+" "+keys.Back.Help().Desc,
				keys.Certifications.Help().Key+" "+keys.Certifications.Help().Desc,
				keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
			),
		) + "\n")
		return b.String()
	}

	for i, j := range m.jobs {
		var prefix string
		if i == m.cursor {
			prefix = "▸ "
		}
		line := fmt.Sprintf("%s — %s  %s", j.Role, j.Company, constants.Styles.Dim.Render(j.Period()))
		line = prefix + line
		if i == m.cursor {
			line = constants.Styles.Selected.Render(line)
		}
		b.WriteString(line + "\n")
	}

	b.WriteString("\n")
	b.WriteString("\n " + constants.Styles.Dim.Render(
		fmt.Sprintf("%s/%s · %s · %s · %s · %s",
			keys.Up.Help().Key, keys.Down.Help().Key,
			keys.Back.Help().Key+" "+keys.Back.Help().Desc,
			keys.Certifications.Help().Key+" "+keys.Certifications.Help().Desc,
			keys.Select.Help().Key+" "+keys.Select.Help().Desc,
			keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
		),
	) + "\n")

	return b.String()
}

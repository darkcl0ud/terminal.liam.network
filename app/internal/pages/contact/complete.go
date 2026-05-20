package contact

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/messages"
)

func (m Model) updateComplete(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Home):
			m.clearFields()
			m.refocus()
			m.phase = phaseForm
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.HomePage}
			}
		}
	}
	return m, nil
}

func (m Model) viewComplete() string {
	var b strings.Builder
	b.WriteString("\n" + constants.Styles.Title.Render("Get In Touch") + "\n\n\n")

	if m.err != nil {
		errorString := fmt.Sprintf("Failed to send with error: %s", m.err.Error())
		b.WriteString(errorString)
	} else {
		b.WriteString("Sent!" + "\n")
	}
	b.WriteString("\n" + constants.Styles.Dim.Render(
		fmt.Sprintf("%s",
			keys.Home.Help().Key+" "+keys.Home.Help().Desc,
		),
	) + "\n")
	return b.String()
}

package contact

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/messages"
)

type ContactDeliveryMsg struct {
	complete bool
	err      error
}

func (m Model) updateSending(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Abort):
			m.clearFields()
			m.refocus()
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.HomePage}
			}
		}
	case ContactDeliveryMsg:
		if msg.complete == true {
			m.phase = phaseComplete
		} else if msg.err != nil {
			m.phase = phaseComplete
			m.err = msg.err
		} else {
			err := m.sendMessage()
			return m, func() tea.Msg {
				return ContactDeliveryMsg{complete: true, err: err}
			}
		}
	}
	return m, nil
}

func (m Model) viewSending() string {
	var b strings.Builder
	b.WriteString("\n" + constants.Styles.Title.Render("Get In Touch") + "\n\n\n")

	b.WriteString("Sending..." + "\n")
	b.WriteString("\n" + constants.Styles.Dim.Render(
		fmt.Sprintf("%s",
			keys.Abort.Help().Key+" "+keys.Abort.Help().Desc,
		),
	) + "\n")
	return b.String()
}

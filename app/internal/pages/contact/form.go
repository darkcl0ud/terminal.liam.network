package contact

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/messages"
	"terminal.liam.network/internal/validation"
)

type field struct {
	input      textinput.Model
	validation string
	err        error
	prompt     string
}

func (m *Model) refocus() {
	for i := range m.fields {
		if i == int(m.cursor) {
			m.fields[i].input.Focus()
		} else {
			m.fields[i].input.Blur()
		}
	}
}

func (m Model) updateForm(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Abort):
			m.clearFields()
			m.refocus()
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.HomePage}
			}
		case key.Matches(msg, keys.Next):
			err := validation.Validate.Var(m.fields[m.cursor].input.Value(), m.fields[m.cursor].validation)
			if err != nil {
				m.fields[m.cursor].err = err
				return m, nil
			} else {
				m.fields[m.cursor].err = nil
			}
			if len(m.fields)-1 > int(m.cursor) {
				m.cursor++
				m.refocus()
				break
			} else {
				m.phase = phaseSending
				return m, func() tea.Msg {
					return ContactDeliveryMsg{}
				}
			}
		default:
			var cmd tea.Cmd
			m.fields[m.cursor].input, cmd = m.fields[m.cursor].input.Update(msg)
			switch m.cursor {
			case cursorName:
				m.form.Name = m.fields[m.cursor].input.Value()
			case cursorEmail:
				m.form.Email = m.fields[m.cursor].input.Value()
			case cursorMessages:
				m.form.Message = m.fields[m.cursor].input.Value()
			}

			return m, cmd
		}
	}
	return m, nil
}

func (m Model) viewForm() string {
	var b strings.Builder
	b.WriteString("\n" + constants.Styles.Title.Render("Get In Touch") + "\n\n")

	for _, f := range m.fields {
		b.WriteString(constants.Styles.Dim.Render(f.prompt) + "\n")
		b.WriteString(f.input.View())
		b.WriteString("\n\n")
		if f.err != nil {
			var errorMessage string
			switch m.cursor {
			case cursorName:
				errorMessage = "Name must be 1-64 characters long and can only contain letters, spaces and hyphens"
			case cursorEmail:
				errorMessage = "Must be a valid email"
			case cursorMessages:
				errorMessage = "Message must be 10-128 characters long and contain only letters, numbers, spaces, and these special characters .,-'"
			}
			b.WriteString(constants.Styles.Error.Render(errorMessage) + "\n\n")
		}
	}
	b.WriteString("\n" + constants.Styles.Dim.Render(
		fmt.Sprintf("%s · %s",
			keys.Next.Help().Key+" "+keys.Next.Help().Desc,
			keys.Abort.Help().Key+" "+keys.Abort.Help().Desc,
		),
	) + "\n")
	return b.String()
}

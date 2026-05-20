package experience

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"terminal.liam.network/internal/constants"
)

func (m Model) updateJob(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Back):
			m.phase = phaseReady
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) viewJob() string {
	var b strings.Builder

	job := m.jobs[m.cursor]

	title := constants.Styles.Title.Render(job.Role) + " at " + constants.Styles.Title.Render(job.Company)
	b.WriteString("\n")
	b.WriteString(title)
	b.WriteString("\n\n")

	for _, bullet := range job.Bullets {
		line := fmt.Sprintf(" • %s", bullet)
		b.WriteString(line + "\n")
	}

	b.WriteString("\n")
	b.WriteString("\n " + constants.Styles.Dim.Render(
		fmt.Sprintf("%s · %s · %s ",
			keys.Back.Help().Key+" "+keys.Back.Help().Desc,
			keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
			keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
		),
	) + "\n")
	return b.String()
}

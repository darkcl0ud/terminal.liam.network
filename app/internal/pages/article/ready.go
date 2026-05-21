package article

import (
	"fmt"
	"log"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/messages"
	"terminal.liam.network/internal/tools"
)

func (m Model) updateReady(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Back):
			m.phase = phaseLoading
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.ArticlesPage}
			}
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) viewReady() string {
	var b strings.Builder
	if m.err != nil {
		b.WriteString(constants.Styles.Dim.Render(m.err.Error()) + "\n")
	} else {
		date := tools.ArticleDateExtractor(m.article.ID)
		b.WriteString(constants.Styles.Title.Render(m.article.Title) + "\n")
		b.WriteString(constants.Styles.Dim.Render(date) + "\n")
		b.WriteString(m.article.Summary)
		b.WriteString("\n\n")
		renderer, err := glamour.NewTermRenderer(
			glamour.WithStandardStyle("dark"),
			glamour.WithWordWrap(0),
		)
		if err != nil {
			log.Println(err.Error())
			b.WriteString(constants.Styles.Dim.Render("unable to render content") + "\n")
		} else {
			articleString, err := renderer.RenderBytes(m.article.Content)
			if err != nil {
				log.Println(err.Error())
			}
			b.Write(articleString)
		}
	}

	b.WriteString("\n" + constants.Styles.Dim.Render(
		fmt.Sprintf("%s · %s",
			keys.Back.Help().Key+" "+keys.Back.Help().Desc,
			keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
		),
	) + "\n")

	return b.String()
}

package root

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	bm "github.com/charmbracelet/wish/bubbletea"
	"github.com/muesli/termenv"

	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/pages/article"
	"terminal.liam.network/internal/pages/articles"
	"terminal.liam.network/internal/pages/certifications"
	"terminal.liam.network/internal/pages/contact"
	"terminal.liam.network/internal/pages/experience"
	"terminal.liam.network/internal/pages/home"
	"terminal.liam.network/internal/view"

	"terminal.liam.network/internal/messages"
)

// rootModel is the only model the Bubble Tea runtime ever sees.
// It routes messages to whichever sub-model is currently active.
type rootModel struct {
	current        messages.Page
	width          int
	height         int
	termWidth      int
	termHeight     int
	home           home.Model
	experience     experience.Model
	certifications certifications.Model
	contact        contact.Model
	articles       articles.Model
	article        article.Model
	viewport       viewport.Model
	ready          bool
}

func newRootModel() rootModel {
	return rootModel{
		current:        messages.HomePage,
		home:           home.New(),
		experience:     experience.New(),
		certifications: certifications.New(),
		contact:        contact.New(),
		articles:       articles.New(),
		article:        article.New(),
	}
}

func (m rootModel) Init() tea.Cmd {
	return tea.Batch(
		m.certifications.Init(),
	)
}

func (m rootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {

	// 1. Handle navigation messages emitted by sub-models.
	case messages.NavigateMsg:
		m.current = msg.To
		switch msg.To {
		case messages.ArticlesPage:
			return m, func() tea.Msg {
				return articles.ArticleLoaderMsg{}
			}
		case messages.ArticlePage:
			return m, func() tea.Msg {
				return article.ArticleLoaderMsg{
					ID: msg.ReferenceId,
				}
			}
		case messages.ExperiencePage:
			return m, func() tea.Msg {
				return experience.ExperienceLoaderMsg{}
			}
		default:
			if m.ready {
				m.viewport.SetContent(m.renderActivePage())
				m.viewport.GotoTop()
			}
			return m, nil
		}

	case certifications.CertificationsLoadedMsg:
		var handled bool
		m.certifications, handled = certifications.ConsumeAsyncMsg(m.certifications, msg)
		if handled {
			if m.ready {
				m.viewport.SetContent(m.renderActivePage())
			}
			return m, nil
		}

	// 2. Handle global keys that work on every page.
	//    (ctrl+c is also handled inside pages, but having a
	//     root-level safety net is good practice.)
	case tea.WindowSizeMsg:
		w := 100
		h := 35
		m.width = min(w, msg.Width-5)
		m.height = min(h, msg.Height-2)
		m.termWidth = msg.Width
		m.termHeight = msg.Height
		if !m.ready {
			m.viewport = viewport.New(m.width, m.height)
			m.ready = true
		} else {
			m.viewport.Width = m.width
			m.viewport.Height = m.height
		}

		m.viewport.SetContent(m.renderActivePage())
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	// 4. Forward everything else to the active sub-model.
	var cmd tea.Cmd
	switch m.current {
	case messages.HomePage:
		m.home, cmd = m.home.Update(msg)
	case messages.ExperiencePage:
		m.experience, cmd = m.experience.Update(msg)
	case messages.CertificationsPage:
		m.certifications, cmd = m.certifications.Update(msg)
	case messages.ContactPage:
		m.contact, cmd = m.contact.Update(msg)
	case messages.ArticlesPage:
		m.articles, cmd = m.articles.Update(msg)
	case messages.ArticlePage:
		m.article, cmd = m.article.Update(msg)
	}
	cmds = append(cmds, cmd)
	if m.ready {
		m.viewport.SetContent(m.renderActivePage())
	}
	var vpCmd tea.Cmd
	m.viewport, vpCmd = m.viewport.Update(msg)
	cmds = append(cmds, vpCmd)

	return m, tea.Batch(cmds...)
}

func (m rootModel) renderActivePage() string {
	var v string
	switch m.current {
	case messages.HomePage:
		v = m.home.View()
	case messages.ExperiencePage:
		v = m.experience.View()
	case messages.CertificationsPage:
		v = m.certifications.View()
	case messages.ContactPage:
		v = m.contact.View()
	case messages.ArticlesPage:
		v = m.articles.View()
	case messages.ArticlePage:
		v = m.article.View()
	}
	var b strings.Builder
	lines := view.WrapPrefix(v, m.width, "  ")
	b.WriteString(strings.Join(lines, "\n"))
	return b.String()
}

func (m rootModel) View() string {
	if !m.ready {
		return constants.Styles.Dim.Render("Loading...")
	}

	renderedView := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(constants.AppColors.Primary)). // pick any color
		Render(m.viewport.View())

	return lipgloss.Place(
		m.termWidth, m.termHeight,
		lipgloss.Center, lipgloss.Center,
		renderedView,
	)
}

func TeaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	renderer := bm.MakeRenderer(s)
	lipgloss.SetDefaultRenderer(renderer)
	lipgloss.SetColorProfile(termenv.TrueColor)
	constants.BuildStyles()

	return newRootModel(), []tea.ProgramOption{tea.WithAltScreen()}
}

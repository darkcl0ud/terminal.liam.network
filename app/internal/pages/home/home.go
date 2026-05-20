// Package home is the landing page of the resume app.
package home

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/messages"
)

type coreSkill struct {
	skill       string
	description string
}

var coreSkills = []coreSkill{
	{
		skill:       "Security",
		description: "Architect solutions with a security by design approach. Ensuring robust and hardened systems are implemented.",
	},
	{
		skill:       "Cloud First",
		description: "Design solutions that are optimized for the cloud, using cloud native technologies and architectures.",
	},
	{
		skill:       "Serverless",
		description: "Taking proactive serverless first approaches where appropriate to reduce costs and improve scalability.",
	},
	{
		skill:       "Global Reach",
		description: "Design solutions that are optimized for global reach and scalability. Ensuring that solutions are designed to handle high traffic and scale with the business. ",
	},
	{
		skill:       "Architectural Patterns",
		description: "Design solutions following real world architectural patterns and best practices.",
	},
	{
		skill:       "Diagnosis",
		description: "Diagnose and troubleshoot complex issues with a deep understanding of the underlying infrastructure and systems.",
	},
}

// keyMap groups all keybindings the page responds to.
// Keeping these as a struct makes it easy to render help text
// and rebind keys later.
type keyMap struct {
	Experience key.Binding
	Articles   key.Binding
	Contact    key.Binding
	Quit       key.Binding
}

var keys = keyMap{
	Experience: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "experience"),
	),
	Articles: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "articles"),
	),
	Contact: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "contact me"),
	),
	Quit: constants.QuitKey,
}

// Model holds the home page state.
// Exported so the root model can hold a value of this type.
type Model struct{}

// New returns a ready-to-use home Model.
func New() Model {
	return Model{}
}

// Update handles messages directed at the home page.
// It returns a Model (not tea.Model) so the root can store it
// in a typed field without a type assertion.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Experience):
			// Emit a navigation message instead of switching pages
			// ourselves. The root model owns routing.
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.ExperiencePage}
			}
		case key.Matches(msg, keys.Articles):
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.ArticlesPage}
			}
		case key.Matches(msg, keys.Contact):
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.ContactPage}
			}
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		}
		return m, nil

	default:
		var cmd tea.Cmd
		return m, cmd
	}
}

// View renders the home page.
func (m Model) View() string {
	var b strings.Builder

	b.WriteString("\n" + constants.Styles.Title.Render("I build and architect in the cloud") + "\n\n")
	subtitle := "Senior Cloud Architect | Specialized in serverless architectures and cloud native applications. Background in military and national security."
	b.WriteString(subtitle)
	b.WriteString("\n\n\n")
	b.WriteString(constants.Styles.Title.Render("01// ") + constants.Styles.SecondaryTitle.Render("Core Skills") + "\n\n")
	for _, skill := range coreSkills {
		line := constants.Styles.SecondaryTitle.Render(skill.skill) + " | " + skill.description + "\n"
		b.WriteString(line)
	}
	b.WriteString("\n")
	return footer(&b)
}

func footer(b *strings.Builder) string {
	b.WriteString("\n " + constants.Styles.Dim.Render(
		fmt.Sprintf("%s · %s · %s · %s",
			keys.Experience.Help().Key+" "+keys.Experience.Help().Desc,
			keys.Articles.Help().Key+" "+keys.Articles.Help().Desc,
			keys.Contact.Help().Key+" "+keys.Contact.Help().Desc,
			keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
		),
	) + "\n")
	return b.String()
}

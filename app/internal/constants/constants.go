package constants

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
)

const (
	ExperienceURL     = "https://liam.network/data/experience.json"
	CertificationsURL = "https://liam.network/data/certifications.json"
	ContactURL        = "https://liam.network/api/contact-me"
	ArticlesListURL   = "https://liam.network/media/articles"
	ArticleURL        = "https://liam.network/media/articles/:id"
)

type colors struct {
	Primary   string
	Secondary string
	Tertiary  string
	Error     string
}

var AppColors = colors{
	Primary:   "#00F5FF",
	Secondary: "#000000",
	Tertiary:  "#4A9CA0",
	Error:     "#D92243",
}

type styles struct {
	Title          lipgloss.Style
	SecondaryTitle lipgloss.Style
	Selected       lipgloss.Style
	Dim            lipgloss.Style
	Error          lipgloss.Style
}

var Styles styles

func BuildStyles() {
	Styles = styles{
		Title:          lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(AppColors.Primary)),
		SecondaryTitle: lipgloss.NewStyle().Bold(true),
		Selected:       lipgloss.NewStyle().Foreground(lipgloss.Color(AppColors.Primary)).Bold(true),
		Dim:            lipgloss.NewStyle().Foreground(lipgloss.Color(AppColors.Tertiary)),
		Error:          lipgloss.NewStyle().Foreground(lipgloss.Color(AppColors.Error)),
	}
}

var QuitKey = key.NewBinding(
	key.WithKeys("q", "esc", "ctrl+c"),
	key.WithHelp("q", "quit"),
)

package certifications

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/messages"
	"terminal.liam.network/internal/types"
)

type CertificationsLoadedMsg struct {
	certifications []types.Certification
	err            error
}

type keyMap struct {
	Up   key.Binding
	Down key.Binding
	Back key.Binding
	Quit key.Binding
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Back: key.NewBinding(
		key.WithKeys("b", "backspace"),
		key.WithHelp("b", "back"),
	),
	Quit: constants.QuitKey,
}

type Model struct {
	cursor         int
	certifications []types.Certification
	ready          bool
	err            error
}

func New() Model {
	return Model{cursor: 0}
}

func fetchCertifications() tea.Msg {
	resp, err := http.Get(constants.CertificationsURL)
	if err != nil {
		return CertificationsLoadedMsg{err: errors.New("failed to fetch certifications data")}
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CertificationsLoadedMsg{err: fmt.Errorf("certifications API returned %s", resp.Status)}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return CertificationsLoadedMsg{err: errors.New("failed to read certifications data")}
	}

	var certifications []types.Certification
	if err := json.Unmarshal(body, &certifications); err != nil {
		return CertificationsLoadedMsg{err: errors.New("failed to parse certifications data")}
	}

	return CertificationsLoadedMsg{certifications: certifications}
}

func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		return fetchCertifications()
	}
}

func (m Model) applyLoaded(msg CertificationsLoadedMsg) Model {
	m.ready = true
	if msg.err != nil {
		m.err = msg.err
		return m
	}
	m.certifications = msg.certifications
	if m.cursor >= len(m.certifications) {
		m.cursor = 0
	}
	return m
}

func ConsumeAsyncMsg(m Model, msg tea.Msg) (Model, bool) {
	loaded, ok := msg.(CertificationsLoadedMsg)
	if !ok {
		return m, false
	}
	return m.applyLoaded(loaded), true
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.certifications)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Back):
			return m, func() tea.Msg {
				return messages.NavigateMsg{To: messages.ExperiencePage}
			}
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) View() string {
	var b strings.Builder

	b.WriteString("\n" + constants.Styles.Title.Render("Certifications") + "\n\n")

	if !m.ready {
		b.WriteString(" " + constants.Styles.Dim.Render("Loading…") + "\n")
		return footer(&b)
	}
	if m.err != nil {
		b.WriteString(" " + constants.Styles.Dim.Render(m.err.Error()) + "\n")
		return footer(&b)
	}
	if len(m.certifications) == 0 {
		b.WriteString(" " + constants.Styles.Dim.Render("No certifications found.") + "\n")
		return footer(&b)
	}

	for i, c := range m.certifications {
		var prefix string
		if i == m.cursor {
			prefix = "▸ "
		}
		line := fmt.Sprintf("%s — %s  %s", c.Title, c.Code, constants.Styles.Dim.Render(c.Period()))
		line = prefix + line
		if i == m.cursor {
			line = constants.Styles.Dim.Render(line)
		}
		b.WriteString(line + "\n")
	}

	b.WriteString("\n")

	return footer(&b)
}

func footer(b *strings.Builder) string {
	b.WriteString("\n " + constants.Styles.Dim.Render(
		fmt.Sprintf("%s/%s · %s · %s",
			keys.Up.Help().Key, keys.Down.Help().Key,
			keys.Back.Help().Key+" "+keys.Back.Help().Desc,
			keys.Quit.Help().Key+" "+keys.Quit.Help().Desc,
		),
	) + "\n")
	return b.String()
}

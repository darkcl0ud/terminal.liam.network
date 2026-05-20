// Package experience renders work history with simple
// up/down navigation between entries.
package experience

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/types"
)

type phase int

const (
	phaseLoading phase = iota
	phaseReady
	phaseJob
)

type keyMap struct {
	Up             key.Binding
	Down           key.Binding
	Back           key.Binding
	Quit           key.Binding
	Select         key.Binding
	Certifications key.Binding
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
	Select: key.NewBinding(
		key.WithKeys("enter", "space"),
		key.WithHelp("enter/space", "select"),
	),
	Back: key.NewBinding(
		key.WithKeys("b", "backspace"),
		key.WithHelp("b", "back"),
	),
	Quit: constants.QuitKey,
	Certifications: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "certifications"),
	),
}

type Model struct {
	cursor int
	jobs   []types.Job
	err    error
	phase  phase
}

func New() Model {
	return Model{}
}

func (m *Model) fetchExperience() error {
	resp, err := http.Get(constants.ExperienceURL)
	if err != nil {
		return errors.New("unable to fetch experience")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch for experience failed with code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.New("unable to read experience")
	}

	var jobs []types.Job
	if err := json.Unmarshal(body, &jobs); err != nil {
		return errors.New("unable to parse experience")
	}

	m.jobs = jobs
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch m.phase {
	case phaseLoading:
		return m.updateLoading(msg)
	case phaseReady:
		return m.updateReady(msg)
	case phaseJob:
		return m.updateJob(msg)
	}
	return m, nil
}

// View renders the list of jobs with bullets for the selected one.
func (m Model) View() string {
	switch m.phase {
	case phaseLoading:
		return m.viewLoading()
	case phaseReady:
		return m.viewReady()
	case phaseJob:
		return m.viewJob()
	}
	return ""
}

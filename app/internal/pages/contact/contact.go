package contact

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/types"
)

type phase int

type formstep int

const (
	phaseForm phase = iota
	phaseSending
	phaseComplete
)

const (
	cursorName formstep = iota
	cursorEmail
	cursorMessages
)

type keyMap struct {
	Abort key.Binding
	Next  key.Binding
	Home  key.Binding
}

var keys = keyMap{
	Abort: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "abort"),
	),
	Next: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "next"),
	),
	Home: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "home"),
	),
}

type Model struct {
	err    error
	cursor formstep
	phase  phase
	fields []field
	form   types.ContactForm
}

func (m *Model) sendMessage() error {
	body, err := json.Marshal(m.form)
	if err != nil {
		return errors.New("unable to marshal form content")
	}
	resp, err := http.Post(constants.ContactURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return errors.New("unable to post form")
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("message could not be sent with code %d", resp.StatusCode)
	}
	return nil
}

func New() Model {
	name := newField("John Smith", "Name", 64, "contactname")
	name.input.Focus()
	email := newField("hi@liam.network", "Email", 128, "email")
	message := newField("Hi there I wanted to get in touch and say hello.", "Message", 128, "contactmessage")
	return Model{cursor: 0, fields: []field{name, email, message}, phase: phaseForm}
}

func newField(placeholder, prompt string, charLimit int, validation string) field {
	ti := textinput.New()
	ti.Placeholder = placeholder + "\n\n"
	ti.Prompt = prompt + "\n"
	ti.CharLimit = charLimit
	ti.Width = 50
	return field{input: ti, validation: validation}
}

func (m *Model) clearFields() {
	for i := range m.fields {
		m.fields[i].input.Reset()
		m.fields[i].err = nil
	}
	m.err = nil
	m.cursor = 0
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch m.phase {
	case phaseForm:
		return m.updateForm(msg)
	case phaseSending:
		return m.updateSending(msg)
	case phaseComplete:
		return m.updateComplete(msg)
	default:
		return m, nil
	}
}

func (m Model) View() string {
	var b strings.Builder
	b.WriteString("\n" + constants.Styles.Title.Render("Get In Touch") + "\n\n\n")

	switch m.phase {
	case phaseForm:
		return m.viewForm()
	case phaseSending:
		return m.viewSending()
	case phaseComplete:
		return m.viewComplete()
	}

	return b.String()
}

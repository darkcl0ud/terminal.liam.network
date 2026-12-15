package articles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/tools"
	"terminal.liam.network/internal/types"
	"terminal.liam.network/internal/validation"
)

type phase int

const (
	phaseLoading phase = iota
	phaseReady
)

type keyMap struct {
	Back   key.Binding
	Up     key.Binding
	Down   key.Binding
	Select key.Binding
	Quit   key.Binding
}

var keys = keyMap{
	Back: key.NewBinding(
		key.WithKeys("b"),
		key.WithHelp("b", "back"),
	),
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
	Quit: constants.QuitKey,
}

type Model struct {
	err      error
	cursor   int
	phase    phase
	articles []types.Article
}

type fetchArticlesResponse struct {
	Articles []types.Article `json:"articles"`
}

func (m *Model) fetchArticles() error {
	u, err := url.Parse(constants.ArticlesListURL)
	if err != nil {
		return errors.New("unable to construct article url to fetch")
	}

	q := u.Query()
	q.Set("max", "10")
	articleListLength := len(m.articles)
	if articleListLength > 0 {
		cursor := m.articles[articleListLength-1].ID
		// The cursor is a previously received article id; validate before it
		// is placed in a query parameter.
		if err := validation.ValidateArticleID(cursor); err != nil {
			return fmt.Errorf("invalid article cursor: %w", err)
		}
		q.Set("cursor", cursor)
	}

	u.RawQuery = q.Encode()
	resp, body, err := tools.GetFromLiamNetwork(context.Background(), u.String())
	if err != nil {
		return errors.New("unable to fetch articles")
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("unable to fetch articles with code %d", resp.StatusCode)
	}

	newArticles := fetchArticlesResponse{}

	listBody, err := io.ReadAll(body)
	if err != nil {
		return fmt.Errorf("unable to read response body")
	}

	err = json.Unmarshal(listBody, &newArticles)

	if err != nil {
		return fmt.Errorf("unable to unmarshal response body")
	}

	m.articles = append(m.articles, newArticles.Articles...)

	return nil
}

func New() Model {
	articles := make([]types.Article, 0)
	return Model{cursor: 0, articles: articles, phase: phaseLoading}
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch m.phase {
	case phaseLoading:
		return m.updateLoading(msg)
	case phaseReady:
		return m.updateReady(msg)
	default:
		return m, nil
	}
}

func (m Model) View() string {
	var b strings.Builder
	b.WriteString("\n" + constants.Styles.Title.Render("Articles") + "\n\n\n")

	switch m.phase {
	case phaseLoading:
		return m.viewLoading()
	case phaseReady:
		return m.viewReady()
	}

	return b.String()
}

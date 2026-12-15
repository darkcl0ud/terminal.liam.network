package article

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"regexp"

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
	Back key.Binding
	Quit key.Binding
}

var keys = keyMap{
	Back: key.NewBinding(
		key.WithKeys("b"),
		key.WithHelp("b", "back"),
	),
	Quit: constants.QuitKey,
}

type Model struct {
	err     error
	phase   phase
	article types.Article
}

func New() Model {
	return Model{phase: phaseLoading}
}

func (m *Model) fetchArticle(id string) error {
	// The id must be a pure, plausibly-dated numeric token before it goes
	// anywhere near a URL. Validation rejects traversal fragments, encoded
	// characters, signs and arbitrary numeric values.
	if err := validation.ValidateArticleID(id); err != nil {
		return fmt.Errorf("invalid article id: %w", err)
	}

	// Build the URL structurally instead of by string substitution, then
	// assert scheme and host before issuing the request.
	u, err := url.Parse(constants.ArticleURL)
	if err != nil {
		return errors.New("invalid article url template")
	}
	articleURL := strings.ReplaceAll(u.Path, ":id", url.PathEscape(id))
	finalURL := u.Scheme + "://" + u.Host + articleURL

	resp, body, err := tools.GetFromLiamNetwork(context.Background(), finalURL)
	if err != nil {
		return errors.New("unable to fetch article")
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("unable to fetch articles with code %d", resp.StatusCode)
	}

	content, err := io.ReadAll(body)
	if err != nil {
		return fmt.Errorf("unable to read response body")
	}

	tagsString := resp.Header.Get("ldh-article-tags")
	parsedTags := []string{}
	err = json.Unmarshal([]byte(tagsString), &parsedTags)
	if err != nil {
		log.Println(err.Error())
	}

	re := regexp.MustCompile(`!\[\[([^\]]+)\]\]`)
	content = re.ReplaceAll(content, []byte(finalURL+"/$1"))

	m.article = types.Article{
		Content: content,
		ID:      resp.Header.Get("ldh-article-id"),
		Title:   resp.Header.Get("ldh-article-title"),
		Summary: resp.Header.Get("ldh-article-summary"),
		Tags:    parsedTags,
		Url:     finalURL,
	}

	return nil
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
	switch m.phase {
	case phaseLoading:
		return m.viewLoading()
	case phaseReady:
		return m.viewReady()
	}
	return ""
}

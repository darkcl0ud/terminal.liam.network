package article

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"

	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"terminal.liam.network/internal/constants"
	"terminal.liam.network/internal/types"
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
	url := strings.Replace(constants.ArticleURL, ":id", id, 1)
	resp, err := http.Get(url)
	if err != nil {
		return errors.New("unable to fetch articles")
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("unable to fetch articles with code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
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
	body = re.ReplaceAll(body, []byte(m.article.Url+"/$1"))

	m.article = types.Article{
		Content: body,
		ID:      resp.Header.Get("ldh-article-id"),
		Title:   resp.Header.Get("ldh-article-title"),
		Summary: resp.Header.Get("ldh-article-summary"),
		Tags:    parsedTags,
		Url:     url,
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

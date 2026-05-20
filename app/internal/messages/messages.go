package messages

import "terminal.liam.network/internal/types"

type Page int

const (
	HomePage Page = iota
	ExperiencePage
	CertificationsPage
	ContactPage
	ArticlesPage
	ArticlePage
)

type NavigateMsg struct {
	To          Page
	Job         types.Job
	ReferenceId string
}

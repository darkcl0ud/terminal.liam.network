package types

type Job struct {
	Role    string   `json:"title"`
	Company string   `json:"company"`
	From    string   `json:"from"`
	To      string   `json:"to"`
	Bullets []string `json:"experience"`
}

func (j Job) Period() string {
	if j.To == "" {
		return j.From
	}
	return j.From + " — " + j.To
}

type Certification struct {
	Title   string `json:"title"`
	Code    string `json:"code"`
	Issued  string `json:"issued"`
	Expires string `json:"expires"`
}

func (c Certification) Period() string {
	if c.Expires == "" {
		return c.Issued
	}
	return c.Issued + " — " + c.Expires
}

type ContactForm struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Message string `json:"message"`
}

type Article struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Tags    []string `json:"tags"`
	Content []byte   `json:"-"`
	Url     string   `json:"-"`
}

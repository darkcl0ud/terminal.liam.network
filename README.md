# terminal.liam.network

An SSH-accessible terminal portfolio — connect and browse résumé, work experience, certifications, articles, and a contact form from any shell.

```
ssh terminal.liam.network
```

Built with [Bubble Tea v2](https://charm.land/bubbletea/v2), served over SSH via [Wish v2](https://charm.land/wish/v2).

---

## Pages

| Key | Page | Description |
|-----|------|-------------|
| *(default)* | Home | Core skills overview |
| `e` | Experience | Work history, loaded from liam.network |
| `a` | Articles | Blog post list and reader |
| `c` | Contact | Send a message via a form |
| `q` / `esc` | — | Quit |

Certifications are fetched on startup and visible from the home page.

---

## Project structure

```
.
├── Dockerfile            # Multi-stage build (Go 1.25 → Alpine)
├── Makefile              # Build, run, and teardown helpers
├── docker-compose.yml    # Single-service compose (port 23234)
└── app/
    ├── cmd/sshportfolio/ # Entrypoint — starts the Wish SSH server
    └── internal/
        ├── constants/    # Colors, styles, external API URLs
        ├── messages/     # Navigation message types
        ├── pages/        # One package per page (home, experience, articles, article, certifications, contact)
        ├── tools/        # Shared HTTP helpers
        ├── types/        # Shared domain types
        ├── validation/   # Form input validation (go-playground/validator)
        └── view/         # Text wrapping utilities
```

---

## Running locally

**With Docker (recommended)**

```bash
make        # builds image and starts container
make stop   # stop container
make clean  # stop and remove container + image
```

**Without Docker**

```bash
cd app
go run cmd/sshportfolio/main.go
```

The server listens on `0.0.0.0:23234`. An SSH host key is generated at `.ssh/id_ed25519` on first run.

---

## Stack

| Concern | Library |
|---------|---------|
| TUI framework | `charm.land/bubbletea/v2` |
| TUI components | `charm.land/bubbles/v2` |
| Styling | `charm.land/lipgloss/v2` |
| Markdown rendering | `charm.land/glamour/v2` |
| SSH server | `charm.land/wish/v2` + `github.com/charmbracelet/ssh` |
| Form validation | `github.com/go-playground/validator/v10` |

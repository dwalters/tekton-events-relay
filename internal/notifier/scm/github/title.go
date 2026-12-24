package github

import (
	"fmt"
	"strings"
	"text/template"

	"go.uber.org/zap"

	"github.com/fabioluciano/tekton-events-relay/internal/domain"
	"github.com/fabioluciano/tekton-events-relay/internal/notifier/scm"
)

// maxCheckRunTitle keeps a check run's title to one line; GitHub cuts longer ones in its lists.
const maxCheckRunTitle = 255

// compileTitle compiles an action's title template; nil if it has none.
func compileTitle(text string) (*template.Template, error) {
	if text == "" {
		return nil, nil //nolint:nilnil // no template is not an error
	}
	tmpl, err := scm.CompileTemplate("title", text, nil)
	if err != nil {
		return nil, fmt.Errorf("compile title: %w", err)
	}
	return tmpl, nil
}

// renderTitle renders the line that GitHub shows beside a check, on one line and within limit.  It is fallback if there is no
// template, or if the template fails or renders to nothing: a check is not lost for its title.
func renderTitle(tmpl *template.Template, e *domain.Event, fallback string, limit int, log *zap.Logger) string {
	if tmpl == nil {
		return fallback
	}
	text, err := scm.RenderTemplate(tmpl, *e)
	if err != nil {
		log.Warn("title template execution failed", zap.Error(err))
		return fallback
	}
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return fallback
	}
	return scm.Truncate(text, limit)
}

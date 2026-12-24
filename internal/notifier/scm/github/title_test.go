package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/fabioluciano/tekton-events-relay/internal/domain"
)

func TestTitle(t *testing.T) {
	const tmpl = `{{range .Results}}{{if eq .Name "summary"}}{{.Value}}{{end}}{{end}}`
	summary := func(v string) []domain.Result { return []domain.Result{{Name: "summary", Value: v}} }
	for _, tt := range []struct {
		name, title           string
		results               []domain.Result
		wantCheck, wantStatus string
	}{
		{"no template", "", summary("x"), "Pipeline: run-1", "Done"},
		{"template", tmpl, summary("C:0 H:2\n"), "C:0 H:2", "C:0 H:2"},
		{"renders to nothing", tmpl, nil, "Pipeline: run-1", "Done"},
		{"fails", `{{.Nothing}}`, nil, "Pipeline: run-1", "Done"},
		{"too long", tmpl, summary(strings.Repeat("é", 300)), strings.Repeat("é", 252) + "...", strings.Repeat("é", 137) + "..."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = nil
				_ = json.NewDecoder(r.Body).Decode(&got)
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id": 1}`))
			}))
			defer server.Close()
			e := domain.Event{Provider: providerGitHub, CommitSHA: "0123abcd", Repo: domain.Repo{Owner: "o", Name: "r"}, RunName: "run-1",
				Context: "build", Description: "Done", State: domain.StateSuccess, Results: tt.results}

			check, err := NewCheckRunHandler(CheckRunConfig{Client: ghTestClient("t", server.URL), Title: tt.title}, zap.NewNop())
			if err != nil {
				t.Fatal(err)
			}
			if err := check.Handle(context.Background(), e); err != nil {
				t.Fatal(err)
			}
			if title := got["output"].(map[string]any)["title"]; title != tt.wantCheck {
				t.Errorf("title = %q, want %q", title, tt.wantCheck)
			}

			status, err := NewStatusReporterWithTitle(ghTestClient("t", server.URL), "github", tt.title, zap.NewNop())
			if err != nil {
				t.Fatal(err)
			}
			if err := status.Handle(context.Background(), e); err != nil {
				t.Fatal(err)
			}
			if got["description"] != tt.wantStatus {
				t.Errorf("description = %q, want %q", got["description"], tt.wantStatus)
			}
		})
	}
	if _, err := NewCheckRunHandler(CheckRunConfig{Title: "{{"}, zap.NewNop()); err == nil {
		t.Error("a title that does not parse should be refused")
	}
}

package jira

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostSearchHTMLBodyIsExplained(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body>Sign in</body></html>"))
	}))
	defer srv.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/rest/api/3/search/jql", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	msg := describeBadSearchBody(resp, []byte("<html><body>Sign in</body></html>"), http.ErrNotSupported)
	for _, want := range []string{"text/html", "jirafs doctor", "Sign in", "/rest/api/3/search/jql"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message missing %q: %s", want, msg)
		}
	}
}

func TestSearchFallsBackToLegacyWhenV3ReturnsHTML(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/rest/api/3/search/jql" {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>login</html>"))
			return
		}
		_, _ = w.Write([]byte(`{"issues":[],"total":0}`))
	}))
	defer srv.Close()
	c := NewJiraClient(srv.URL)
	if _, _, err := c.SearchIssues(context.Background(), "project = X"); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || paths[1] != "/rest/api/2/search" {
		t.Fatalf("paths = %v", paths)
	}
}

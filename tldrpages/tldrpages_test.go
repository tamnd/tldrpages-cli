package tldrpages_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/tldrpages-cli/tldrpages"
)

func newTestClient(ts *httptest.Server) *tldrpages.Client {
	cfg := tldrpages.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.IndexURL = ts.URL + "/index.json"
	cfg.Rate = 0
	return tldrpages.NewClient(cfg)
}

const samplePage = "# ls\n\n> List directory contents.\n\n- List files one per line:\n\n`ls -1`\n\n- List all files, including hidden:\n\n`ls -a`\n"

func TestFetchPage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "common/ls.md") {
			_, _ = w.Write([]byte(samplePage))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	page, err := c.FetchPage(context.Background(), "ls", []string{"common"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Name != "ls" {
		t.Errorf("Name = %q, want %q", page.Name, "ls")
	}
	if page.Platform != "common" {
		t.Errorf("Platform = %q, want %q", page.Platform, "common")
	}
	if !strings.Contains(page.Description, "List directory") {
		t.Errorf("Description = %q, want something about directory", page.Description)
	}
	if page.Examples != 2 {
		t.Errorf("Examples = %d, want 2", page.Examples)
	}
}

func TestFetchPageFallback(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "linux/apt.md") {
			_, _ = w.Write([]byte("# apt\n\n> Package manager.\n\n- Install:\n\n`apt install pkg`\n"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	page, err := c.FetchPage(context.Background(), "apt", []string{"common", "linux"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Platform != "linux" {
		t.Errorf("Platform = %q, want %q", page.Platform, "linux")
	}
}

func TestFetchIndex(t *testing.T) {
	// Use the v2+ targets format with os/language objects.
	indexJSON := `{"commands":[{"name":"ls","targets":[{"os":"common","language":"en"}]},{"name":"apt","targets":[{"os":"linux","language":"en"}]}],"language":"en","timestamp":"2024-01-01T00:00:00Z"}`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/index.json" {
			_, _ = w.Write([]byte(indexJSON))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	cmds, err := c.FetchIndex(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 2 {
		t.Fatalf("len(cmds) = %d, want 2", len(cmds))
	}
	if cmds[0].Name != "ls" {
		t.Errorf("cmds[0].Name = %q, want %q", cmds[0].Name, "ls")
	}
	if cmds[1].Platforms != "linux" {
		t.Errorf("cmds[1].Platforms = %q, want %q", cmds[1].Platforms, "linux")
	}
}

func TestFetchPageNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.FetchPage(context.Background(), "nosuchpage", []string{"common"})
	if err == nil {
		t.Error("expected error for missing page, got nil")
	}
}

func TestUserAgent(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte("# x\n\n> Test.\n"))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.FetchPage(context.Background(), "x", []string{"common"})
	if err != nil {
		t.Fatal(err)
	}
	if gotUA == "" {
		t.Error("request carried no User-Agent")
	}
}

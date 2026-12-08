package csscheck

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Site struct {
	Name  string
	Roots []string
}

// Suite lists editable sources, including watch-rss's hand-maintained dist.
var Suite = []Site{
	{"seckit", []string{"goutil/seckit/ui/secops-tokens.css", "goutil/seckit/ui/secops-shell.js", "goutil/seckit/ui/auth.html"}},
	{"dashboard-cves", []string{"dashboard-cves/web"}},
	{"dashboard-pentest", []string{"dashboard-pentest/frontend/src", "dashboard-pentest/frontend/index.html"}},
	{"dashboard-news", []string{"dashboard-news/web"}},
	{"dashboard-os", []string{"dashboard-os/pkg/web/templates"}},
	{"dashboard-rss", []string{"dashboard-rss/web"}},
	{"dashboard-article", []string{"dashboard-article/web/src", "dashboard-article/web/index.html"}},
	{"dashboard-leakscan", []string{"dashboard-leakscan/internal/web/assets"}},
	{"watch-version", []string{"watch-version/web/src", "watch-version/web/index.html"}},
	{"watch-cves", []string{"watch-cves/web/src", "watch-cves/web/index.html"}},
	{"watch-rss", []string{"watch-rss/dist", "watch-rss/internal/adminui"}},
}

type Source struct {
	Path string
	Text string
}

type Result struct {
	Site       string
	Files      int
	Violations []Violation
}

func ReadSources(root string, site Site) ([]Source, error) {
	var sources []Source
	for _, rel := range site.Roots {
		before := len(sources)
		err := filepath.WalkDir(filepath.Join(root, rel), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			switch filepath.Ext(path) {
			case ".css", ".html", ".js", ".jsx", ".ts", ".tsx", ".vue":
			default:
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("source symlink requires explicit inventory: %s", path)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sources = append(sources, Source{path, string(data)})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", site.Name, err)
		}
		if before == len(sources) {
			return nil, fmt.Errorf("%s: no UI sources in %s", site.Name, rel)
		}
	}
	return sources, nil
}

func CheckSuite(root string) ([]Result, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	shared, err := ReadSources(root, Suite[0])
	if err != nil {
		return nil, err
	}
	var results []Result
	for _, site := range Suite {
		sources, err := ReadSources(root, site)
		if err != nil {
			return nil, err
		}
		results = append(results, Result{site.Name, len(sources), Check(sources, shared)})
	}
	return results, nil
}

type Violation struct {
	Path     string
	Line     int
	Rule     string
	Selector string
	Value    string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s:%d: %s: %s: %s", v.Path, v.Line, v.Rule, strings.Join(strings.Fields(v.Selector), " "), v.Value)
}

package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSuiteNavArtifacts(t *testing.T) {
	root := strings.TrimSpace(os.Getenv("SECOPS_ROOT"))
	if root == "" {
		t.Skip("SECOPS_ROOT is not set; run make check-ui from goutil/seckit")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	navDir := filepath.Join(root, "navbar-security")
	entries, err := os.ReadDir(navDir)
	if err != nil {
		t.Fatalf("read navbar-security: %v", err)
	}

	var artifacts []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasPrefix(name, "nav") && strings.HasSuffix(name, ".json.html") {
			artifacts = append(artifacts, name)
		}
	}
	slices.Sort(artifacts)
	if want := []string{"nav.json.html", "nav2.json.html"}; !slices.Equal(artifacts, want) {
		t.Fatalf("suite navigation must keep exactly two artifacts, got %v want %v", artifacts, want)
	}

	contracts := []struct {
		file  string
		count int
	}{
		{file: "nav.json.html", count: 4},
		{file: "nav2.json.html", count: 2},
	}
	for _, contract := range contracts {
		t.Run(contract.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(navDir, contract.file))
			if err != nil {
				t.Fatal(err)
			}
			items, ok := parseJSONNav(bytes.TrimSpace(data))
			if !ok {
				t.Fatalf("%s is not a valid SecOps navigation payload", contract.file)
			}
			if len(items) != contract.count {
				t.Fatalf("%s has %d items, want %d", contract.file, len(items), contract.count)
			}
			seen := make(map[string]bool, len(items))
			for i, item := range items {
				if strings.TrimSpace(item.Key) == "" || strings.TrimSpace(item.Label) == "" {
					t.Errorf("%s item %d has an empty key or label: %+v", contract.file, i, item)
				}
				if seen[item.Key] {
					t.Errorf("%s item %d repeats key %q", contract.file, i, item.Key)
				}
				seen[item.Key] = true
				if !isSafeNavURL(item.URL) {
					t.Errorf("%s item %d has an unsafe URL: %q", contract.file, i, item.URL)
				}
			}
		})
	}
}

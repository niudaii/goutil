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
		file   string
		keys   []string
		labels []string
		urls   []string
	}{
		{
			file:   "nav.json.html",
			keys:   []string{"cves", "intel", "pentest", "leakscan"},
			labels: []string{"软件漏洞预警", "安全情报", "安全扫描任务", "敏感信息扫描"},
			urls: []string{
				"http://10.35.160.15:8090/",
				"https://dashboard-rss.ark.netease.com/",
				"https://dashboard-pentest.ark.netease.com/",
				"http://10.35.160.15:8791/",
			},
		},
		{
			file:   "nav2.json.html",
			keys:   []string{"office-cves", "os"},
			labels: []string{"办公软件漏洞看板", "操作系统补丁看板"},
			urls: []string{
				"https://dashboard-cves.ark.netease.com/",
				"https://dashboard-os.ark.netease.com/",
			},
		},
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
			if len(items) != len(contract.keys) {
				t.Fatalf("%s has %d items, want %d", contract.file, len(items), len(contract.keys))
			}
			for i, item := range items {
				if item.Key != contract.keys[i] || item.Label != contract.labels[i] || item.URL != contract.urls[i] {
					t.Errorf("%s item %d = %+v, want key=%q label=%q url=%q",
						contract.file, i, item, contract.keys[i], contract.labels[i], contract.urls[i])
				}
			}
		})
	}
}

package csscheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedlines(t *testing.T) {
	shared := []Source{{"tokens.css", `:root { --shadow-sm: none; --glass-blur: none; --radius-pill: 9999px; --border: #ddd; --shadow-glass: 0 4px 8px #000; }`}}
	for _, tc := range []struct {
		name, path, text, rule string
	}{
		{"shadow", "a.css", `.card { box-shadow: 0 2px 8px #000; }`, "flat-container"},
		{"shadow token", "a.css", `.panel { box-shadow: var(--shadow-glass); }`, "flat-container"},
		{"theme override", "a.css", `:root { --shadow-sm: none } [data-theme=dark] { --shadow-sm: 0 3px 9px black } .card { box-shadow: var(--shadow-sm) }`, "flat-container"},
		{"glass", "a.css", `.overlay { backdrop-filter: blur(8px); }`, "no-glass"},
		{"webkit glass", "a.css", `.header { -webkit-backdrop-filter: blur(2px); }`, "no-glass"},
		{"pill", "a.css", `.badge { border-radius: 999px; }`, "no-pill-badge"},
		{"pill token", "a.css", `.severity { border-radius: var(--radius-pill); }`, "no-pill-badge"},
		{"percent pill", "a.css", `.status-tag { border-radius: 50%; }`, "no-pill-badge"},
		{"row stripe", "a.css", `tr.selected { border-left: 3px solid red; }`, "no-row-stripe"},
		{"colored border token", "a.css", `tr.selected { border-left: 3px solid var(--border-danger); }`, "no-row-stripe"},
		{"neutral token whitespace", "a.css", `td { border-left: 1px solid var( --border ); }`, ""},
		{"row inset", "a.css", `.table-row:hover { box-shadow: inset 3px 0 0 blue; }`, "no-row-stripe"},
		{"nested", "a.css", `@media (width>10px) { .card { box-shadow: 0 2px 4px black; } }`, "flat-container"},
		{"html style", "a.html", `<style>.badge { border-radius: 9999px }</style>`, "no-pill-badge"},
		{"html attr", "a.html", `<div class="card" style="box-shadow: 0 2px 8px black"></div>`, "flat-container"},
		{"tailwind card", "card.tsx", `const classes = "relative bg-card shadow-sm hover:shadow-lg"`, "flat-container"},
		{"tailwind glass", "a.tsx", `<div className="md:backdrop-blur-sm" />`, "no-glass"},
		{"tailwind badge", "badge.tsx", `const classes = "rounded-full px-2"`, "no-pill-badge"},
		{"inline react glass", "a.tsx", `<div style={{backdropFilter: 'blur(8px)'}} />`, "no-glass"},
		{"inline react card", "a.tsx", `<Card style={{boxShadow: '0 2px 8px black'}} />`, "flat-container"},
		{"inline react card class", "a.tsx", `<div className="card" style={{boxShadow: '0 2px 8px black'}} />`, "flat-container"},
		{"react card class", "a.tsx", `<Card className="shadow-lg" />`, "flat-container"},
		{"apply", "a.css", `.card { @apply shadow-lg; }`, "flat-container"},
		{"js html", "a.js", "const view = `<div class=badge style=\"border-radius:999px\"></div>`", "no-pill-badge"},
		{"none", "a.css", `.card { box-shadow: none !important; backdrop-filter: none; }`, ""},
		{"disabled tokens", "a.css", `.card { box-shadow: var(--shadow-sm); backdrop-filter: var(--glass-blur); }`, ""},
		{"fallback none", "a.css", `.card { box-shadow: var(--missing, none); }`, ""},
		{"transition", "a.css", `.card { transition: box-shadow .2s; content: 'backdrop-filter: blur(8px);'; }`, ""},
		{"comment", "a.css", `/* .card { box-shadow: 0 2px 8px black } */ .badge { border-radius: 4px; }`, ""},
		{"js comment", "card.tsx", `// "bg-card shadow-lg"`, ""},
		{"style in block comment", "a.tsx", `/* <div style={{backdropFilter: 'blur(8px)'}} /> */`, ""},
		{"style in line comment", "a.tsx", "// <div style={{backdropFilter: 'blur(8px)'}} />\nconst ok = 1", ""},
		{"style comment at eof", "a.tsx", `// <div style={{backdropFilter: 'blur(8px)'}} />`, ""},
		{"incomplete string", "a.tsx", `'`, ""},
		{"utility reset", "card.tsx", `const classes = 'shadow-none hover:shadow-none transition-shadow'`, ""},
		{"dot", "a.html", `<div class="dot" style="border-radius:50%;box-shadow:0 0 0 2px green"></div>`, ""},
		{"kpi dot", "a.css", `.secops-kpi-dot {box-shadow:0 0 0 2px green}`, ""},
		{"background token not container", "a.tsx", `const classes = 'bg-card hover:bg-[var(--table-head)] shadow-sm'`, ""},
		{"descendant dot", "a.css", `.card .dot { border-radius:50%; box-shadow:0 0 0 2px green }`, ""},
		{"switch", "switch.tsx", `const classes = "rounded-full"`, ""},
		{"focus ring", "a.css", `.card input:focus { box-shadow: 0 0 0 2px blue; }`, ""},
		{"overlay shadow", "a.css", `.tooltip { box-shadow: var(--shadow-glass); }`, ""},
		{"reset stripe", "a.css", `tr { border-left: 0; }`, ""},
		{"neutral grid", "a.css", `td { border-left: 1px solid var(--border); }`, ""},
		{"unresolved", "a.css", `.card { box-shadow: var(--external); }`, ""},
		{"cycle", "a.css", `:root{--a:var(--b);--b:var(--a)} .card { box-shadow: var(--a); }`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Check([]Source{{tc.path, tc.text}}, shared)
			if tc.rule == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected violations: %v", got)
				}
				return
			}
			if len(got) == 0 {
				t.Fatalf("expected %s", tc.rule)
			}
			for _, v := range got {
				if v.Rule != tc.rule {
					t.Errorf("got %s, want %s", v.Rule, tc.rule)
				}
			}
		})
	}
}

func TestSourceLocations(t *testing.T) {
	text := "<html>\n<style>\n/* 中文 */\n.badge {\n border-radius: 999px;\n}\n</style></html>"
	got := Check([]Source{{"page.html", text}}, nil)
	if len(got) != 1 || got[0].Line != 5 {
		t.Fatalf("wrong location: %v", got)
	}
}

func TestSuiteInventory(t *testing.T) {
	root := t.TempDir()
	if len(Suite) != 11 {
		t.Fatalf("want shared library and ten sites: %d", len(Suite))
	}
	for _, site := range Suite {
		for _, rel := range site.Roots {
			path := filepath.Join(root, rel)
			if filepath.Ext(path) == "" {
				path = filepath.Join(path, "fixture.css")
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(`.card {box-shadow:none}`), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	results, err := CheckSuite(root)
	if err != nil || len(results) != 11 {
		t.Fatalf("results=%v err=%v", results, err)
	}
	for _, result := range results {
		if len(result.Violations) != 0 {
			t.Fatalf("clean inventory failed: %v", result)
		}
	}
	path := filepath.Join(root, "watch-rss/dist/fixture.css")
	if err := os.WriteFile(path, []byte(`.badge{border-radius:999px}`), 0o600); err != nil {
		t.Fatal(err)
	}
	results, err = CheckSuite(root)
	if err != nil || len(results[10].Violations) != 1 {
		t.Fatalf("handwritten dist not checked: %v %v", results, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckSuite(root); err == nil || !strings.Contains(err.Error(), "watch-rss") {
		t.Fatalf("missing source must fail: %v", err)
	}
}

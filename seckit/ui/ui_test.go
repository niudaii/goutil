package ui

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAssetsAndNavRoutes(t *testing.T) {
	resetNavCaches()
	t.Cleanup(resetNavCaches)

	defaults := []NavItem{
		{Key: "intel", Label: "Intel", URL: "https://intel.example.test"},
		{Key: "cves", Label: "CVEs", URL: "https://cves.example.test"},
		{Key: "unsafe", Label: "Bad", URL: "javascript:alert(1)"},
	}
	mux := http.NewServeMux()
	RegisterRoutes(mux, Config{Current: "cves", Defaults: defaults})

	for _, tc := range []struct {
		method      string
		path        string
		contentType string
		markers     []string
	}{
		{http.MethodGet, TokensCSSPath, "text/css", []string{"--primary: #2352c8", "--primary-btn:", "--primary-contrast:", "--soft: #edf1f8", "--glass-blur:", ".secops-seg", ".secops-kpi-strip", "prefers-reduced-transparency", "prefers-contrast: more"}},
		{http.MethodHead, TokensCSSPath, "text/css", nil},
		{http.MethodGet, ShellJSPath, "application/javascript", []string{"global.SecOps", "enhanceSearchInput", "copyIconSVG"}},
		{http.MethodHead, ShellJSPath, "application/javascript", nil},
		{http.MethodGet, NavJSONPath, "application/json", []string{`"current":"cves"`}},
		{http.MethodHead, NavJSONPath, "application/json", nil},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s status=%d", tc.method, tc.path, rec.Code)
		}
		if !strings.Contains(rec.Header().Get("Content-Type"), tc.contentType) {
			t.Fatalf("%s %s content-type=%q", tc.method, tc.path, rec.Header().Get("Content-Type"))
		}
		if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s %s missing cache/nosniff headers: %+v", tc.method, tc.path, rec.Header())
		}
		if tc.method == http.MethodHead && rec.Body.Len() != 0 {
			t.Fatalf("HEAD %s returned body length %d", tc.path, rec.Body.Len())
		}
		for _, marker := range tc.markers {
			if !strings.Contains(rec.Body.String(), marker) {
				t.Fatalf("%s body missing %q", tc.path, marker)
			}
		}
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, NavJSONPath, nil))
	var nav NavResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &nav); err != nil {
		t.Fatal(err)
	}
	if nav.Current != "cves" || len(nav.Items) != 2 || nav.Source != "local" {
		t.Fatalf("unexpected nav response (unsafe URL should be dropped): %+v", nav)
	}
}

func TestTokenContrast(t *testing.T) {
	data, err := assets.ReadFile("secops-tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(data)
	light := tokenBlock(t, css, ":root {")
	dark := tokenBlock(t, css, `:root[data-theme="dark"] {`)
	for _, tc := range []struct {
		theme  string
		block  map[string]string
		bgName string
		fg     []string
	}{
		{"light", light, "--surface", []string{"--muted", "--subtle", "--critical", "--high", "--medium", "--low"}},
		{"light", light, "--bg", []string{"--subtle", "--medium"}},
		{"dark", dark, "--surface", []string{"--muted", "--subtle", "--primary", "--critical", "--high", "--medium", "--low"}},
		{"dark", dark, "--soft", []string{"--muted", "--subtle", "--primary"}},
	} {
		bg := tc.block[tc.bgName]
		if bg == "" {
			t.Fatalf("%s theme missing %s", tc.theme, tc.bgName)
		}
		for _, name := range tc.fg {
			fg := tc.block[name]
			if fg == "" {
				t.Fatalf("%s theme missing %s", tc.theme, name)
			}
			if got := contrastRatio(t, fg, bg); got < 4.5 {
				t.Errorf("%s %s on %s contrast %.2f < 4.5", tc.theme, name, tc.bgName, got)
			}
		}
	}
}

func TestFontStackAndStickyFocusOffset(t *testing.T) {
	data, err := assets.ReadFile("secops-tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(data)
	if strings.Contains(css, `"system-ui"`) {
		t.Error(`system-ui must be an unquoted generic family keyword`)
	}
	if !strings.Contains(css, "system-ui, sans-serif") {
		t.Error("font stack must end with the generic system-ui and sans-serif families")
	}
	if !strings.Contains(css, "scroll-padding-top: 64px") {
		t.Error("html must reserve the sticky header height when scrolling focus into view")
	}
	if !strings.Contains(css, "scroll-margin-block: 64px 8px") {
		t.Error("focus targets must scroll clear of the sticky header")
	}
}

func TestSuiteNavVisualContract(t *testing.T) {
	data, err := assets.ReadFile("secops-tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(data)
	nav := styleBlock(t, css, ".secops-nav {")
	item := styleBlock(t, css, ".secops-nav-item {")
	active := styleBlock(t, css, `.secops-nav-item.is-active,
.secops-nav-item[aria-current="page"] {`)

	for _, want := range []string{
		"gap: 4px;",
		"padding: 2px;",
		"border-radius: var(--radius-md);",
		"background: var(--soft);",
		"border: 1px solid var(--border);",
	} {
		if !strings.Contains(nav, want) {
			t.Errorf("suite nav missing %q", want)
		}
	}
	for _, want := range []string{
		"height: 28px;",
		"padding: 0 10px;",
		"border-radius: var(--radius-sm);",
		"font-size: 12.5px;",
		"font-weight: 500;",
	} {
		if !strings.Contains(item, want) {
			t.Errorf("suite nav item missing %q", want)
		}
	}
	for _, want := range []string{
		"background: var(--surface);",
		"color: var(--primary);",
		"font-weight: 600;",
	} {
		if !strings.Contains(active, want) {
			t.Errorf("active suite nav item missing %q", want)
		}
	}
	for _, forbidden := range []string{"box-shadow", "border:"} {
		if strings.Contains(active, forbidden) {
			t.Errorf("active suite nav item must not set %s", forbidden)
		}
	}

	shell, err := assets.ReadFile("secops-shell.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`searchParams.get('current')`,
		`function autoNavKey(items)`,
		`itemURL.origin !== pageURL.origin`,
		`function resolveActiveNavKey(items, current, explicit)`,
		`data.source === 'remote'`,
		`function mountAutomaticNavs()`,
		`new global.MutationObserver`,
		`autoMount: true`,
		`container.scrollWidth > container.clientWidth`,
		`container.scrollLeft +=`,
	} {
		if !strings.Contains(string(shell), want) {
			t.Errorf("suite nav shell missing current override %q", want)
		}
	}
}

func styleBlock(t *testing.T, css, selector string) string {
	t.Helper()
	start := strings.Index(css, selector)
	if start < 0 {
		t.Fatalf("selector %q not found", selector)
	}
	start += len(selector)
	end := strings.Index(css[start:], "}")
	if end < 0 {
		t.Fatalf("selector %q block not closed", selector)
	}
	return css[start : start+end]
}

func tokenBlock(t *testing.T, css, selector string) map[string]string {
	t.Helper()
	start := strings.Index(css, selector)
	if start < 0 {
		t.Fatalf("selector %q not found", selector)
	}
	start += len(selector)
	end := strings.Index(css[start:], "}")
	if end < 0 {
		t.Fatalf("selector %q block not closed", selector)
	}
	tokens := make(map[string]string)
	for _, match := range regexp.MustCompile(`(--[\w-]+):\s*(#[0-9a-fA-F]{6})`).FindAllStringSubmatch(css[start:start+end], -1) {
		tokens[match[1]] = match[2]
	}
	return tokens
}

func contrastRatio(t *testing.T, fg, bg string) float64 {
	t.Helper()
	f, b := relativeLuminance(t, fg), relativeLuminance(t, bg)
	if f < b {
		f, b = b, f
	}
	return (f + 0.05) / (b + 0.05)
}

func relativeLuminance(t *testing.T, hex string) float64 {
	t.Helper()
	if len(hex) != 7 || hex[0] != '#' {
		t.Fatalf("invalid hex color %q", hex)
	}
	channel := func(offset int) float64 {
		value, err := strconv.ParseUint(hex[offset:offset+2], 16, 8)
		if err != nil {
			t.Fatalf("invalid hex color %q: %v", hex, err)
		}
		c := float64(value) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 3)
	}
	return 0.2126*channel(1) + 0.7152*channel(3) + 0.0722*channel(5)
}

func TestResolveNavEnvOverrides(t *testing.T) {
	resetNavCaches()
	t.Cleanup(resetNavCaches)

	defaults := []NavItem{
		{Key: "intel", Label: "Intel", URL: "https://intel.example.test"},
		{Key: "cves", Label: "CVEs", URL: "https://cves.example.test"},
	}

	t.Setenv("SECOPS_NAV_INTEL_URL", "https://custom-intel.example.test")
	t.Setenv("SECOPS_NAV_CVES_URL", "-")
	items := ResolveNav(defaults)
	if len(items) != 1 || items[0].Key != "intel" || items[0].URL != "https://custom-intel.example.test" {
		t.Fatalf("per-key override failed: %+v", items)
	}

	t.Setenv("SECOPS_NAV_JSON", `[{"key":"news","label":"News","url":"/news"},{"key":"bad","label":"Bad","url":"//evil.example.test"}]`)
	jsonItems := ResolveNav(defaults)
	if len(jsonItems) != 1 || jsonItems[0].Key != "news" || jsonItems[0].URL != "/news" {
		t.Fatalf("SECOPS_NAV_JSON override failed: %+v", jsonItems)
	}

	t.Setenv("SECOPS_NAV_JSON", `{"items":[{"key":"os","label":"OS","url":"https://os.example.test"}]}`)
	wrappedItems := ResolveNav(defaults)
	if len(wrappedItems) != 1 || wrappedItems[0].Key != "os" {
		t.Fatalf("SECOPS_NAV_JSON wrapper override failed: %+v", wrappedItems)
	}
}

func TestResolveNavFileHotReload(t *testing.T) {
	resetNavCaches()
	t.Cleanup(resetNavCaches)

	dir := t.TempDir()
	navPath := filepath.Join(dir, "nav.json")
	writeFile := func(content string, mod time.Time) {
		t.Helper()
		if err := os.WriteFile(navPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(navPath, mod, mod); err != nil {
			t.Fatal(err)
		}
	}

	t1 := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	writeFile(`[{"key":"intel","label":"Intel V1","url":"https://intel-v1.example.test"}]`, t1)
	t.Setenv("SECOPS_NAV_FILE", navPath)

	defaults := []NavItem{{Key: "fallback", Label: "Fallback", URL: "https://fallback.example.test"}}
	v1 := ResolveNav(defaults)
	if len(v1) != 1 || v1[0].Label != "Intel V1" {
		t.Fatalf("expected v1 from SECOPS_NAV_FILE, got %+v", v1)
	}

	// Rewrite file with updated mtime -> immediate hot reload without restart.
	t2 := t1.Add(2 * time.Second)
	writeFile(`{"items":[{"key":"intel","label":"Intel V2","url":"https://intel-v2.example.test"},{"key":"bad","label":"Bad","url":"javascript:alert(1)"}]}`, t2)
	v2 := ResolveNav(defaults)
	if len(v2) != 1 || v2[0].Label != "Intel V2" || v2[0].URL != "https://intel-v2.example.test" {
		t.Fatalf("expected hot-reloaded v2 from SECOPS_NAV_FILE, got %+v", v2)
	}

	// Corrupt file temporarily -> stale-while-error fallback keeps last known good v2.
	t3 := t2.Add(2 * time.Second)
	writeFile(`{not-json`, t3)
	stale := ResolveNav(defaults)
	if len(stale) != 1 || stale[0].Label != "Intel V2" {
		t.Fatalf("expected stale v2 fallback on corrupt SECOPS_NAV_FILE, got %+v", stale)
	}
}

func TestResolveNavURLRealTimeAndFallback(t *testing.T) {
	resetNavCaches()
	t.Cleanup(resetNavCaches)

	var version atomic.Int32
	version.Store(1)
	var failUpstream atomic.Bool
	var hits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if failUpstream.Load() {
			http.Error(w, "upstream down", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if version.Load() == 1 {
			_, _ = w.Write([]byte(`{"items":[{"key":"intel","label":"Live V1","url":"https://v1.example.test"},{"key":"bad","label":"Bad","url":"javascript:alert(1)"}]}`))
		} else {
			_, _ = w.Write([]byte(`{"items":[{"key":"intel","label":"Live V2","url":"https://v2.example.test"}]}`))
		}
	}))
	defer srv.Close()

	now := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	navNow = func() time.Time { return now }

	t.Setenv("SECOPS_NAV_URL", srv.URL)
	t.Setenv("SECOPS_NAV_CACHE_TTL", "10s")
	defaults := []NavItem{{Key: "fallback", Label: "Fallback", URL: "https://fallback.example.test"}}

	// Initial fetch gets V1 and drops unsafe URL.
	got1 := ResolveNav(defaults)
	if len(got1) != 1 || got1[0].Label != "Live V1" {
		t.Fatalf("expected Live V1, got %+v", got1)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected 1 upstream hit, got %d", hits.Load())
	}

	// Upstream changes to V2, within TTL returns cached V1 without upstream hit.
	version.Store(2)
	now = now.Add(5 * time.Second)
	gotCached := ResolveNav(defaults)
	if len(gotCached) != 1 || gotCached[0].Label != "Live V1" || hits.Load() != 1 {
		t.Fatalf("expected cached Live V1 within TTL, got %+v (hits=%d)", gotCached, hits.Load())
	}

	// Advance past TTL -> fetches Live V2.
	now = now.Add(10 * time.Second)
	got2 := ResolveNav(defaults)
	if len(got2) != 1 || got2[0].Label != "Live V2" || hits.Load() != 2 {
		t.Fatalf("expected Live V2 after TTL expiry, got %+v (hits=%d)", got2, hits.Load())
	}

	// Expire TTL again while upstream returns 500 -> returns stale Live V2.
	failUpstream.Store(true)
	now = now.Add(15 * time.Second)
	gotStale := ResolveNav(defaults)
	if len(gotStale) != 1 || gotStale[0].Label != "Live V2" || hits.Load() != 3 {
		t.Fatalf("expected stale Live V2 fallback on 500, got %+v (hits=%d)", gotStale, hits.Load())
	}
}

func TestResolveNavWithSourceRemote(t *testing.T) {
	resetNavCaches()
	t.Cleanup(resetNavCaches)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"key":"cves","label":"CVEs","url":"https://cves.example.test"}]}`))
	}))
	defer srv.Close()

	t.Setenv("SECOPS_NAV_URL", srv.URL)
	items, source := ResolveNavWithSource(nil)
	if source != "remote" || len(items) != 1 || items[0].Key != "cves" {
		t.Fatalf("centralized navigation source not reported: source=%q items=%+v", source, items)
	}
}

func TestResolveNavURLHTMLHostedJSON(t *testing.T) {
	resetNavCaches()
	t.Cleanup(resetNavCaches)

	var mode atomic.Int32
	mode.Store(1)
	var sawAccept atomic.Value

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAccept.Store(r.Header.Get("Accept"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if mode.Load() == 1 {
			// Static nav.json.html storing BOM + raw JSON array under text/html Content-Type
			_, _ = w.Write([]byte("\xef\xbb\xbf" + `[{"key":"intel","label":"HTML Raw JSON","url":"https://raw-html.example.test"}]`))
			return
		}
		// Static nav.json.html wrapping embedded <script type="application/json">
		_, _ = w.Write([]byte(`<!doctype html><html><head><script>var ignore=1;</script><script id="secops-nav" type="application/json">` + "\xef\xbb\xbf" + `{"items":[{"key":"cves","label":"Embedded JSON","url":"https://embedded.example.test"}]}</script></head><body></body></html>`))
	}))
	defer srv.Close()

	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	navNow = func() time.Time { return now }

	t.Setenv("SECOPS_NAV_URL", srv.URL+"/nav.json.html")
	t.Setenv("SECOPS_NAV_CACHE_TTL", "5s")
	defaults := []NavItem{{Key: "fallback", Label: "Fallback", URL: "https://fallback.example.test"}}

	gotRaw := ResolveNav(defaults)
	if len(gotRaw) != 1 || gotRaw[0].Label != "HTML Raw JSON" {
		t.Fatalf("expected raw JSON over text/html, got %+v", gotRaw)
	}
	if accept, _ := sawAccept.Load().(string); !strings.Contains(accept, "text/html") {
		t.Fatalf("expected Accept header to include text/html, got %q", accept)
	}

	mode.Store(2)
	now = now.Add(10 * time.Second)
	gotEmbedded := ResolveNav(defaults)
	if len(gotEmbedded) != 1 || gotEmbedded[0].Key != "cves" || gotEmbedded[0].Label != "Embedded JSON" {
		t.Fatalf("expected embedded <script type=application/json>, got %+v", gotEmbedded)
	}
}

func TestRenderAuthPage(t *testing.T) {
	rec := httptest.NewRecorder()
	RenderAuthPage(rec, http.StatusForbidden, AuthPageData{
		Title:      "Dashboard Login",
		Heading:    "Security Dashboard",
		Subtitle:   "SecOps · UTC+8",
		Message:    "Please sign in.",
		Error:      "Access denied for this account.",
		LoginURL:   "/auth/login",
		LoginLabel: "Sign in with SSO",
		LogoURL:    "/logo.svg",
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d, want 403", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{TokensCSSPath, ShellJSPath, "Security Dashboard", "Access denied for this account.", `href="/auth/login"`, "Sign in with SSO", `src="/logo.svg"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("auth page missing %q: %s", want, body)
		}
	}
	if strings.Contains(body, "<style") || strings.Contains(body, "<script>") {
		t.Fatalf("auth page must not contain inline style/script tags: %s", body)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "style-src 'self'") || !strings.Contains(csp, "script-src 'self'") {
		t.Fatalf("unexpected CSP header: %q", csp)
	}
}

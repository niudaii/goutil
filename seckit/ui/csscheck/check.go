package csscheck

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

type declaration struct {
	selector, property, value string
	offset                    int
}

type document struct {
	source  Source
	decls   []declaration
	classes []declaration
}

var (
	variable       = regexp.MustCompile(`var\(\s*(--[\w-]+)\s*(?:,\s*([^()]*))?\)`)
	number         = regexp.MustCompile(`(?i)([0-9]*\.?[0-9]+)(px|rem|em|%)`)
	container      = regexp.MustCompile(`(?i)(^|[.#\s"'=/_-])(card|panel|table|kpi|masthead|topbar|header|frame|container)([\s.#:"'\[=/_-]|$)`)
	badge          = regexp.MustCompile(`(?i)(badge|severity|level-tag|status-tag|status-badge|pill|chip)`)
	row            = regexp.MustCompile(`(?i)(^|[.#\s"'=/_-])(tr|td|row|table-row)([\s.#:"'\[=/_-]|$)`)
	shadowUtility  = regexp.MustCompile(`^(inset-)?shadow($|-(2xs|xs|sm|md|lg|xl|2xl|\[))`)
	objectStyle    = regexp.MustCompile(`(?s)style\s*=\s*\{\{(.*?)\}\}`)
	objectProperty = regexp.MustCompile(`(boxShadow|backdropFilter|WebkitBackdropFilter|borderRadius|borderLeft)\s*:\s*['"]([^'"]*)['"]`)
	nonContainer   = regexp.MustCompile(`(?i)(dot|led|icon|thumb|signal)([.#:\s_-]|$)`)
	colorUtility   = regexp.MustCompile(`\b(bg-card|text-card-foreground)(/[^\s]+)?\b`)
)

func Check(sources, shared []Source) []Violation {
	vars := map[string][]string{}
	var docs []document
	for _, source := range append(append([]Source{}, shared...), sources...) {
		doc := parse(source)
		for _, d := range doc.decls {
			if strings.HasPrefix(d.property, "--") {
				vars[d.property] = append(vars[d.property], d.value)
			}
		}
		docs = append(docs, doc)
	}
	var violations []Violation
	for _, doc := range docs[len(shared):] {
		add := func(d declaration, rule string) {
			violations = append(violations, Violation{doc.source.Path, 1 + strings.Count(doc.source.Text[:d.offset], "\n"), rule, d.selector, d.property + ": " + d.value})
		}
		for _, d := range doc.decls {
			value := resolve(strings.ToLower(d.value), vars, nil)
			for _, selector := range splitSelectors(d.selector) {
				subject := subjectOf(selector)
				switch d.property {
				case "backdrop-filter", "-webkit-backdrop-filter":
					if !inactive(value) && !strings.Contains(value, "var(") {
						add(d, "no-glass")
					}
				case "box-shadow":
					if isContainer(subject) && !row.MatchString(subject) && !strings.Contains(selector, ":focus") && !inactive(value) && !strings.Contains(value, "var(") {
						add(d, "flat-container")
					}
					if row.MatchString(subject) && leftInset(value) {
						add(d, "no-row-stripe")
					}
				case "border-radius":
					if badge.MatchString(subject) && pillRadius(value) {
						add(d, "no-pill-badge")
					}
				case "border-left", "border-inline-start":
					if row.MatchString(subject) && !inactive(value) && !strings.Contains(value, "transparent") && !neutralBorder(d.value) {
						add(d, "no-row-stripe")
					}
				}
			}
		}
		for _, d := range doc.classes {
			tokenOffset := 0
			for _, token := range strings.Fields(d.value) {
				at := strings.Index(d.value[tokenOffset:], token) + tokenOffset
				tokenOffset = at + len(token)
				token = strings.Trim(token, "'\"`{}")
				utility := utilityOf(token)
				rule := ""
				switch {
				case strings.HasPrefix(utility, "backdrop-blur") && utility != "backdrop-blur-none" && utility != "backdrop-blur-0":
					rule = "no-glass"
				case shadowUtility.MatchString(utility) && utilityContainer(d.selector) && !strings.Contains(token, "focus"):
					rule = "flat-container"
				case (utility == "rounded-full" || strings.HasPrefix(utility, "rounded-[") && pillRadius(strings.TrimSuffix(strings.TrimPrefix(utility, "rounded-["), "]"))) && badge.MatchString(d.selector):
					rule = "no-pill-badge"
				}
				if rule != "" {
					copy := d
					copy.value = token
					copy.offset += at
					copy.selector = filepath.Base(doc.source.Path)
					add(copy, rule)
				}
			}
		}
	}
	return violations
}

func isContainer(context string) bool {
	context = colorUtility.ReplaceAllString(context, "")
	return container.MatchString(context) && !nonContainer.MatchString(context)
}

func utilityContainer(context string) bool {
	var names []string
	for _, token := range strings.Fields(context) {
		utility := utilityOf(token)
		if strings.Contains(token, "[") || strings.HasPrefix(utility, "bg-") || strings.HasPrefix(utility, "text-") {
			continue
		}
		names = append(names, token)
	}
	return isContainer(strings.Join(names, " "))
}

func resolve(value string, vars map[string][]string, seen map[string]bool) string {
	return variable.ReplaceAllStringFunc(value, func(match string) string {
		parts := variable.FindStringSubmatch(match)
		if seen[parts[1]] {
			return match
		}
		next := map[string]bool{}
		for k, v := range seen {
			next[k] = v
		}
		next[parts[1]] = true
		values := vars[parts[1]]
		if len(values) == 0 && parts[2] != "" {
			values = []string{parts[2]}
		}
		if len(values) == 0 {
			return match
		}
		var resolved []string
		for _, v := range values {
			resolved = append(resolved, resolve(v, vars, next))
		}
		return strings.Join(resolved, ", ")
	})
}

func inactive(value string) bool {
	value = strings.ReplaceAll(value, "!important", "")
	for _, v := range strings.Split(value, ",") {
		switch strings.TrimSpace(v) {
		case "none", "0", "0px", "initial", "unset", "revert", "revert-layer":
		default:
			return false
		}
	}
	return true
}

func pillRadius(value string) bool {
	for _, match := range number.FindAllStringSubmatch(value, -1) {
		n, _ := strconv.ParseFloat(match[1], 64)
		if match[2] == "px" && n >= 999 || (match[2] == "em" || match[2] == "rem") && n >= 60 || match[2] == "%" && n >= 50 {
			return true
		}
	}
	return false
}

func neutralBorder(value string) bool {
	return neutralBorderToken.MatchString(value)
}

var neutralBorderToken = regexp.MustCompile(`var\(\s*--(?:border|grid-line)\s*[,)]`)

var insetStripe = regexp.MustCompile(`inset\s+(-?[1-9][0-9]*(?:\.[0-9]+)?(?:px|rem|em))\s+0(?:px)?\s+0(?:px)?`)

func leftInset(value string) bool { return insetStripe.MatchString(value) }

func utilityOf(token string) string {
	depth, start := 0, 0
	for i, c := range token {
		switch c {
		case '[', '(':
			depth++
		case ']', ')':
			depth--
		case ':':
			if depth == 0 {
				start = i + 1
			}
		}
	}
	return strings.Trim(token[start:], "!")
}

func subjectOf(selector string) string {
	depth, start := 0, 0
	for i, c := range selector {
		switch c {
		case '[', '(':
			depth++
		case ']', ')':
			depth--
		case ' ', '\n', '\t', '>', '+', '~':
			if depth == 0 {
				start = i + 1
			}
		}
	}
	return selector[start:]
}

func splitSelectors(selector string) []string {
	var parts []string
	start, depth := 0, 0
	for i, c := range selector {
		switch c {
		case '[', '(':
			depth++
		case ']', ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(selector[start:i]))
				start = i + 1
			}
		}
	}
	return append(parts, strings.TrimSpace(selector[start:]))
}

func parse(source Source) document {
	doc := document{source: source}
	switch filepath.Ext(source.Path) {
	case ".css":
		doc.css(source.Text, "", 0)
	case ".html", ".vue":
		doc.markup(source.Text, 0)
	default:
		doc.script(source.Text, 0)
	}
	return doc
}

// Delimiters inside comments, strings, attribute selectors and functions are data.
func (doc *document) css(text, selector string, base int) {
	start, depth := 0, 0
	for i := 0; i < len(text); i++ {
		if i+1 < len(text) && text[i:i+2] == "/*" {
			end := strings.Index(text[i+2:], "*/")
			if end < 0 {
				return
			}
			end += i + 4
			comment := []byte(text[i:end])
			for j := range comment {
				if comment[j] != '\n' {
					comment[j] = ' '
				}
			}
			text = text[:i] + string(comment) + text[end:]
			i = end - 1
			continue
		}
		if text[i] == '\'' || text[i] == '"' {
			i = quotedEnd(text, i)
			continue
		}
		switch text[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case '{':
			if depth != 0 {
				continue
			}
			end := blockEnd(text, i)
			if end == len(text) {
				return
			}
			header := strings.TrimSpace(text[start:i])
			child := header
			if strings.HasPrefix(header, "@") {
				child = selector
			} else if selector != "" {
				child = selector + " " + header
			}
			doc.css(text[i+1:end], child, base+i+1)
			i, start = end, end+1
		case ';':
			if depth == 0 {
				doc.declaration(text[start:i], selector, base+start)
				start = i + 1
			}
		}
	}
	doc.declaration(text[start:], selector, base+start)
}

func (doc *document) declaration(text, selector string, offset int) {
	if strings.HasPrefix(strings.TrimSpace(text), "@apply ") {
		doc.classes = append(doc.classes, declaration{selector, "@apply", strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "@apply ")), offset})
		return
	}
	colon := strings.IndexByte(text, ':')
	if colon < 0 {
		return
	}
	property := strings.TrimSpace(text[:colon])
	if strings.ContainsAny(property, " \n\t{}@") || property == "" {
		return
	}
	offset += len(text) - len(strings.TrimLeft(text, " \n\r\t"))
	doc.decls = append(doc.decls, declaration{selector, strings.ToLower(property), strings.TrimSpace(text[colon+1:]), offset})
}

func quotedEnd(text string, start int) int {
	for i := start + 1; i < len(text); i++ {
		if text[i] == '\\' {
			i++
			continue
		}
		if text[i] == text[start] {
			return i
		}
	}
	return len(text) - 1
}

func blockEnd(text string, start int) int {
	depth := 1
	for i := start + 1; i < len(text); i++ {
		if text[i] == '\'' || text[i] == '"' {
			i = quotedEnd(text, i)
			continue
		}
		if i+1 < len(text) && text[i:i+2] == "/*" {
			end := strings.Index(text[i+2:], "*/")
			if end < 0 {
				return len(text)
			}
			i += end + 3
			continue
		}
		if text[i] == '{' {
			depth++
		}
		if text[i] == '}' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(text)
}

func (doc *document) markup(text string, base int) {
	z := html.NewTokenizer(strings.NewReader(text))
	offset, content := 0, ""
	for {
		tt := z.Next()
		raw := string(z.Raw())
		if tt == html.ErrorToken {
			return
		}
		token := z.Token()
		switch tt {
		case html.StartTagToken, html.SelfClosingTagToken:
			selector := token.Data
			for _, a := range token.Attr {
				if a.Key == "class" {
					selector += "." + strings.Join(strings.Fields(a.Val), ".")
				}
				if a.Key == "id" {
					selector += "#" + a.Val
				}
			}
			for _, a := range token.Attr {
				if a.Key == "style" {
					at := strings.Index(raw, a.Val)
					if at < 0 {
						at = 0
					}
					doc.css(a.Val, selector, base+offset+at)
				}
				if a.Key == "class" {
					doc.classes = append(doc.classes, declaration{selector, "class", a.Val, base + offset})
				}
			}
			if token.Data == "style" || token.Data == "script" {
				content = token.Data
			}
		case html.TextToken:
			if content == "style" {
				doc.css(raw, "", base+offset)
			}
			if content == "script" {
				doc.script(raw, base+offset)
			}
		case html.EndTagToken:
			content = ""
		}
		offset += len(raw)
	}
}

func (doc *document) script(text string, base int) {
	var excluded [][2]int
	for i := 0; i < len(text); i++ {
		if i+1 < len(text) && text[i:i+2] == "//" {
			end := strings.IndexByte(text[i:], '\n')
			if end < 0 {
				excluded = append(excluded, [2]int{i, len(text)})
				break
			}
			excluded = append(excluded, [2]int{i, i + end})
			i += end
			continue
		}
		if i+1 < len(text) && text[i:i+2] == "/*" {
			end := strings.Index(text[i+2:], "*/")
			if end < 0 {
				excluded = append(excluded, [2]int{i, len(text)})
				break
			}
			excluded = append(excluded, [2]int{i, i + end + 4})
			i += end + 3
			continue
		}
		if text[i] != '\'' && text[i] != '"' && text[i] != '`' {
			continue
		}
		end := quotedEnd(text, i)
		if end <= i {
			break
		}
		excluded = append(excluded, [2]int{i, end + 1})
		value := text[i+1 : end]
		context := filepath.Base(doc.source.Path) + " " + openingTag(text[:i]) + " " + value
		doc.classes = append(doc.classes, declaration{context, "class", value, base + i + 1})
		if strings.Contains(value, "<") && strings.Contains(value, ">") {
			doc.markup(value, base+i+1)
		}
		i = end
	}
	for _, match := range objectStyle.FindAllStringSubmatchIndex(text, -1) {
		ignored := false
		for _, span := range excluded {
			if match[0] >= span[0] && match[0] < span[1] {
				ignored = true
				break
			}
		}
		if ignored {
			continue
		}
		context := openingTag(text[:match[0]])
		for _, prop := range objectProperty.FindAllStringSubmatchIndex(text[match[2]:match[3]], -1) {
			body := text[match[2]:match[3]]
			key := map[string]string{"boxShadow": "box-shadow", "backdropFilter": "backdrop-filter", "WebkitBackdropFilter": "-webkit-backdrop-filter", "borderRadius": "border-radius", "borderLeft": "border-left"}[body[prop[2]:prop[3]]]
			doc.decls = append(doc.decls, declaration{context, key, body[prop[4]:prop[5]], base + match[2] + prop[0]})
		}
	}
}

var tagName = regexp.MustCompile(`^<([A-Za-z][\w.-]*)`)
var staticClass = regexp.MustCompile(`className\s*=\s*["']([^"']*)["']`)

func openingTag(before string) string {
	start := strings.LastIndexByte(before, '<')
	if start < 0 || strings.Contains(before[start:], ">") {
		return ""
	}
	match := tagName.FindStringSubmatch(before[start:])
	if len(match) == 0 {
		return ""
	}
	context := match[1]
	if classes := staticClass.FindStringSubmatch(before[start:]); len(classes) > 0 {
		context += "." + strings.Join(strings.Fields(classes[1]), ".")
	}
	return context
}

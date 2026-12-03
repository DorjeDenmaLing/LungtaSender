package main

// denma: the docs at /docs, for everyone signed in; one copy, shown in the reader's center or the hub.

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/knadh/stuffbin"
	"github.com/labstack/echo/v4"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

// denmaDocsRoot is where the docs are served, and denmaDocsDir their files in the bundle.
const (
	denmaDocsRoot = "/docs"
	denmaDocsDir  = "/denma-docs"
)

// denmaDoc is one page of the docs.
type denmaDoc struct {
	Slug    string
	Title   string
	Section string
	Level   string   // basics or advanced
	Summary string   // one sentence
	Where   string   // the admin path it's about ("" for none), and WhereLabel how to get there
	WhereTo string   // /admin/... for Where's link
	Needs   []string // permissions
	Covers  []string // admin page IDs whose "?" opens it
	Blocks  []denmaDocBlock
	file    string
}

// denmaDocBlock is a part of a page: Markdown ("") or a named block around it.
type denmaDocBlock struct {
	Kind string
	Arg  string
	HTML string
}

// denmaDocSection is a heading of the contents and its pages.
type denmaDocSection struct {
	Title string
	Docs  []*denmaDoc
}

// denmaDocSet is every page, in order.
type denmaDocSet struct {
	Sections []denmaDocSection
	Order    []*denmaDoc
	bySlug   map[string]*denmaDoc
	byPage   map[string]*denmaDoc
	images   map[string]bool
}

var (
	denmaDocsOnce sync.Once
	denmaDocs     *denmaDocSet
)

// denmaDocBlockKinds are the blocks a page can use.
var denmaDocBlockKinds = map[string]bool{"note": true, "warn": true, "ask-superadmins": true, "figure": true}

// denmaDocLimits are the numbers [[limit name]] writes.
var denmaDocLimits = map[string]string{
	"optin_per_day":        strconv.Itoa(denmaOptinLimit),
	"admin_optin_per_day":  strconv.Itoa(denmaConsentRequestsPerDay),
	"resubscribe_days":     strconv.Itoa(int(denmaResubTTL.Hours() / 24)),
	"tag_other_names":      strconv.Itoa(denmaTagAliasesMax),
	"attach_default_mb":    strconv.Itoa(denmaAttachDefaultMB),
	"attach_max_mb":        strconv.Itoa(denmaAttachCeilingMB),
	"webhook_signups_hour": strconv.Itoa(denmaSignupDefaultPerHour),

	"webhook_signups_max":     strconv.Itoa(denmaSignupMaxPerHour),
	"webhooks_max":            strconv.Itoa(denmaSignupMaxHooks),
	"webhook_resub_per_day":   strconv.Itoa(denmaSignupResubPerDay),
	"tags_created_per_day":    strconv.Itoa(denmaSignupTagsPerDay),
	"form_consent_per_day":    strconv.Itoa(denmaFormConsentPerDay),
	"server_consent_per_day":  strconv.Itoa(denmaServerConsentPerDay),
	"api_daily_default":       strconv.Itoa(denmaAPIDefaultDailyLimit),
	"api_keys_max":            strconv.Itoa(denmaAPIMaxKeys),
	"api_per_minute":          strconv.Itoa(denmaAPIPerMinute),
	"api_key_restore_days":    strconv.Itoa(denmaAPIKeepDeletedDays),
	"mcp_keys_max":            strconv.Itoa(denmaMCPMaxKeys),
	"mcp_per_minute":          strconv.Itoa(denmaMCPPerMinute),
	"message_days":            strconv.Itoa(denmaMessageDays),
	"request_max_mb":          strconv.Itoa(denmaMaxBody >> 20),
	"edit_versions_max":       strconv.Itoa(denmaVersionsMax),
	"edit_versions_sent_days": strconv.Itoa(denmaVersionsSentDays),
	"test_list_max":           strconv.Itoa(denmaTestListMax),
	"invites_per_day":         strconv.Itoa(denmaInvitesPerDay),
	"slice_max":               strconv.Itoa(denmaDripMax),
	"support_files":           strconv.Itoa(denmaSupportMaxFiles), // cmd/denma_support.go
	"support_file_mb":         strconv.Itoa(denmaSupportMaxFileMB),
	"support_per_day":         strconv.Itoa(denmaSupportPerDay),
	"support_center_mb":       strconv.Itoa(denmaSupportCenterMB),
}

var (
	reDenmaDocFile  = regexp.MustCompile(`^\d+-([a-z0-9-]+)\.md$`)
	reDenmaDocToken = regexp.MustCompile(`\[\[(ui|go|limit) ([^\]]+)\]\]`)
	reDenmaDocHref  = regexp.MustCompile(`(href|src)="(/[^"]*)"`)
	reDenmaUIKey    = regexp.MustCompile(`^[a-zA-Z0-9_]+(\.[a-zA-Z0-9_]+)+$`)
	denmaDocImgExt  = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp"}
)

// denmaDocsPath reports whether a path is the docs'.
func denmaDocsPath(p string) bool {
	return p == denmaDocsRoot || strings.HasPrefix(p, denmaDocsRoot+"/")
}

// initDenmaDocsHandlers registers the docs' pages on the authenticated group, loading them once.
func initDenmaDocsHandlers(g *echo.Group, a *App) {
	if a.fs != nil {
		denmaDocsOnce.Do(func() {
			files, err := denmaDocFiles(a.fs)
			if err == nil {
				denmaDocs, err = denmaParseDocs(files)
			}
			if err != nil {
				a.log.Fatalf("denma: error loading the docs: %v", err)
			}
		})
	}
	g.GET(denmaDocsRoot, a.ViewDenmaDocs)
	g.GET(denmaDocsRoot+"/", a.ViewDenmaDocs)
	g.GET(denmaDocsRoot+"/img/:file", a.DenmaDocImage)
	g.GET(denmaDocsRoot+"/:slug", a.ViewDenmaDocs)
}

// denmaDocFiles reads the docs' Markdown and images from the bundle, by name.
func denmaDocFiles(fs stuffbin.FileSystem) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, pat := range []string{denmaDocsDir + "/*.md", denmaDocsDir + "/img/*"} {
		names, err := fs.Glob(pat)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			b, err := fs.Read(n)
			if err != nil {
				return nil, err
			}
			out[strings.TrimPrefix(n, denmaDocsDir+"/")] = b
		}
	}
	return out, nil
}

// denmaParseDocs reads every page (NN-slug.md) and image (img/...), refusing what the docs don't allow.
func denmaParseDocs(files map[string][]byte) (*denmaDocSet, error) {
	set := &denmaDocSet{bySlug: map[string]*denmaDoc{}, byPage: map[string]*denmaDoc{}, images: map[string]bool{}}
	var names []string
	for n := range files {
		if img, ok := strings.CutPrefix(n, "img/"); ok {
			if _, known := denmaDocImgExt[strings.ToLower(path.Ext(img))]; !known {
				return nil, fmt.Errorf("img/%s: only PNG, JPEG and WebP images", img)
			}
			set.images[img] = true
			continue
		}
		if reDenmaDocFile.MatchString(n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)

	md := goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	for _, n := range names {
		d, err := denmaParseDoc(md, n, files[n], set.images)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		if set.bySlug[d.Slug] != nil {
			return nil, fmt.Errorf("%s: another page is %s", n, d.Slug)
		}
		set.bySlug[d.Slug] = d
		set.Order = append(set.Order, d)
		for _, id := range d.Covers {
			if o := set.byPage[id]; o != nil {
				return nil, fmt.Errorf("%s: %s already covers %s", n, o.file, id)
			}
			set.byPage[id] = d
		}
		if len(set.Sections) == 0 || set.Sections[len(set.Sections)-1].Title != d.Section {
			for _, s := range set.Sections {
				if s.Title == d.Section {
					return nil, fmt.Errorf("%s: section %q isn't next to its other pages (file names set the order)", n, d.Section)
				}
			}
			set.Sections = append(set.Sections, denmaDocSection{Title: d.Section})
		}
		s := &set.Sections[len(set.Sections)-1]
		s.Docs = append(s.Docs, d)
	}

	// Links between pages go to pages that exist.
	for _, d := range set.Order {
		for _, b := range d.Blocks {
			for _, m := range reDenmaDocHref.FindAllStringSubmatch(b.HTML, -1) {
				if to, ok := strings.CutPrefix(m[2], denmaDocsRoot+"/"); ok && m[1] == "href" {
					to, _, _ = strings.Cut(to, "#")
					if set.bySlug[to] == nil {
						return nil, fmt.Errorf("%s: no page %s", d.file, m[2])
					}
				}
			}
		}
	}
	return set, nil
}

// denmaParseDoc reads one page: its settings between --- lines, then Markdown with ::: blocks.
func denmaParseDoc(md goldmark.Markdown, name string, src []byte, images map[string]bool) (*denmaDoc, error) {
	d := &denmaDoc{Slug: reDenmaDocFile.FindStringSubmatch(name)[1], file: name}
	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	head, body, ok := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
	if !strings.HasPrefix(text, "---\n") || !ok {
		return nil, fmt.Errorf("no settings between --- lines at the top")
	}
	for _, line := range strings.Split(head, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("setting %q has no colon", line)
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "title":
			d.Title = v
		case "section":
			d.Section = v
		case "level":
			d.Level = v
		case "summary":
			d.Summary = v
		case "where":
			to, label, _ := strings.Cut(v, " ")
			d.WhereTo, d.Where = to, strings.TrimSpace(label)
		case "needs":
			d.Needs = denmaDocList(v)
		case "covers":
			d.Covers = denmaDocList(v)
		default:
			return nil, fmt.Errorf("unknown setting %q", k)
		}
	}
	switch {
	case d.Title == "" || d.Section == "" || d.Summary == "":
		return nil, fmt.Errorf("title, section and summary are needed")
	case d.Level != "basics" && d.Level != "advanced":
		return nil, fmt.Errorf("level is basics or advanced")
	case d.WhereTo != "" && (d.Where == "" || !denmaDocAdminPath(d.WhereTo)):
		return nil, fmt.Errorf("where is a center's /admin/... path, then how to get there")
	}

	// The body: Markdown, and ::: blocks (no nesting).
	var (
		cur  = denmaDocBlock{}
		buf  []string
		open bool
	)
	flush := func() error {
		var out bytes.Buffer
		if err := md.Convert([]byte(strings.Join(buf, "\n")), &out); err != nil {
			return err
		}
		cur.HTML = out.String()
		if strings.TrimSpace(cur.HTML) != "" || cur.Kind != "" {
			d.Blocks = append(d.Blocks, cur)
		}
		buf = nil
		return nil
	}
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case t == ":::" && open:
			if err := flush(); err != nil {
				return nil, err
			}
			cur, open = denmaDocBlock{}, false
		case strings.HasPrefix(t, ":::"):
			if open {
				return nil, fmt.Errorf("a ::: block inside another, or one not closed")
			}
			if err := flush(); err != nil {
				return nil, err
			}
			kind, arg, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(t, ":::")), " ")
			if !denmaDocBlockKinds[kind] {
				return nil, fmt.Errorf("unknown block ::: %s", kind)
			}
			if kind == "figure" && !images[arg] {
				return nil, fmt.Errorf("::: figure %s: no such image in img/", arg)
			}
			cur, open = denmaDocBlock{Kind: kind, Arg: strings.TrimSpace(arg)}, true
		default:
			buf = append(buf, line)
		}
	}
	if open {
		return nil, fmt.Errorf("a ::: block isn't closed")
	}
	if err := flush(); err != nil {
		return nil, err
	}

	for _, b := range d.Blocks {
		if err := denmaCheckDocHTML(b.HTML); err != nil {
			return nil, err
		}
		if b.Kind != "" && strings.TrimSpace(b.HTML) == "" {
			return nil, fmt.Errorf("::: %s is empty (a figure's text is its caption and alt text)", b.Kind)
		}
	}
	return d, nil
}

// denmaCheckDocHTML refuses what a page's Markdown can't have: HTML, a title heading, admin links, unknown [[...]].
func denmaCheckDocHTML(s string) error {
	switch {
	case strings.Contains(s, "<!-- raw HTML omitted -->"):
		return fmt.Errorf("HTML isn't allowed; use Markdown and the ::: blocks")
	case strings.Contains(s, "<h1"):
		return fmt.Errorf("headings start at ##; the title comes from the settings")
	}
	for _, m := range reDenmaDocHref.FindAllStringSubmatch(s, -1) {
		if !denmaDocsPath(m[2]) {
			return fmt.Errorf("link %s: link to admin pages with [[go /admin/... Label]]", m[2])
		}
	}
	for _, m := range reDenmaDocToken.FindAllStringSubmatch(s, -1) {
		arg := html.UnescapeString(m[2])
		switch m[1] {
		case "limit":
			if _, ok := denmaDocLimits[arg]; !ok {
				return fmt.Errorf("[[limit %s]]: no such limit", arg)
			}
		case "go":
			to, label, _ := strings.Cut(arg, " ")
			if !denmaDocAdminPath(to) || strings.TrimSpace(label) == "" {
				return fmt.Errorf("[[go %s]]: a center's /admin/... path, then its label", arg)
			}
		case "ui":
			if !reDenmaUIKey.MatchString(arg) && !(len(arg) > 2 && arg[0] == '"' && arg[len(arg)-1] == '"') {
				return fmt.Errorf(`[[ui %s]]: a label's key (globals.buttons.save) or its text in quotes ("Other names")`, arg)
			}
		}
	}
	return nil
}

// denmaDocAdminPath reports whether p is a center's admin page, not the hub's alone.
func denmaDocAdminPath(p string) bool {
	return (p == uriAdmin || strings.HasPrefix(p, uriAdmin+"/")) && !denmaHubOnlyPath(p) && !denmaCenterSettingsPath(p)
}

func denmaDocList(v string) []string {
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// denmaDocsView is a docs page, or the contents (Doc nil).
type denmaDocsView struct {
	adminView
	Sections   []denmaDocSection
	Doc        *denmaDoc
	Blocks     []denmaDocView
	Prev, Next *denmaDoc
	InCenter   bool
	Writes     bool // can ask for help (cmd/denma_support.go)
}

// denmaDocView is a block made ready for the reader's center; Alt is a figure's caption as text.
type denmaDocView struct {
	Kind string
	Arg  string
	Alt  string
	HTML template.HTML
}

var reDenmaTag = regexp.MustCompile(`<[^>]*>`)

// ViewDenmaDocs renders the docs' contents, or one page.
func (a *App) ViewDenmaDocs(c echo.Context) error {
	set := denmaDocs
	if set == nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	v := denmaDocsView{adminView: newAdminView(c, "Docs", "", "docs"), Sections: set.Sections, InCenter: a.inCenter() == nil}
	v.Writes = v.InCenter && denmaBound(v.Profile)
	slug := c.Param("slug")
	if slug == "" {
		return c.Render(http.StatusOK, "admin-denma-docs", v)
	}
	d := set.bySlug[slug]
	if d == nil {
		return echo.NewHTTPError(http.StatusNotFound, "There's no such page in the docs.")
	}
	v.Title, v.Doc = d.Title, d
	for _, b := range d.Blocks {
		h := a.denmaDocHTML(b.HTML, v.InCenter)
		alt := strings.TrimSpace(html.UnescapeString(reDenmaTag.ReplaceAllString(h, "")))
		v.Blocks = append(v.Blocks, denmaDocView{Kind: b.Kind, Arg: b.Arg, Alt: alt, HTML: template.HTML(h)})
	}
	for i, o := range set.Order {
		if o == d {
			if i > 0 {
				v.Prev = set.Order[i-1]
			}
			if i+1 < len(set.Order) {
				v.Next = set.Order[i+1]
			}
		}
	}
	return c.Render(http.StatusOK, "admin-denma-docs", v)
}

// denmaDocHTML fills in a block's [[...]] and puts its links under this App's address.
func (a *App) denmaDocHTML(s string, inCenter bool) string {
	s = reDenmaDocHref.ReplaceAllStringFunc(s, func(m string) string {
		p := reDenmaDocHref.FindStringSubmatch(m)
		return p[1] + `="` + a.denmaDocURI(p[2]) + `"`
	})
	return reDenmaDocToken.ReplaceAllStringFunc(s, func(m string) string {
		p := reDenmaDocToken.FindStringSubmatch(m)
		arg := html.UnescapeString(p[2])
		switch p[1] {
		case "limit":
			return denmaDocLimits[arg]
		case "go":
			to, label, _ := strings.Cut(arg, " ")
			label = html.EscapeString(strings.TrimSpace(label))
			if !inCenter {
				return `<span class="denma-docs-go">` + label + `</span>`
			}
			return `<a class="denma-docs-go" href="` + html.EscapeString(a.denmaDocURI(to)) + `">` + label + `</a>`
		default: // ui
			label := strings.Trim(arg, `"`)
			if reDenmaUIKey.MatchString(arg) {
				label = a.i18n.T(arg)
			}
			return `<kbd class="denma-docs-ui">` + html.EscapeString(label) + `</kbd>`
		}
	})
}

// denmaDocURI is an app path under this App's address (a center's /c/<slug>/...).
func (a *App) denmaDocURI(p string) string {
	out, err := url.JoinPath(a.urlCfg.AdminPath, p)
	if err != nil {
		return p
	}
	return out
}

// DenmaDocImage serves one of the docs' images.
func (a *App) DenmaDocImage(c echo.Context) error {
	name := path.Base(c.Param("file"))
	if denmaDocs == nil || !denmaDocs.images[name] {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	b, err := a.fs.Read(denmaDocsDir + "/img/" + name)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	c.Response().Header().Set("Cache-Control", "private, max-age=3600")
	return c.Blob(http.StatusOK, denmaDocImgExt[strings.ToLower(path.Ext(name))], b)
}

// denmaDocFor is the docs page an admin page's "?" opens: its own, or the contents.
func denmaDocFor(pageID string) string {
	if denmaDocs != nil {
		if d := denmaDocs.byPage[pageID]; d != nil {
			return denmaDocsRoot + "/" + d.Slug
		}
	}
	return denmaDocsRoot
}

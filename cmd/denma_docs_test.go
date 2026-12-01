package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/knadh/koanf/v2"
)

// Every page loads, and what it names exists: labels' keys and texts in the
// admin, permissions a center's roles can have, and the admin pages it covers.
func TestDenmaDocs(t *testing.T) {
	files, err := denmaDocFiles(fs)
	if err != nil {
		t.Fatal(err)
	}
	set, err := denmaParseDocs(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Order) < 2 {
		t.Fatalf("%d pages, want at least 2", len(set.Order))
	}

	keys := map[string]bool{}
	for _, f := range []string{"/i18n/en.json", "/i18n/denma/en.json"} {
		var m map[string]string
		b, err := fs.Read(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		for k := range m {
			keys[k] = true
		}
	}
	var admin strings.Builder
	for _, pat := range []string{"/admin/views/*.html", "/admin/partials/*.html", "/admin/partials/*/*.html"} {
		names, err := fs.Glob(pat)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			b, _ := fs.Read(n)
			admin.Write(b)
		}
	}
	adminText := admin.String()

	ko := koanf.New(".")
	_ = ko.Set("denma.multi_center", true)
	raw, err := fs.Read("/permissions.json")
	if err != nil {
		t.Fatal(err)
	}
	var groups []struct {
		Group       string   `json:"group"`
		Permissions []string `json:"permissions"`
	}
	if err := json.Unmarshal(denmaPermissions(raw, ko), &groups); err != nil {
		t.Fatal(err)
	}
	perms := map[string]bool{}
	for _, g := range groups {
		for _, p := range g.Permissions {
			perms[p] = !strings.HasPrefix(p, "settings:") // a center's roles have no settings
		}
	}

	for _, d := range set.Order {
		for _, b := range d.Blocks {
			for _, m := range reDenmaDocToken.FindAllStringSubmatch(b.HTML, -1) {
				if m[1] != "ui" {
					continue
				}
				arg := strings.ReplaceAll(m[2], "&quot;", `"`)
				if label, ok := strings.CutPrefix(arg, `"`); ok {
					if label = strings.TrimSuffix(label, `"`); !strings.Contains(adminText, " "+label+"<") && !strings.Contains(adminText, ">"+label+"<") {
						t.Errorf("%s: [[ui %s]]: the admin has no such label", d.file, arg)
					}
				} else if !keys[arg] {
					t.Errorf("%s: [[ui %s]]: no such key in i18n", d.file, arg)
				}
			}
		}
		for _, p := range d.Needs {
			if !perms[p] {
				t.Errorf("%s: needs %s: not a permission a center's role can have", d.file, p)
			}
		}
		for _, id := range d.Covers {
			if !regexp.MustCompile(`"` + regexp.QuoteMeta(id) + `"`).MatchString(adminText) {
				t.Errorf("%s: covers %s: no admin page has that ID", d.file, id)
			}
		}
	}
}

// Pages that break the docs' rules are refused.
func TestDenmaDocsRefused(t *testing.T) {
	page := func(head, body string) map[string][]byte {
		return map[string][]byte{
			"10-a.md": []byte("---\ntitle: A\nsection: S\nlevel: basics\nsummary: Does A.\n" + head + "---\n" + body),
		}
	}
	for _, c := range []struct {
		why   string
		files map[string][]byte
	}{
		{"no settings", map[string][]byte{"10-a.md": []byte("## A\n")}},
		{"no summary", map[string][]byte{"10-a.md": []byte("---\ntitle: A\nsection: S\nlevel: basics\n---\nText\n")}},
		{"a level that isn't one", map[string][]byte{"10-a.md": []byte("---\ntitle: A\nsection: S\nlevel: expert\nsummary: Does A.\n---\nText\n")}},
		{"an unknown setting", page("colour: red\n", "Text\n")},
		{"HTML", page("", "Text <b>bold</b>\n")},
		{"a title heading", page("", "# A\n")},
		{"a Markdown link to the admin", page("", "[Tags](/admin/subscribers/tags)\n")},
		{"a link to a page that isn't there", page("", "[B](/docs/b)\n")},
		{"an unknown block", page("", "::: tip\nText\n:::\n")},
		{"a block not closed", page("", "::: note\nText\n")},
		{"an empty block", page("", "::: note\n:::\n")},
		{"a figure without its image", page("", "::: figure a.png\nCaption\n:::\n")},
		{"a hub page", page("", "[[go /admin/centers Centers]]\n")},
		{"the hub's settings", page("", "[[go /admin/settings Settings]]\n")},
		{"a go without a label", page("", "[[go /admin/lists]]\n")},
		{"an unknown limit", page("", "[[limit nope]]\n")},
		{"a ui that's neither key nor quoted", page("", "[[ui Save]]\n")},
		{"where on a hub page", page("where: /admin/people People\n", "Text\n")},
	} {
		if _, err := denmaParseDocs(c.files); err == nil {
			t.Errorf("%s: loaded", c.why)
		}
	}

	// Two pages can't cover the same admin page, and a section's pages are numbered together.
	doc := func(slug, section, head string) []byte {
		return []byte("---\ntitle: " + slug + "\nsection: " + section + "\nlevel: basics\nsummary: Does it.\n" + head + "---\nText\n")
	}
	if _, err := denmaParseDocs(map[string][]byte{"10-a.md": doc("a", "S", "covers: lists.all\n"), "20-b.md": doc("b", "S", "covers: lists.all\n")}); err == nil {
		t.Error("two pages covering one admin page: loaded")
	}
	if _, err := denmaParseDocs(map[string][]byte{"10-a.md": doc("a", "S", ""), "20-b.md": doc("b", "T", ""), "30-c.md": doc("c", "S", "")}); err == nil {
		t.Error("a section split by another: loaded")
	}

	// A good page loads, its blocks in order.
	set, err := denmaParseDocs(page("where: /admin/lists Lists\ncovers: lists.all\n",
		"Intro with [[ui globals.buttons.save]] and [[limit tag_other_names]].\n\n::: note\nA note.\n:::\n\n## More\n"))
	if err != nil {
		t.Fatal(err)
	}
	d := set.bySlug["a"]
	if d == nil || len(d.Blocks) != 3 || d.Blocks[1].Kind != "note" || set.byPage["lists.all"] != d {
		t.Fatalf("parsed as %+v", d)
	}
}

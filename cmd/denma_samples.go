package main

import (
	"encoding/json"
	"strings"

	"github.com/jmoiron/sqlx"
)

// denmaDummyTpl is the campaign body a template's preview shows.
const denmaDummyTpl = `
		<p>Hi there</p>
		<p>Lorem ipsum dolor sit amet, consectetur adipiscing elit. Duis et elit ac elit sollicitudin condimentum non a magna. Sed tempor mauris in facilisis vehicula. Aenean nisl urna, accumsan ac tincidunt vitae, interdum cursus massa. Interdum et malesuada fames ac ante ipsum primis in faucibus. Aliquam varius turpis et turpis lacinia placerat. Aenean id ligula a orci lacinia blandit at eu felis. Phasellus vel lobortis lacus. Suspendisse leo elit, luctus sed erat ut, venenatis fermentum ipsum. Donec bibendum neque quis.</p>

		<h3>Sub heading</h3>
		<p>Nam luctus dui non placerat mattis. Morbi non accumsan orci, vel interdum urna. Duis faucibus id nunc ut euismod. Curabitur et eros id erat feugiat fringilla in eget neque. Aliquam accumsan cursus eros sed faucibus.</p>

		<p>Here is a link to <a href="https://example.org" target="_blank">example.org</a>.</p>`

// The sample visual template: upstream's, and the fork's.
const (
	denmaSampleOld = "/static/email-templates/default-visual"
	denmaSampleNew = "/static/email-templates/denma-sample-visual"
	denmaSampleDiv = `<div style="font-weight:normal;padding:16px 24px 16px 24px">`
)

// denmaSamplePart is a sample's text block (its HTML and source text) and button link.
type denmaSamplePart struct{ html, text, url string }

// denmaSampleParts reads a sample's text block and button link from its files.
func denmaSampleParts(name string) (denmaSamplePart, error) {
	tpl, err := fs.Read(name + ".tpl")
	if err != nil {
		return denmaSamplePart{}, err
	}
	src, err := fs.Read(name + ".json")
	if err != nil {
		return denmaSamplePart{}, err
	}
	p := denmaSamplePart{}
	if i := strings.Index(string(tpl), denmaSampleDiv); i >= 0 {
		rest := string(tpl)[i:]
		p.html = rest[:strings.Index(rest, "</div>")]
	}
	var blocks map[string]map[string]any
	if err := json.Unmarshal(src, &blocks); err != nil {
		return p, err
	}
	for _, b := range blocks {
		data, _ := b["data"].(map[string]any)
		props, _ := data["props"].(map[string]any)
		switch b["type"] {
		case "Text":
			if t, _ := props["text"].(string); strings.Contains(t, "{{ .Subscriber.LastName }}") {
				p.text = t
			}
		case "Button":
			p.url, _ = props["url"].(string)
		}
	}
	return p, nil
}

// denmaSampleSwap gives a template upstream's sample had the fork's text and link, if both its HTML and source still have upstream's.
func denmaSampleSwap(body, src string, old, cur denmaSamplePart) (string, string, bool) {
	oldBtn, curBtn := `<a href="`+old.url+`"`, `<a href="`+cur.url+`"`
	if old.html == "" || !strings.Contains(body, old.html) || !strings.Contains(body, oldBtn) {
		return body, src, false
	}
	var blocks map[string]map[string]any
	if err := json.Unmarshal([]byte(src), &blocks); err != nil {
		return body, src, false
	}
	text, link := false, false
	for _, b := range blocks {
		data, _ := b["data"].(map[string]any)
		props, _ := data["props"].(map[string]any)
		if props == nil {
			continue
		}
		if t, _ := props["text"].(string); b["type"] == "Text" && t == old.text {
			props["text"], text = cur.text, true
		}
		if u, _ := props["url"].(string); b["type"] == "Button" && u == old.url {
			props["url"], link = cur.url, true
		}
	}
	if !text || !link {
		return body, src, false
	}
	out, err := json.Marshal(blocks)
	if err != nil {
		return body, src, false
	}
	body = strings.Replace(strings.Replace(body, old.html, cur.html, 1), oldBtn, curBtn, 1)
	return body, string(out), true
}

// denmaSampleLinksFix gives a center's stock sample visual templates the fork's text and link.
func denmaSampleLinksFix(tx *sqlx.Tx) (int, error) {
	old, err := denmaSampleParts(denmaSampleOld)
	if err != nil {
		return 0, err
	}
	cur, err := denmaSampleParts(denmaSampleNew)
	if err != nil {
		return 0, err
	}
	var tpls []struct {
		ID     int    `db:"id"`
		Body   string `db:"body"`
		Source string `db:"body_source"`
	}
	if err := tx.Select(&tpls, `SELECT id, body, COALESCE(body_source, '') AS body_source FROM templates
		WHERE type = 'campaign_visual' AND strpos(body, $1) > 0`, old.url); err != nil {
		return 0, err
	}
	n := 0
	for _, t := range tpls {
		body, src, ok := denmaSampleSwap(t.Body, t.Source, old, cur)
		if !ok {
			continue
		}
		if _, err := tx.Exec(`UPDATE templates SET body = $2, body_source = $3, updated_at = NOW() WHERE id = $1`, t.ID, body, src); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

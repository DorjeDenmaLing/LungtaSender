package main

// denma: each center's postal address (denma.postal_address), shown in every e-mail's footer.

import (
	"encoding/json"
	"errors"
	"html"
	"html/template"
	"net/http"
	"regexp"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

const denmaAddressTag = "{{ CenterAddress }}"

// denmaTidyAddress is an address as entered, each line trimmed, without empty ones.
func denmaTidyAddress(s string) string {
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

// denmaCheckAddressInput tidies an address entered for a center and checks it looks like one.
func denmaCheckAddressInput(s string) (string, error) {
	s = denmaTidyAddress(s)
	switch {
	case s == "":
		return "", errors.New("Enter the center's postal address: Canada's anti-spam law (CASL) requires it in every campaign and automation e-mail.")
	case len(s) > 500 || strings.Count(s, "\n") >= 6:
		return "", errors.New("The postal address can be up to 6 lines and 500 characters.")
	case len(s) < 10 || !strings.ContainsAny(s, "0123456789"):
		return "", errors.New("Enter the center's full postal address: street or PO box, town, province and postal code.")
	}
	return s, nil
}

// denmaAddressHTML is an address as e-mails show it, its lines apart.
func denmaAddressHTML(addr string) template.HTML {
	lines := strings.Split(addr, "\n")
	for i, l := range lines {
		lines[i] = html.EscapeString(l)
	}
	return template.HTML(strings.Join(lines, "<br>"))
}

var (
	reDenmaTags  = regexp.MustCompile(`(?s)<!--.*?-->|<[^>]*>`)
	reDenmaPunct = regexp.MustCompile(`[,;·|]`)
)

// denmaPlainWords is text (or HTML's text) for comparing: lowercase, no commas, spaces collapsed.
func denmaPlainWords(s string, isHTML bool) string {
	if isHTML {
		s = html.UnescapeString(reDenmaTags.ReplaceAllString(s, " "))
	}
	return strings.Join(strings.Fields(strings.ToLower(reDenmaPunct.ReplaceAllString(s, " "))), " ")
}

// denmaCheckMessage refuses a rendered e-mail that lacks the center's details or has missing images.
func (a *App) denmaCheckMessage(body []byte) error {
	if err := a.denmaCheckFooter(body); err != nil {
		return err
	}
	return a.denmaCheckImages(body)
}

// denmaCheckContent refuses to start or schedule a campaign that lacks the footer or fails the checks.
func (a *App) denmaCheckContent(id int) error {
	camp, err := a.core.GetCampaignForPreview(id, 0)
	if err != nil {
		return err
	}
	if err := a.denmaCheckLinks(denmaCampaignSource(&camp)); err != nil { // cmd/denma_footer.go
		return denmaBadRequest(err)
	}
	camp.UUID = dummySubscriber.UUID // no views or clicks are recorded
	if err := camp.CompileTemplate(a.manager.TemplateFuncs(&camp)); err != nil {
		return nil // denmaCheckCompiles says so
	}
	msg, err := a.manager.NewCampaignMessage(&camp, dummySubscriber)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("templates.errorRendering", "error", err.Error()))
	}
	if err := a.denmaCheckCampaignMessage(&camp, msg.Body()); err != nil {
		return denmaBadRequest(err)
	}
	return nil
}

// denmaAddressAnchor is where the stock templates' footer gets the address: after "View in browser".
const denmaAddressAnchor = `{{ L.T "email.viewInBrowser" }}</a>`

// denmaWithAddress puts the address after a template's "View in browser" link; it says whether it did.
func denmaWithAddress(body string) (string, bool) {
	if strings.Contains(body, "CenterAddress") || !strings.Contains(body, denmaAddressAnchor) {
		return body, false
	}
	return strings.Replace(body, denmaAddressAnchor, denmaAddressAnchor+"<br>"+denmaAddressTag, 1), true
}

// denmaEditStockFooters applies edit to the footers (and sources) of templates with anchor.
func denmaEditStockFooters(tx *sqlx.Tx, anchor string, edit func(string) (string, bool)) (int, error) {
	var tpls []struct {
		ID     int     `db:"id"`
		Body   string  `db:"body"`
		Source *string `db:"body_source"`
	}
	if err := tx.Select(&tpls, `SELECT id, body, body_source FROM templates WHERE type IN ('campaign', 'campaign_visual')
		AND strpos(body, $1) > 0`, anchor); err != nil {
		return 0, err
	}
	n := 0
	for _, t := range tpls {
		body, ok := edit(t.Body)
		if !ok {
			continue
		}
		src := t.Source
		if src != nil && *src != "" {
			s, err := denmaEditSource(*src, edit)
			if err != nil {
				continue // not the visual editor's, left as it is
			}
			src = &s
		}
		if _, err := tx.Exec(`UPDATE templates SET body = $2, body_source = $3, updated_at = NOW() WHERE id = $1`, t.ID, body, src); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// denmaEditSource is a visual template's source with its first block that edit changes, changed.
func denmaEditSource(src string, edit func(string) (string, bool)) (string, error) {
	var blocks map[string]map[string]any
	if err := json.Unmarshal([]byte(src), &blocks); err != nil {
		return "", err
	}
	for _, b := range blocks {
		data, _ := b["data"].(map[string]any)
		props, _ := data["props"].(map[string]any)
		for _, k := range []string{"text", "contents"} {
			if s, ok := props[k].(string); ok {
				if out, ok := edit(s); ok {
					props[k] = out
					out, err := json.Marshal(blocks)
					return string(out), err
				}
			}
		}
	}
	return src, nil
}

// The default design's address block (denmaDesignLayout).
const (
	denmaDesignAddrBlock = "block-denma-design-address"
	denmaDesignEnd       = `</td></tr></tbody></table></div></body></html>`
)

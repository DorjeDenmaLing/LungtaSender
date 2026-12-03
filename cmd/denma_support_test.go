package main

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

// The page a request was asked from is a path on the site, without its query.
func TestDenmaSupportPage(t *testing.T) {
	for in, want := range map[string]string{
		"/c/halifax/admin/campaigns/3":               "/c/halifax/admin/campaigns/3",
		"/c/halifax/admin/subscribers?query=a@b.org": "/c/halifax/admin/subscribers",
		"/docs/asking-for-help#answers":              "/docs/asking-for-help",
		"https://evil.example/admin":                 "",
		"//evil.example/admin":                       "",
		"admin/lists":                                "",
		"":                                           "",
		"/c/x/../admin":                              "/c/admin",
		"/" + strings.Repeat("a", 400):               "/" + strings.Repeat("a", 299),
		"javascript:alert(1)":                        "",
	} {
		if got := denmaSupportPage(in); got != want {
			t.Errorf("denmaSupportPage(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDenmaSupportFileName(t *testing.T) {
	for in, want := range map[string]string{
		"shot.png":               "shot.png",
		`C:\Users\me\shot.png`:   "shot.png",
		"../../etc/passwd":       "passwd",
		"":                       "screenshot",
		"/":                      "screenshot",
		strings.Repeat("é", 150): strings.Repeat("é", 100),
	} {
		if got := denmaSupportFileName(in); got != want {
			t.Errorf("denmaSupportFileName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDenmaSupportText(t *testing.T) {
	if _, err := denmaSupportText("  \r\n ", 0); err == nil {
		t.Error("an empty message is taken")
	}
	if s, err := denmaSupportText("  ", 1); err != nil || s != "" {
		t.Errorf("a message with only a screenshot: %q, %v", s, err)
	}
	if s, _ := denmaSupportText(" a\r\nb ", 0); s != "a\nb" {
		t.Errorf("trimmed to %q", s)
	}
	if _, err := denmaSupportText(strings.Repeat("x", denmaSupportMaxBody+1), 0); err == nil {
		t.Error("a message over the limit is taken")
	}
}

// Screenshots: PNG or JPEG by their bytes, at most so many, each under the limit.
func TestDenmaSupportUploads(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	jpeg := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00")
	req := func(files map[string][]byte, n int) echo.Context {
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		for i := 0; i < n; i++ {
			for name, data := range files {
				fw, _ := w.CreateFormFile("files", name)
				fw.Write(data)
			}
		}
		w.Close()
		r := httptest.NewRequest(http.MethodPost, "/", &b)
		r.Header.Set("Content-Type", w.FormDataContentType())
		return echo.New().NewContext(r, httptest.NewRecorder())
	}
	ups, err := denmaSupportUploads(req(map[string][]byte{"a.png": png}, 1))
	if err != nil || len(ups) != 1 || ups[0].ContentType != "image/png" {
		t.Errorf("a PNG: %v, %v", ups, err)
	}
	if ups, err := denmaSupportUploads(req(map[string][]byte{"a.jpg": jpeg}, 1)); err != nil || ups[0].ContentType != "image/jpeg" {
		t.Errorf("a JPEG: %v, %v", ups, err)
	}
	for name, data := range map[string][]byte{
		"svg.png":  []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>x</script></svg>`),
		"text.png": []byte("hello"),
		"gif.png":  []byte("GIF89a\x01\x00\x01\x00"),
	} {
		if _, err := denmaSupportUploads(req(map[string][]byte{name: data}, 1)); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
	if _, err := denmaSupportUploads(req(map[string][]byte{"a.png": png}, denmaSupportMaxFiles+1)); err == nil {
		t.Error("too many screenshots are taken")
	}
	big := append(append([]byte{}, png...), make([]byte, denmaSupportMaxFileMB<<20)...)
	if _, err := denmaSupportUploads(req(map[string][]byte{"big.png": big}, 1)); err == nil {
		t.Error("a screenshot over the limit is taken")
	}
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("body=x"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if ups, err := denmaSupportUploads(echo.New().NewContext(r, httptest.NewRecorder())); err != nil || len(ups) != 0 {
		t.Errorf("a form without files: %v, %v", ups, err)
	}
}

// MCP keys don't reach support requests; the activity log keeps no text of them, nor drafts' saves.
func TestDenmaSupportKept(t *testing.T) {
	for _, p := range []string{"/api/denma/support", "/api/denma/support/1/messages", "/api/denma/support/files/1"} {
		if denmaMCPAllowed(p, http.MethodGet, true) == "" || denmaMCPAllowed(p, http.MethodPost, true) == "" {
			t.Errorf("%s is allowed through the MCP", p)
		}
	}
	for _, r := range []string{"/api/denma/support", "/api/denma/support/:id/messages", "/api/denma/hub/support/:id/messages"} {
		if !denmaSupportRoute(r) {
			t.Errorf("%s isn't a support route", r)
		}
	}
	for _, k := range []string{"PUT /api/denma/support/:id/draft", "DELETE /api/denma/hub/support/:id/draft"} {
		if !denmaAuditSkip.MatchString(k) {
			t.Errorf("%s is in the activity log", k)
		}
	}
	if denmaSupportRoute("/api/denma/hub/signup-hooks/:id") {
		t.Error("a webhook route is a support route")
	}
	if a := denmaAuditAction("PUT", "/api/denma/hub/support/:id/status", "4", "", []byte(`{"status":"closed"}`), 200, ""); a != `Closed support request 4` {
		t.Errorf("closing is logged as %q", a)
	}
	if a := denmaAuditAction("PUT", "/api/denma/support/:id/status", "4", "", []byte(`{"status":"open"}`), 200, ""); a != `Reopened support request 4` {
		t.Errorf("reopening is logged as %q", a)
	}
}

// A screenshot's thumbnail is a JPEG that fits the thumbnail's size; a broken image gets none.
func TestDenmaSupportThumb(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 1200, 600)))
	th := denmaSupportThumb(b.Bytes())
	cfg, format, err := image.DecodeConfig(bytes.NewReader(th))
	if err != nil || format != "jpeg" || cfg.Width != denmaSupportThumbPx || cfg.Height != denmaSupportThumbPx/2 {
		t.Errorf("thumbnail: %s %dx%d, %v", format, cfg.Width, cfg.Height, err)
	}
	if th := denmaSupportThumb([]byte("\x89PNG\r\n\x1a\nbroken")); th != nil {
		t.Error("a broken image has a thumbnail")
	}
}

// A request's ID is a positive database integer, or not found.
func TestDenmaSupportID(t *testing.T) {
	for in, ok := range map[string]bool{"1": true, "2147483647": true, "2147483648": false, "0": false, "-3": false, "x": false, "": false} {
		c := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
		c.SetParamNames("id")
		c.SetParamValues(in)
		if _, err := denmaSupportID(c); (err == nil) != ok {
			t.Errorf("denmaSupportID(%q): %v", in, err)
		}
	}
}

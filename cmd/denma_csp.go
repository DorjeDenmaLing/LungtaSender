package main

// denma: Content-Security-Policy, sandboxing of center content, and the admin API's same-site check.

import (
	"crypto/rand"
	"encoding/base64"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/labstack/echo/v4"
)

// denmaAdminFramed are the admin pages the admin shows in a frame; no other admin page can be framed.
var denmaAdminFramed = []string{"/admin/campaigns/media/fragment"}

// denmaAdminCSP sets an admin page's policy and returns its nonce for inline <script>s.
func denmaAdminCSP(c echo.Context) string {
	nonce := denmaNonce()
	ancestors := "'none'"
	for _, p := range denmaAdminFramed {
		if strings.HasSuffix(c.Request().URL.Path, p) {
			ancestors = "'self'"
		}
	}
	c.Response().Header().Set("Content-Security-Policy", "script-src 'self' 'nonce-"+nonce+"' 'unsafe-eval'; "+
		"object-src 'none'; base-uri 'self'; frame-ancestors "+ancestors+"; frame-src 'self'; form-action 'self'; connect-src 'self'")
	return nonce
}

func init() {
	_ = mime.AddExtensionType(".woff2", "font/woff2")
}

// reDenmaFontsPath is where the hub's web fonts are served, to any origin.
var reDenmaFontsPath = regexp.MustCompile(`^(/c/[^/]+)?/public/static/fonts/`)

// denmaHeaders gives every answer nosniff and a referrer policy, the fonts any origin, and the admin's, its API's and sign-in's no-store.
func denmaHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		h := c.Response().Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if reDenmaFontsPath.MatchString(c.Request().URL.Path) {
			h.Set("Access-Control-Allow-Origin", "*")
		}
		if denmaNoStorePath(c.Request().URL.Path) {
			c.Response().Before(func() { h.Set("Cache-Control", "no-store") }) // over a handler's own
		}
		return next(c)
	}
}

// denmaNoStorePath reports whether a path's answers are kept by no cache: the admin, its API and sign-in, not their static files.
func denmaNoStorePath(p string) bool {
	if strings.HasPrefix(p, uriAdmin+"/static/") || p == uriAdmin+"/custom.css" || p == uriAdmin+"/custom.js" {
		return false
	}
	return denmaAdminRequest(p) || p == denmaLoginPath || strings.HasPrefix(p, denmaLoginPath+"/")
}

// denmaFormBody is whether an admin API change has a body other than JSON or a multipart upload; previews take a form.
func denmaFormBody(r *http.Request) bool {
	p := strings.TrimRight(r.URL.Path, "/")
	if r.ContentLength == 0 || strings.HasSuffix(p, "/preview") || strings.HasSuffix(p, "/text") {
		return false
	}
	t := strings.ToLower(strings.TrimSpace(strings.SplitN(r.Header.Get(echo.HeaderContentType), ";", 2)[0]))
	return t != echo.MIMEApplicationJSON && t != echo.MIMEMultipartForm
}

// denmaPublicCSP adds a public page's policy (keeping any sandbox) and returns its nonce.
func denmaPublicCSP(c echo.Context) string {
	nonce := denmaNonce()
	h := c.Response().Header()
	forms := "; form-action 'self'"
	if strings.Contains(h.Get("Content-Security-Policy"), "sandbox") {
		forms = ""
	}
	h.Add("Content-Security-Policy", "script-src 'self' 'nonce-"+nonce+"' https://hcaptcha.com https://*.hcaptcha.com; "+
		"worker-src 'self' blob:; object-src 'none'; base-uri 'self'; frame-ancestors 'self'; "+
		"frame-src https://hcaptcha.com https://*.hcaptcha.com"+forms)
	return nonce
}

func denmaNonce() string {
	b := make([]byte, 18)
	_, _ = rand.Read(b) // never fails (crypto/rand)
	return base64.StdEncoding.EncodeToString(b)
}

// reDenmaPlaceLink matches the admin links that change which center the admin shows.
var reDenmaPlaceLink = regexp.MustCompile(`^/admin/(switch/[^/]+|centers/[^/]+/open(/.*)?|hub)/?$`)

// denmaSameSite refuses a change to the admin or a sign-in sent from another site, and an admin API change sent as a form.
func denmaSameSite(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		r := c.Request()
		p := r.URL.Path
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			if s := r.Header.Get("Sec-Fetch-Site"); (s == "cross-site" || s == "same-site") && reDenmaPlaceLink.MatchString(p) {
				return echo.NewHTTPError(http.StatusForbidden, "This link came from another site.")
			}
			return next(c)
		}
		admin := (strings.HasPrefix(p, "/api/") && !strings.HasPrefix(p, "/api/public/")) ||
			p == "/admin" || strings.HasPrefix(p, "/admin/") || p == denmaLoginPath || strings.HasPrefix(p, denmaLoginPath+"/")
		if !admin {
			return next(c)
		}
		from := r.Header.Get("Origin")
		if from == "" {
			from = r.Header.Get("Referer")
		}
		if from != "" {
			if u, err := url.Parse(from); err != nil || u.Host == "" || !strings.EqualFold(u.Host, r.Host) {
				return echo.NewHTTPError(http.StatusForbidden, "This request came from another site.")
			}
		}
		if strings.HasPrefix(p, "/api/") && denmaFormBody(r) {
			return echo.NewHTTPError(http.StatusUnsupportedMediaType, "Send JSON (Content-Type: application/json).")
		}
		return next(c)
	}
}

// denmaSandboxPolicy keeps a page to itself: no scripts or plugins, its own origin.
const denmaSandboxPolicy = "sandbox allow-forms allow-popups allow-popups-to-escape-sandbox; object-src 'none'"

// reDenmaContentPath matches the paths that show campaign, automation or template HTML, any ID segment.
var reDenmaContentPath = regexp.MustCompile(`^/(api/campaigns/[^/]+/(preview|preview/archive|text)|api/templates/([^/]+/)?preview|campaign/[^/]+/[^/]+|automation/[^/]+/[^/]+|archive|archive\.xml|archive/.+)$`)

// denmaDigits is a route's :id if it's digits only, else "".
func denmaDigits(s string) string {
	if strings.Trim(s, "0123456789") != "" {
		return ""
	}
	return s
}

// denmaSandbox sandboxes the response for p if it shows content: a content path or an upload (not PDFs).
func denmaSandbox(app *App, h http.Header, p string) {
	upload := denmaUploadPath(app, p)
	if !reDenmaContentPath.MatchString(p) && !upload {
		return
	}
	h.Set("X-Content-Type-Options", "nosniff")
	if upload {
		if !denmaUploadShown[strings.ToLower(path.Ext(p))] {
			h.Set("Content-Type", "text/plain; charset=utf-8")
		}
	}
	if strings.EqualFold(path.Ext(p), ".pdf") {
		return
	}
	if upload {
		// An upload's forms post nowhere.
		h.Set("Content-Security-Policy", denmaSandboxPolicy+"; form-action 'none'")
		return
	}
	h.Set("Content-Security-Policy", denmaSandboxPolicy)
}

// denmaUploadShown are the uploads served as what they are; any other is plain text.
var denmaUploadShown = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".avif": true, ".bmp": true, ".ico": true, ".svg": true,
	".pdf": true, ".mp4": true, ".webm": true, ".mov": true, ".mp3": true, ".m4a": true, ".wav": true, ".ogg": true,
	".zip": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true, ".ppt": true, ".pptx": true,
}

// denmaUploadPath reports whether p is one of app's uploads (filesystem, or S3 through it).
func denmaUploadPath(app *App, p string) bool {
	if app == nil {
		return false
	}
	var uri string
	switch app.ko.String("upload.provider") {
	case "filesystem":
		uri = path.Join("/", app.ko.String("upload.filesystem.upload_uri"))
	case "s3":
		if u := app.ko.String("upload.s3.public_url"); strings.HasPrefix(u, "/") {
			uri = u
		}
	}
	uri = strings.TrimSuffix(uri, "/")
	return uri != "" && strings.HasPrefix(p, uri+"/")
}

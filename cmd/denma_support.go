package main

// denma: support requests: a center's staff ask the hub's superadmins for help, in threads kept until a superadmin deletes them.

import (
	"bytes"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/disintegration/imaging"
	"github.com/jmoiron/sqlx"
	"github.com/knadh/listmonk/internal/auth"
	"github.com/knadh/listmonk/internal/notifs"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
)

const (
	denmaSupportPerDay     = 30    // a center user's requests, replies, closings and reopenings in 24 hours
	denmaSupportMaxFiles   = 3     // screenshots a message
	denmaSupportMaxFileMB  = 5     // each
	denmaSupportCenterMB   = 50    // a center's screenshots in 24 hours
	denmaSupportThumbPx    = 320   // a thumbnail's width and height, at most
	denmaSupportThumbMaxPx = 40e6  // pixels in an image that gets a thumbnail
	denmaSupportMaxBody    = 20000 // characters a message
	denmaSupportMaxSubject = 200
	denmaSupportMaxPx      = 1600 // a screenshot's longer side, as stored
	denmaSupportQuality    = 70   // JPEG
	denmaSupportPageSize   = 50
)

// denmaSupportKinds are the kinds of request, as the pages name them.
var denmaSupportKinds = map[string]string{
	"problem":  "Something isn't working",
	"question": "A question",
	"idea":     "An idea",
}

// denmaSupportImageTypes are the screenshots' types.
var denmaSupportImageTypes = map[string]bool{"image/png": true, "image/jpeg": true}

// denmaSupportSQL makes the requests' tables (denmaInitRegistry).
const denmaSupportSQL = `
CREATE TABLE IF NOT EXISTS denma.support_requests (
    id              SERIAL PRIMARY KEY,
    center_id       INTEGER NOT NULL REFERENCES denma.centers(id) ON DELETE CASCADE,
    center_user_id  INTEGER NOT NULL,
    author_username TEXT NOT NULL,
    author_name     TEXT NOT NULL,
    author_role     TEXT NOT NULL DEFAULT '',
    kind            TEXT NOT NULL CHECK (kind IN ('problem', 'question', 'idea')),
    subject         TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'answered', 'closed')),
    page            TEXT NOT NULL DEFAULT '', -- the admin page it was asked from
    browser         TEXT NOT NULL DEFAULT '',
    build           TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    closed_at       TIMESTAMP WITH TIME ZONE NULL
);
CREATE INDEX IF NOT EXISTS support_requests_center ON denma.support_requests (center_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS support_requests_status ON denma.support_requests (status, updated_at DESC);
-- Its messages, and its closings and reopenings (event).
CREATE TABLE IF NOT EXISTS denma.support_messages (
    id              SERIAL PRIMARY KEY,
    request_id      INTEGER NOT NULL REFERENCES denma.support_requests(id) ON DELETE CASCADE,
    from_hub        BOOLEAN NOT NULL,
    user_id         INTEGER NULL, -- in the center, or the hub's
    author_username TEXT NOT NULL,
    author_name     TEXT NOT NULL,
    event           TEXT NOT NULL DEFAULT '' CHECK (event IN ('', 'closed', 'reopened')),
    body            TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS support_messages_request ON denma.support_messages (request_id, id);
CREATE INDEX IF NOT EXISTS support_messages_writer ON denma.support_messages (created_at) WHERE NOT from_hub;
-- Their screenshots.
CREATE TABLE IF NOT EXISTS denma.support_files (
    id           SERIAL PRIMARY KEY,
    request_id   INTEGER NOT NULL REFERENCES denma.support_requests(id) ON DELETE CASCADE,
    message_id   INTEGER NOT NULL REFERENCES denma.support_messages(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size         INTEGER NOT NULL,
    data         BYTEA NOT NULL
);
CREATE INDEX IF NOT EXISTS support_files_message ON denma.support_files (message_id);
ALTER TABLE denma.support_files ADD COLUMN IF NOT EXISTS thumb BYTEA NULL;`

func denmaInitSupport(db *sqlx.DB) error {
	if _, err := db.Exec(denmaSupportSQL); err != nil {
		return err
	}
	if _, err := db.Exec(denmaSupportDraftsSQL); err != nil { // cmd/denma_support_drafts.go
		return err
	}
	_, err := db.Exec(denmaAutodraftSQL) // cmd/denma_support_autodraft.go
	return err
}

// denmaSupportRequest is a request, with its thread on its own page.
type denmaSupportRequest struct {
	ID         int        `db:"id" json:"id"`
	CenterID   int        `db:"center_id" json:"-"`
	CenterSlug string     `db:"center_slug" json:"center_slug"`
	CenterName string     `db:"center_name" json:"center_name"`
	UserID     int        `db:"center_user_id" json:"user_id"`
	Username   string     `db:"author_username" json:"username"`
	Name       string     `db:"author_name" json:"name"`
	Role       string     `db:"author_role" json:"role"`
	Kind       string     `db:"kind" json:"kind"`
	Subject    string     `db:"subject" json:"subject"`
	Status     string     `db:"status" json:"status"`
	Page       string     `db:"page" json:"page"`
	Browser    string     `db:"browser" json:"browser"`
	Build      string     `db:"build" json:"build"`
	Messages   int        `db:"messages" json:"messages_count"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at" json:"updated_at"`
	ClosedAt   *time.Time `db:"closed_at" json:"closed_at"`
	HasDraft   bool       `db:"has_draft" json:"-"` // the hub's

	Thread []denmaSupportMessage `db:"-" json:"thread"`
}

// KindLabel is the request's kind in words.
func (r denmaSupportRequest) KindLabel() string { return denmaSupportKinds[r.Kind] }

type denmaSupportMessage struct {
	ID        int                `db:"id" json:"id"`
	FromHub   bool               `db:"from_hub" json:"from_hub"`
	Username  string             `db:"author_username" json:"username"`
	Name      string             `db:"author_name" json:"name"`
	Event     string             `db:"event" json:"event"`
	Body      string             `db:"body" json:"body"`
	CreatedAt time.Time          `db:"created_at" json:"created_at"`
	Files     []denmaSupportFile `db:"-" json:"files"`
}

type denmaSupportFile struct {
	ID          int    `db:"id" json:"id"`
	MessageID   int    `db:"message_id" json:"-"`
	Name        string `db:"name" json:"name"`
	ContentType string `db:"content_type" json:"content_type"`
	Size        int    `db:"size" json:"size"`
}

const denmaSupportRequestSQL = `SELECT r.id, r.center_id, c.slug AS center_slug, c.name AS center_name, r.center_user_id,
	r.author_username, r.author_name, r.author_role, r.kind, r.subject, r.status, r.page, r.browser, r.build,
	(SELECT COUNT(*) FROM denma.support_messages m WHERE m.request_id = r.id AND m.event = '') AS messages,
	r.created_at, r.updated_at, r.closed_at,
	EXISTS (SELECT 1 FROM denma.support_drafts d WHERE d.request_id = r.id AND d.from_hub) AS has_draft
	FROM denma.support_requests r JOIN denma.centers c ON c.id = r.center_id`

func initDenmaSupportHandlers(g *echo.Group, a *App) {
	// A center's.
	g.GET(path.Join(uriAdmin, "/support"), a.ViewDenmaSupport)
	g.GET(path.Join(uriAdmin, "/support/new"), a.ViewDenmaSupportNew)
	g.GET(path.Join(uriAdmin, "/support/:id"), a.ViewDenmaSupportRequest)
	// The hub's.
	g.GET(path.Join(uriAdmin, "/hub/support"), a.ViewDenmaSupport)
	g.GET(path.Join(uriAdmin, "/hub/support/:id"), a.ViewDenmaSupportRequest)
}

func initDenmaSupportAPIHandlers(g *echo.Group, a *App) {
	// A center's.
	g.POST("/api/denma/support", a.DenmaCreateSupport)
	g.POST("/api/denma/support/:id/messages", a.DenmaSupportReply)
	g.PUT("/api/denma/support/:id/status", a.DenmaSupportStatus)
	g.GET("/api/denma/support/files/:id", a.DenmaSupportFile)
	g.PUT("/api/denma/support/:id/draft", a.DenmaSupportSaveDraft)
	g.DELETE("/api/denma/support/:id/draft", a.DenmaSupportDeleteDraft)
	// The hub's.
	g.POST("/api/denma/hub/support/:id/messages", a.DenmaSupportReply)
	g.PUT("/api/denma/hub/support/:id/status", a.DenmaSupportStatus)
	g.DELETE("/api/denma/hub/support/:id", a.DenmaDeleteSupport)
	g.GET("/api/denma/hub/support/files/:id", a.DenmaSupportFile)
	g.PUT("/api/denma/hub/support/:id/draft", a.DenmaSupportSaveDraft)
	g.DELETE("/api/denma/hub/support/:id/draft", a.DenmaSupportDeleteDraft)
}

// denmaSupportScope is who's asking: the hub's superadmins see every request; in a center, the writer theirs, the center's admins all.
type denmaSupportScope struct {
	Hub      bool
	CenterID int
	User     auth.User
	SeesAll  bool // every request of the center
	Writes   bool // can ask and reply; superadmins answer in the hub
}

// supportScope is the request's scope, or an error if it has none: the hub's pages are for superadmins, a center's for its users.
func (a *App) supportScope(c echo.Context, hubRoute bool) (denmaSupportScope, error) {
	s := denmaSupportScope{User: auth.GetUser(c)}
	if hubRoute {
		if _, err := a.hub(c); err != nil {
			return s, err
		}
		s.Hub, s.SeesAll = true, true
		return s, nil
	}
	id, err := a.mcpCenterID()
	if err != nil {
		return s, err
	}
	s.CenterID = id
	super := !denmaBound(s.User)
	s.SeesAll = super || can(s.User, denmaCenterPerm)
	s.Writes = !super && s.User.ID > 0
	return s, nil
}

func denmaSupportHubRoute(c echo.Context) bool {
	return strings.HasPrefix(c.Path(), "/api/denma/hub/") || strings.HasPrefix(c.Path(), path.Join(uriAdmin, "/hub/"))
}

// where is the scope's condition on r, its arguments numbered from n.
func (s denmaSupportScope) where(n int) (string, []any) {
	if s.Hub {
		return "TRUE", nil
	}
	return fmt.Sprintf("r.center_id = $%d AND ($%d OR r.center_user_id = $%d)", n, n+1, n+2), []any{s.CenterID, s.SeesAll, s.User.ID}
}

// supportRequest is a request the scope can see, with its thread, or 404.
func (a *App) supportRequest(s denmaSupportScope, id int) (denmaSupportRequest, error) {
	var r denmaSupportRequest
	w, args := s.where(2)
	if err := a.db.Get(&r, denmaSupportRequestSQL+` WHERE r.id = $1 AND `+w, append([]any{id}, args...)...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return r, echo.NewHTTPError(http.StatusNotFound, "That request doesn't exist (any more).")
		}
		return r, denmaInternal(err)
	}
	r.Thread = []denmaSupportMessage{}
	if err := a.db.Select(&r.Thread, `SELECT id, from_hub, author_username, author_name, event, body, created_at
		FROM denma.support_messages WHERE request_id = $1 ORDER BY id`, id); err != nil {
		return r, denmaInternal(err)
	}
	var files []denmaSupportFile
	if err := a.db.Select(&files, `SELECT id, message_id, name, content_type, size FROM denma.support_files WHERE request_id = $1 ORDER BY id`, id); err != nil {
		return r, denmaInternal(err)
	}
	for i := range r.Thread {
		r.Thread[i].Files = []denmaSupportFile{}
		for _, f := range files {
			if f.MessageID == r.Thread[i].ID {
				r.Thread[i].Files = append(r.Thread[i].Files, f)
			}
		}
	}
	return r, nil
}

// ---- Pages ----

// denmaSupportListView is the list of requests, in a center or the hub.
type denmaSupportListView struct {
	adminView
	Scope    denmaSupportScope
	Requests []denmaSupportRequest
	Status   string
	Tabs     []denmaSupportTab
	Center   string // the hub's filter, by slug
	Page     int
	Pages    int
}

type denmaSupportTab struct {
	Status string
	Label  string
	Count  int
}

// denmaSupportStatusWhere is a tab's condition on r.status.
var denmaSupportStatusWhere = map[string]string{
	"active":   "r.status <> 'closed'",
	"open":     "r.status = 'open'",
	"answered": "r.status = 'answered'",
	"closed":   "r.status = 'closed'",
	"all":      "TRUE",
}

// ViewDenmaSupport renders the requests: a center's at /admin/support, every center's at /admin/hub/support.
func (a *App) ViewDenmaSupport(c echo.Context) error {
	s, err := a.supportScope(c, denmaSupportHubRoute(c))
	if err != nil {
		return err
	}
	v := denmaSupportListView{adminView: newAdminView(c, "Support", "", "denma.support"), Scope: s}
	if s.Hub {
		v.PageID = "denma.hub-support"
	}

	w, args := s.where(1)
	if s.Hub {
		if v.Center = strings.TrimSpace(c.QueryParam("center")); v.Center != "" {
			w, args = "c.slug = $1", []any{v.Center}
		}
	}
	var counts []struct {
		Status string `db:"status"`
		N      int    `db:"n"`
	}
	if err := a.db.Select(&counts, `SELECT r.status, COUNT(*) AS n FROM denma.support_requests r JOIN denma.centers c ON c.id = r.center_id
		WHERE `+w+` GROUP BY r.status`, args...); err != nil {
		return denmaInternal(err)
	}
	n := map[string]int{}
	for _, x := range counts {
		n[x.Status] = x.N
		n["all"] += x.N
		if x.Status != "closed" {
			n["active"] += x.N
		}
	}
	if s.Hub {
		v.Tabs = []denmaSupportTab{{"open", "Waiting", n["open"]}, {"answered", "Answered", n["answered"]},
			{"closed", "Closed", n["closed"]}, {"all", "All", n["all"]}}
	} else {
		v.Tabs = []denmaSupportTab{{"active", "Open", n["active"]}, {"closed", "Closed", n["closed"]}, {"all", "All", n["all"]}}
	}
	v.Status = c.QueryParam("status")
	if _, ok := denmaSupportStatusWhere[v.Status]; !ok || (s.Hub && v.Status == "active") || (!s.Hub && (v.Status == "open" || v.Status == "answered")) {
		v.Status = v.Tabs[0].Status
	}
	total := n[v.Status]
	v.Pages = max(1, (total+denmaSupportPageSize-1)/denmaSupportPageSize)
	v.Page, _ = strconv.Atoi(c.QueryParam("page"))
	v.Page = min(max(v.Page, 1), v.Pages)

	v.Requests = []denmaSupportRequest{}
	q := denmaSupportRequestSQL + ` WHERE ` + w + ` AND ` + denmaSupportStatusWhere[v.Status] +
		fmt.Sprintf(` ORDER BY r.updated_at DESC, r.id DESC LIMIT %d OFFSET %d`, denmaSupportPageSize, (v.Page-1)*denmaSupportPageSize)
	if err := a.db.Select(&v.Requests, q, args...); err != nil {
		return denmaInternal(err)
	}
	return c.Render(http.StatusOK, "admin-denma-support", v)
}

// denmaSupportNewView is the form to ask for help.
type denmaSupportNewView struct {
	adminView
	Kinds []denmaSupportTab // Status: the kind; Label: its words
	Max   map[string]int
}

// ViewDenmaSupportNew renders the form to ask for help, in a center.
func (a *App) ViewDenmaSupportNew(c echo.Context) error {
	s, err := a.supportScope(c, false)
	if err != nil {
		return err
	}
	if !s.Writes {
		return echo.NewHTTPError(http.StatusForbidden, "Superadmins answer requests in the hub.")
	}
	v := denmaSupportNewView{adminView: newAdminView(c, "Ask for help", "", "denma.support"),
		Kinds: []denmaSupportTab{{Status: "problem", Label: denmaSupportKinds["problem"]}, {Status: "question", Label: denmaSupportKinds["question"]},
			{Status: "idea", Label: denmaSupportKinds["idea"]}},
		Max: denmaSupportLimits(),
	}
	return c.Render(http.StatusOK, "admin-denma-support-new", v)
}

func denmaSupportLimits() map[string]int {
	return map[string]int{"files": denmaSupportMaxFiles, "file_mb": denmaSupportMaxFileMB, "body": denmaSupportMaxBody, "subject": denmaSupportMaxSubject}
}

// denmaSupportID is the route's request or file ID, or 404.
func denmaSupportID(c echo.Context) (int, error) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 || id > math.MaxInt32 {
		return 0, echo.NewHTTPError(http.StatusNotFound, "That request doesn't exist (any more).")
	}
	return id, nil
}

// denmaSupportRequestView is a request's page.
type denmaSupportRequestView struct {
	adminView
	Scope   denmaSupportScope
	Request denmaSupportRequest
	Max     map[string]int
	HubURL  string // the request in the hub, for a superadmin in a center
	Draft   *denmaSupportDraft
}

// ViewDenmaSupportRequest renders a request and its thread.
func (a *App) ViewDenmaSupportRequest(c echo.Context) error {
	s, err := a.supportScope(c, denmaSupportHubRoute(c))
	if err != nil {
		return err
	}
	id, err := denmaSupportID(c)
	if err != nil {
		return err
	}
	r, err := a.supportRequest(s, id)
	if err != nil {
		return err
	}
	v := denmaSupportRequestView{adminView: newAdminView(c, r.Subject, "", "denma.support"), Scope: s, Request: r, Max: denmaSupportLimits()}
	if v.Draft, err = supportDraft(a.db, s, id); err != nil {
		return err
	}
	if s.Hub {
		v.PageID = "denma.hub-support"
	} else if !s.Writes {
		if hub := denmaHub.current(); hub != nil {
			v.HubURL = path.Join(hub.urlCfg.AdminPath, uriAdmin, "/hub/support", strconv.Itoa(r.ID))
		}
	}
	return c.Render(http.StatusOK, "admin-denma-support-request", v)
}

// ---- Changes ----

// denmaSupportUpload is a screenshot sent with a message.
type denmaSupportUpload struct {
	Name, ContentType string
	Data, Thumb       []byte
}

func denmaSupportUploadBytes(fs []denmaSupportUpload) int {
	n := 0
	for _, f := range fs {
		n += len(f.Data)
	}
	return n
}

// denmaSupportThumb is a small JPEG of a screenshot, or nil for one too large to decode.
func denmaSupportThumb(b []byte) []byte {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || float64(cfg.Width)*float64(cfg.Height) > denmaSupportThumbMaxPx {
		return nil
	}
	img, err := imaging.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	if img.Bounds().Dx() > denmaSupportThumbPx || img.Bounds().Dy() > denmaSupportThumbPx {
		img = imaging.Fit(img, denmaSupportThumbPx, denmaSupportThumbPx, imaging.Lanczos)
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 80}); err != nil {
		return nil
	}
	return out.Bytes()
}

// supportUploads reads a message's screenshots ("files"), refusing too many, too large, or not PNG or JPEG.
func denmaSupportUploads(c echo.Context) ([]denmaSupportUpload, error) {
	form, err := c.MultipartForm()
	if err != nil {
		if errors.Is(err, http.ErrNotMultipart) {
			return nil, nil
		}
		return nil, echo.NewHTTPError(http.StatusBadRequest, "The form couldn't be read: "+err.Error())
	}
	fs := form.File["files"]
	if len(fs) > denmaSupportMaxFiles {
		return nil, echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Add at most %d screenshots to a message.", denmaSupportMaxFiles))
	}
	out := []denmaSupportUpload{}
	for _, fh := range fs {
		u, err := denmaSupportReadUpload(fh)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if len(out) == 0 {
		return out, nil
	}
	// Made smaller in Media's turn (cmd/denma_media.go).
	release, err := denmaMediaTakeTurn(c)
	if err != nil {
		return nil, err
	}
	defer release()
	for i := range out {
		out[i] = denmaSupportOptimize(out[i])
	}
	return out, nil
}

// denmaSupportOptimize is a screenshot re-encoded without its metadata, upright, at most denmaSupportMaxPx a side,
// as a JPEG or PNG, whichever is smaller, with its thumbnail; or as sent if it can't be decoded.
func denmaSupportOptimize(u denmaSupportUpload) denmaSupportUpload {
	img, err := imaging.Decode(bytes.NewReader(u.Data), imaging.AutoOrientation(true))
	if err != nil {
		u.Thumb = denmaSupportThumb(u.Data)
		return u
	}
	img = imaging.Fit(img, denmaSupportMaxPx, denmaSupportMaxPx, imaging.Lanczos)
	b := img.Bounds()
	flat := imaging.New(b.Dx(), b.Dy(), color.White) // transparency onto white
	flat = imaging.Overlay(flat, img, image.Pt(0, 0), 1)
	var j, p bytes.Buffer
	jerr := jpeg.Encode(&j, flat, &jpeg.Options{Quality: denmaSupportQuality})
	perr := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&p, flat)
	switch {
	case jerr == nil && (perr != nil || j.Len() <= p.Len()):
		if u.ContentType != "image/jpeg" {
			u.Name = strings.TrimSuffix(u.Name, path.Ext(u.Name)) + ".jpg"
		}
		u.Data, u.ContentType = j.Bytes(), "image/jpeg"
	case perr == nil:
		if u.ContentType != "image/png" {
			u.Name = strings.TrimSuffix(u.Name, path.Ext(u.Name)) + ".png"
		}
		u.Data, u.ContentType = p.Bytes(), "image/png"
	}
	u.Thumb = denmaSupportThumb(u.Data)
	return u
}

func denmaSupportReadUpload(fh *multipart.FileHeader) (denmaSupportUpload, error) {
	name := denmaSupportFileName(fh.Filename)
	max := int64(denmaSupportMaxFileMB) << 20
	if fh.Size > max {
		return denmaSupportUpload{}, echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%s is over %d MB.", name, denmaSupportMaxFileMB))
	}
	f, err := fh.Open()
	if err != nil {
		return denmaSupportUpload{}, denmaInternal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return denmaSupportUpload{}, denmaInternal(err)
	}
	if int64(len(b)) > max {
		return denmaSupportUpload{}, echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%s is over %d MB.", name, denmaSupportMaxFileMB))
	}
	ct := http.DetectContentType(b)
	if !denmaSupportImageTypes[ct] {
		return denmaSupportUpload{}, echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%s isn't a PNG or JPEG image.", name))
	}
	if why := denmaMediaTooLarge(b); why != "" {
		return denmaSupportUpload{}, echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("%s %s and add it again.", name, why))
	}
	return denmaSupportUpload{Name: name, ContentType: ct, Data: b}, nil
}

// denmaSupportClean is s as valid UTF-8 without NULs, cut to max characters (0: any).
func denmaSupportClean(s string, max int) string {
	s = strings.ReplaceAll(strings.ToValidUTF8(s, "\uFFFD"), "\x00", "")
	if max > 0 && utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

// denmaSupportFileName is an upload's name without its folders, at most 100 characters.
func denmaSupportFileName(s string) string {
	s = strings.TrimSpace(path.Base(strings.ReplaceAll(denmaSupportClean(s, 0), `\`, "/")))
	if s == "" || s == "." || s == "/" {
		s = "screenshot"
	}
	return denmaSupportClean(s, 100)
}

// denmaSupportText is a message's text, trimmed, or an error if it's empty or too long.
func denmaSupportText(body string, files int) (string, error) {
	body = strings.TrimSpace(strings.ReplaceAll(denmaSupportClean(body, 0), "\r\n", "\n"))
	if body == "" && files == 0 {
		return "", echo.NewHTTPError(http.StatusBadRequest, "Write a message.")
	}
	if utf8.RuneCountInString(body) > denmaSupportMaxBody {
		return "", echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Write at most %d characters.", denmaSupportMaxBody))
	}
	return body, nil
}

// denmaSupportPage is the admin page a request was asked from: a path on this site, without its query.
func denmaSupportPage(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
		return ""
	}
	return denmaSupportClean(path.Clean(u.Path), 300)
}

func denmaSupportWriter(s denmaSupportScope) error {
	if !s.Writes {
		return echo.NewHTTPError(http.StatusForbidden, "Superadmins answer requests in the hub.")
	}
	return nil
}

// supportLimits refuses a center user's change past their daily limit, or screenshots past the center's.
func supportLimits(q sqlx.Queryer, s denmaSupportScope, size int) error {
	if s.Hub {
		return nil
	}
	var used struct {
		N     int `db:"n"`
		Bytes int `db:"bytes"`
	}
	if err := sqlx.Get(q, &used, `SELECT
		(SELECT COUNT(*) FROM denma.support_messages m JOIN denma.support_requests r ON r.id = m.request_id
			WHERE NOT m.from_hub AND m.created_at > NOW() - INTERVAL '24 hours' AND r.center_id = $1 AND m.user_id = $2) AS n,
		(SELECT COALESCE(SUM(f.size), 0) FROM denma.support_files f JOIN denma.support_messages m ON m.id = f.message_id
			JOIN denma.support_requests r ON r.id = f.request_id
			WHERE NOT m.from_hub AND m.created_at > NOW() - INTERVAL '24 hours' AND r.center_id = $1) AS bytes`,
		s.CenterID, s.User.ID); err != nil {
		return denmaInternal(err)
	}
	if used.N >= denmaSupportPerDay {
		return echo.NewHTTPError(http.StatusTooManyRequests, fmt.Sprintf("You've sent %d requests, replies, closings and reopenings in the last 24 hours, the most there can be. Try again tomorrow.", denmaSupportPerDay))
	}
	if size > 0 && used.Bytes+size > denmaSupportCenterMB<<20 {
		return echo.NewHTTPError(http.StatusTooManyRequests, fmt.Sprintf("Your center has sent %d MB of screenshots in the last 24 hours, the most there can be. Send it without them, or try again tomorrow.", denmaSupportCenterMB))
	}
	return nil
}

// supportTx begins a change; in a center, under the center's lock and within the limits.
func (a *App) supportTx(s denmaSupportScope, size int) (*sqlx.Tx, error) {
	tx, err := a.db.Beginx()
	if err != nil {
		return nil, denmaInternal(err)
	}
	if !s.Hub {
		if _, err = tx.Exec(`SELECT pg_advisory_xact_lock(hashtext('denma.support'), $1)`, s.CenterID); err != nil {
			err = denmaInternal(err)
		} else {
			err = supportLimits(tx, s, size)
		}
	}
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}

// supportLockedStatus is a request's status, its row locked in tx.
func supportLockedStatus(tx *sqlx.Tx, id int) (string, error) {
	var status string
	if err := tx.Get(&status, `SELECT status FROM denma.support_requests WHERE id = $1 FOR UPDATE`, id); err != nil {
		return "", denmaInternal(err)
	}
	return status, nil
}

// denmaSupportAddMessage adds a message and its screenshots in tx, returning its ID.
func denmaSupportAddMessage(tx *sqlx.Tx, reqID int, fromHub bool, u auth.User, event, body string, files []denmaSupportUpload) (int, error) {
	var id int
	if err := tx.Get(&id, `INSERT INTO denma.support_messages (request_id, from_hub, user_id, author_username, author_name, event, body)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`, reqID, fromHub, u.ID, u.Username, denmaSupportName(u), event, body); err != nil {
		return 0, err
	}
	for _, f := range files {
		// As hex: the driver sends []byte as text (cmd/denma_db.go).
		if _, err := tx.Exec(`INSERT INTO denma.support_files (request_id, message_id, name, content_type, size, data, thumb)
			VALUES ($1, $2, $3, $4, $5, decode($6, 'hex'), decode(NULLIF($7, ''), 'hex'))`,
			reqID, id, f.Name, f.ContentType, len(f.Data), hex.EncodeToString(f.Data), hex.EncodeToString(f.Thumb)); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func denmaSupportName(u auth.User) string {
	if u.Name != "" {
		return u.Name
	}
	return u.Username
}

// DenmaCreateSupport asks the hub's superadmins for help, from a center.
func (a *App) DenmaCreateSupport(c echo.Context) error {
	s, err := a.supportScope(c, false)
	if err != nil {
		return err
	}
	if err := denmaSupportWriter(s); err != nil {
		return err
	}
	kind := c.FormValue("kind")
	if _, ok := denmaSupportKinds[kind]; !ok {
		return echo.NewHTTPError(http.StatusBadRequest, "Choose what it's about.")
	}
	subject := strings.Join(strings.Fields(denmaSupportClean(c.FormValue("subject"), 0)), " ")
	if subject == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Give it a subject.")
	}
	if utf8.RuneCountInString(subject) > denmaSupportMaxSubject {
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Make the subject at most %d characters.", denmaSupportMaxSubject))
	}
	if err := supportLimits(a.db, s, 0); err != nil {
		return err
	}
	files, err := denmaSupportUploads(c)
	if err != nil {
		return err
	}
	body, err := denmaSupportText(c.FormValue("body"), 0)
	if err != nil {
		return err
	}
	browser := denmaSupportClean(c.Request().UserAgent(), 300)

	tx, err := a.supportTx(s, denmaSupportUploadBytes(files))
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int
	if err := tx.Get(&id, `INSERT INTO denma.support_requests (center_id, center_user_id, author_username, author_name, author_role,
		kind, subject, page, browser, build) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		s.CenterID, s.User.ID, s.User.Username, denmaSupportName(s.User), s.User.UserRole.Name,
		kind, subject, denmaSupportPage(c.FormValue("page")), browser, buildString); err != nil {
		return denmaInternal(err)
	}
	if _, err := denmaSupportAddMessage(tx, id, false, s.User, "", body, files); err != nil {
		return denmaInternal(err)
	}
	if err := tx.Commit(); err != nil {
		return denmaInternal(err)
	}
	if r, err := a.supportRequest(s, id); err == nil {
		go denmaSupportTellHub(r, r.Name, "asked for help")
	}
	return c.JSON(http.StatusOK, okResp{map[string]int{"id": id}})
}

// DenmaSupportReply adds a message: a superadmin's answer in the hub, or the center's in a center.
func (a *App) DenmaSupportReply(c echo.Context) error {
	hubRoute := denmaSupportHubRoute(c)
	s, err := a.supportScope(c, hubRoute)
	if err != nil {
		return err
	}
	if !s.Hub {
		if err := denmaSupportWriter(s); err != nil {
			return err
		}
	}
	id, err := denmaSupportID(c)
	if err != nil {
		return err
	}
	r, err := a.supportRequest(s, id)
	if err != nil {
		return err
	}
	if err := supportLimits(a.db, s, 0); err != nil {
		return err
	}
	files, err := denmaSupportUploads(c)
	if err != nil {
		return err
	}
	body, err := denmaSupportText(c.FormValue("body"), len(files))
	if err != nil {
		return err
	}
	closeIt := s.Hub && c.FormValue("close") == "true"

	tx, err := a.supportTx(s, denmaSupportUploadBytes(files))
	if err != nil {
		return err
	}
	defer tx.Rollback()
	was, err := supportLockedStatus(tx, id)
	if err != nil {
		return err
	}
	if was == "closed" && !closeIt {
		if _, err := denmaSupportAddMessage(tx, id, s.Hub, s.User, "reopened", "", nil); err != nil {
			return denmaInternal(err)
		}
	}
	if _, err := denmaSupportAddMessage(tx, id, s.Hub, s.User, "", body, files); err != nil {
		return denmaInternal(err)
	}
	if err := denmaSupportSentDraft(tx, s, id); err != nil {
		return denmaInternal(err)
	}
	status := "open"
	if s.Hub {
		status = "answered"
	}
	if closeIt {
		status = "closed"
		if was != "closed" {
			if _, err := denmaSupportAddMessage(tx, id, true, s.User, "closed", "", nil); err != nil {
				return denmaInternal(err)
			}
		}
	}
	if _, err := tx.Exec(`UPDATE denma.support_requests SET status = $2, updated_at = NOW(),
		closed_at = CASE WHEN $2 = 'closed' THEN NOW() END WHERE id = $1`, id, status); err != nil {
		return denmaInternal(err)
	}
	if err := tx.Commit(); err != nil {
		return denmaInternal(err)
	}
	// The hub is e-mailed when a request starts waiting for an answer, not for each message while it waits.
	if s.Hub {
		go denmaSupportTellWriter(r, closeIt)
	} else if was != "open" {
		go denmaSupportTellHub(r, denmaSupportName(s.User), "replied")
	}
	return c.JSON(http.StatusOK, okResp{true})
}

// DenmaSupportStatus closes or reopens a request.
func (a *App) DenmaSupportStatus(c echo.Context) error {
	s, err := a.supportScope(c, denmaSupportHubRoute(c))
	if err != nil {
		return err
	}
	if !s.Hub && !s.Writes {
		return echo.NewHTTPError(http.StatusForbidden, "Superadmins answer requests in the hub.")
	}
	id, err := denmaSupportID(c)
	if err != nil {
		return err
	}
	r, err := a.supportRequest(s, id)
	if err != nil {
		return err
	}
	var f struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&f); err != nil || (f.Status != "open" && f.Status != "closed") {
		return echo.NewHTTPError(http.StatusBadRequest, `Give the status, "open" or "closed".`)
	}
	tx, err := a.supportTx(s, 0)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	was, err := supportLockedStatus(tx, id)
	if err != nil {
		return err
	}
	if (f.Status == "closed") == (was == "closed") {
		return c.JSON(http.StatusOK, okResp{true})
	}
	event, status := "closed", "closed"
	if f.Status == "open" {
		event, status = "reopened", "open"
		// Reopened in the hub: answered if the last message is a superadmin's.
		var fromHub bool
		if s.Hub {
			if err := tx.Get(&fromHub, `SELECT COALESCE((SELECT from_hub FROM denma.support_messages WHERE request_id = $1 AND event = '' ORDER BY id DESC LIMIT 1), FALSE)`, id); err != nil {
				return denmaInternal(err)
			}
		}
		if fromHub {
			status = "answered"
		}
	}
	if _, err := denmaSupportAddMessage(tx, id, s.Hub, s.User, event, "", nil); err != nil {
		return denmaInternal(err)
	}
	if _, err := tx.Exec(`UPDATE denma.support_requests SET status = $2, updated_at = NOW(),
		closed_at = CASE WHEN $2 = 'closed' THEN NOW() END WHERE id = $1`, id, status); err != nil {
		return denmaInternal(err)
	}
	if err := tx.Commit(); err != nil {
		return denmaInternal(err)
	}
	if !s.Hub && f.Status == "open" {
		go denmaSupportTellHub(r, denmaSupportName(s.User), "reopened")
	}
	return c.JSON(http.StatusOK, okResp{true})
}

// DenmaDeleteSupport deletes a request, its thread and its screenshots, in the hub.
func (a *App) DenmaDeleteSupport(c echo.Context) error {
	if _, err := a.hub(c); err != nil {
		return err
	}
	id, err := denmaSupportID(c)
	if err != nil {
		return err
	}
	res, err := a.db.Exec(`DELETE FROM denma.support_requests WHERE id = $1`, id)
	if err != nil {
		return denmaInternal(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "That request doesn't exist (any more).")
	}
	return c.JSON(http.StatusOK, okResp{true})
}

// DenmaSupportFile sends a screenshot to someone who can see its request.
func (a *App) DenmaSupportFile(c echo.Context) error {
	s, err := a.supportScope(c, denmaSupportHubRoute(c))
	if err != nil {
		return err
	}
	id, err := denmaSupportID(c)
	if err != nil {
		return err
	}
	w, args := s.where(3)
	var f struct {
		Name        string `db:"name"`
		ContentType string `db:"content_type"`
		Data        []byte `db:"data"`
	}
	thumb := c.QueryParam("thumb") != ""
	if err := a.db.Get(&f, `SELECT f.name, CASE WHEN $2 AND f.thumb IS NOT NULL THEN 'image/jpeg' ELSE f.content_type END AS content_type,
		CASE WHEN $2 AND f.thumb IS NOT NULL THEN f.thumb ELSE f.data END AS data FROM denma.support_files f
		JOIN denma.support_requests r ON r.id = f.request_id JOIN denma.centers c ON c.id = r.center_id
		WHERE f.id = $1 AND `+w, append([]any{id, thumb}, args...)...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "not found")
		}
		return denmaInternal(err)
	}
	h := c.Response().Header()
	h.Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", strings.ReplaceAll(f.Name, `"`, "")))
	h.Set("X-Content-Type-Options", "nosniff")
	return c.Blob(http.StatusOK, f.ContentType, f.Data)
}

// ---- E-mails ----

// denmaAddSupportTpls adds the support e-mails to a notifier's templates (denmaAddAPITpls).
func denmaAddSupportTpls(n *notifs.Notifs) error {
	if _, err := n.Tpls.New("denma-support-hub").Parse(`{{ template "header" . }}
<h2>{{ index . "Subject" }}</h2>
<p>{{ index . "Who" }} at {{ index . "Center" }} {{ index . "What" }} ({{ index . "Kind" }}).</p>
<p><a href="{{ index . "URL" }}" class="button">Open the request</a></p>
{{ template "footer" }}`); err != nil {
		return err
	}
	_, err := n.Tpls.New("denma-support-writer").Parse(`{{ template "header" . }}
<h2>{{ index . "Subject" }}</h2>
<p>The hub's superadmins {{ index . "What" }} your request.</p>
<p><a href="{{ index . "URL" }}" class="button">Read the answer</a></p>
{{ template "footer" }}`)
	return err
}

// denmaSupportTellHub e-mails the hub's superadmins what someone in the center did: asked for help, replied or reopened.
func denmaSupportTellHub(r denmaSupportRequest, who, what string) {
	hub := denmaHub.current()
	if hub == nil || hub.notifs == nil {
		return
	}
	subject := fmt.Sprintf(map[string]string{"asked for help": "Support: request %d", "replied": "Support: a reply to request %d",
		"reopened": "Support: request %d reopened"}[what], r.ID)
	data := map[string]any{
		"Subject": r.Subject, "Who": who, "Center": r.CenterName, "What": what, "Kind": r.KindLabel(),
		"URL": strings.TrimSuffix(hub.urlCfg.RootURL, "/") + path.Join(uriAdmin, "/hub/support", strconv.Itoa(r.ID)),
	}
	if err := hub.notifs.NotifySystem(subject+" ("+r.CenterName+")", "denma-support-hub", data, nil); err != nil {
		hub.log.Printf("denma: error telling the superadmins about support request %d: %v", r.ID, err)
	}
}

// denmaSupportTellWriter e-mails the request's writer that it was answered, if they're still a user of the center.
func denmaSupportTellWriter(r denmaSupportRequest, closed bool) {
	hub := denmaHub.current()
	if hub == nil || hub.notifs == nil {
		return
	}
	var schema, email string
	if err := hub.db.Get(&schema, `SELECT schema_name FROM denma.centers WHERE id = $1`, r.CenterID); err != nil {
		return
	}
	if err := hub.db.Get(&email, `SELECT email FROM `+pq.QuoteIdentifier(schema)+`.users WHERE id = $1 AND status = 'enabled'`, r.UserID); err != nil || email == "" {
		return
	}
	what := "answered"
	if closed {
		what = "answered and closed"
	}
	data := map[string]any{
		"Subject": r.Subject, "What": what,
		"URL": strings.TrimSuffix(hub.urlCfg.RootURL, "/") + denmaCenterPath + r.CenterSlug + path.Join(uriAdmin, "/support", strconv.Itoa(r.ID)),
	}
	if err := hub.notifs.Notify([]string{email}, fmt.Sprintf("Your support request %d was answered", r.ID), "denma-support-writer", data, nil); err != nil {
		hub.log.Printf("denma: error telling the writer of support request %d it was answered: %v", r.ID, err)
	}
}

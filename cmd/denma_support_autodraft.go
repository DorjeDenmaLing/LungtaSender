package main

// denma: the hub starts a cloud scheduled task that drafts Support's answers, through its API trigger, when a request waits for one.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

const denmaAutodraftSQL = `
ALTER TABLE denma.support_requests ADD COLUMN IF NOT EXISTS assistant_drafted_at TIMESTAMP WITH TIME ZONE NULL; -- the read a hub key's draft answered
ALTER TABLE denma.support_requests ADD COLUMN IF NOT EXISTS assistant_read_at TIMESTAMP WITH TIME ZONE NULL;    -- a hub key's last read
CREATE TABLE IF NOT EXISTS denma.support_autodraft (
    id            INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    fire_url      TEXT NOT NULL,
    token         TEXT NOT NULL,
    token_hint    TEXT NOT NULL,
    created_by    TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    fired_at      TIMESTAMP WITH TIME ZONE NULL, -- last started
    fires         INTEGER NOT NULL DEFAULT 0,
    session_url   TEXT NOT NULL DEFAULT '',
    next_at       TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    fails         INTEGER NOT NULL DEFAULT 0,
    last_error    TEXT NOT NULL DEFAULT '',
    last_error_at TIMESTAMP WITH TIME ZONE NULL
);
ALTER TABLE denma.support_autodraft ADD COLUMN IF NOT EXISTS fired_waiting INTEGER NOT NULL DEFAULT 0; -- requests waiting at the last start
ALTER TABLE denma.support_autodraft ADD COLUMN IF NOT EXISTS stale_fires INTEGER NOT NULL DEFAULT 0;   -- hourly starts that drafted nothing`

const (
	denmaAutodraftGap   = 10 * time.Minute // between starts
	denmaAutodraftAgain = time.Hour        // a request still waiting starts it again
	denmaAutodraftStale = 3                // hourly starts that draft nothing, until the center writes again
	denmaAutodraftMax   = time.Hour        // the longest wait after failures
)

// denmaSupportLastAsked is r's newest message from the center.
const denmaSupportLastAsked = `(SELECT MAX(sm.created_at) FROM denma.support_messages sm WHERE sm.request_id = r.id AND NOT sm.from_hub)`

// denmaSupportWantsDraft is the condition on r for an open request no assistant has drafted since the center last wrote, and no superadmin's draft.
const denmaSupportWantsDraft = `r.status = 'open'
	AND COALESCE(r.assistant_drafted_at, '-infinity') < ` + denmaSupportLastAsked + `
	AND NOT EXISTS (SELECT 1 FROM denma.support_drafts sd WHERE sd.request_id = r.id AND sd.from_hub
		AND sd.author_name NOT LIKE '%''s assistant (MCP key %)')`

var (
	denmaAutodraftURL   = regexp.MustCompile(`^https://api\.anthropic\.com/v1/claude_code/routines/trig_[A-Za-z0-9]{8,64}/fire$`)
	denmaAutodraftToken = regexp.MustCompile(`^sk-ant-[A-Za-z0-9_-]{16,400}$`)
	denmaAutodraftMu    sync.Mutex // one start at a time
)

// denmaAutodraft is the task's trigger, without its token.
type denmaAutodraft struct {
	FireURL     string     `db:"fire_url" json:"fire_url"`
	TokenHint   string     `db:"token_hint" json:"token_hint"`
	CreatedBy   string     `db:"created_by" json:"created_by"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	FiredAt     *time.Time `db:"fired_at" json:"fired_at"`
	Fires       int        `db:"fires" json:"fires"`
	SessionURL  string     `db:"session_url" json:"session_url"`
	NextAt      time.Time  `db:"next_at" json:"next_at"`
	Fails       int        `db:"fails" json:"fails"`
	LastError   string     `db:"last_error" json:"last_error"`
	LastErrorAt *time.Time `db:"last_error_at" json:"last_error_at"`
	Waiting     int        `db:"-" json:"waiting"`
}

const denmaAutodraftCols = `fire_url, token_hint, created_by, created_at, fired_at, fires, session_url, next_at, fails, last_error, last_error_at`

// autodraft is the trigger, or nil, with how many requests wait for a draft.
func (d *denmaCenters) autodraft() (*denmaAutodraft, error) {
	var t denmaAutodraft
	err := d.base.db.Get(&t, `SELECT `+denmaAutodraftCols+` FROM denma.support_autodraft`)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := d.base.db.Get(&t.Waiting, `SELECT COUNT(*) FROM denma.support_requests r WHERE `+denmaSupportWantsDraft); err != nil {
		return nil, err
	}
	return &t, nil
}

// watchSupportAutodraft starts the task, every minute, when a request waits for a draft.
func (d *denmaCenters) watchSupportAutodraft() {
	tick := time.NewTicker(time.Minute)
	for range tick.C {
		if err := d.autodraftTick(); err != nil {
			lo.Printf("denma: error checking Support for requests to draft: %v", err)
		}
	}
}

// denmaAutodraftState is what the minute check decides on.
type denmaAutodraftState struct {
	Due          bool `db:"due"`           // its next try has come
	Waiting      int  `db:"waiting"`       // requests wanting a draft
	New          bool `db:"new"`           // one the center wrote to since the last start
	FiredWaiting int  `db:"fired_waiting"` // those waiting at the last start
	Hourly       bool `db:"hourly"`        // the last start was an hour ago
	Stale        int  `db:"stale_fires"`
}

// fire says whether to start the task: for a new message, while runs draft some (more than a run takes), or hourly a few times.
func (s denmaAutodraftState) fire() bool {
	return s.Due && s.Waiting > 0 && (s.New || s.Waiting < s.FiredWaiting || (s.Hourly && s.Stale < denmaAutodraftStale))
}

// autodraftTick starts the task if it's due.
func (d *denmaCenters) autodraftTick() error {
	denmaAutodraftMu.Lock()
	defer denmaAutodraftMu.Unlock()
	var s denmaAutodraftState
	err := d.base.db.Get(&s, `SELECT a.next_at <= NOW() AS due, a.fired_waiting, a.stale_fires,
		a.fired_at IS NULL OR a.fired_at < NOW() - $1 * INTERVAL '1 second' AS hourly,
		(SELECT COUNT(*) FROM denma.support_requests r WHERE `+denmaSupportWantsDraft+`) AS waiting,
		EXISTS (SELECT 1 FROM denma.support_requests r WHERE `+denmaSupportWantsDraft+`
			AND (a.fired_at IS NULL OR a.fired_at < `+denmaSupportLastAsked+`)) AS new
		FROM denma.support_autodraft a`, int(denmaAutodraftAgain.Seconds()))
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !s.fire()) {
		return nil
	}
	if err != nil {
		return err
	}
	stale := 0
	if !s.New && s.Waiting >= s.FiredWaiting {
		stale = s.Stale + 1
	}
	if _, err = d.autodraftFire(s.Waiting, stale); errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

// autodraftFire starts the task now and records how it went: why it didn't start, and the database's error.
func (d *denmaCenters) autodraftFire(waiting, stale int) (string, error) {
	var t struct {
		URL   string `db:"fire_url"`
		Token string `db:"token"`
		Fails int    `db:"fails"`
	}
	if err := d.base.db.Get(&t, `SELECT fire_url, token, fails FROM denma.support_autodraft`); err != nil {
		return "", err
	}
	client := denmaWebhookClient(false)
	client.Timeout = 30 * time.Second
	session, wait, ferr := denmaAutodraftPost(client, t.URL, t.Token)
	if ferr == nil {
		_, err := d.base.db.Exec(`UPDATE denma.support_autodraft SET fired_at = NOW(), fires = fires + 1, session_url = $1, fails = 0,
			next_at = NOW() + $2 * INTERVAL '1 second', fired_waiting = $3, stale_fires = $4`,
			session, int(denmaAutodraftGap.Seconds()), waiting, stale)
		return "", err
	}
	if errors.Is(ferr, errDenmaAutodraftUnsure) {
		wait = max(wait, denmaAutodraftGap)
	}
	if wait <= 0 {
		wait = time.Minute << min(t.Fails, 6)
	}
	wait = min(wait, denmaAutodraftMax)
	why := denmaSupportClean(strings.ReplaceAll(ferr.Error(), t.Token, "…"), 300)
	lo.Printf("denma: couldn't start the Support drafting task (try %d): %s", t.Fails+1, why)
	_, err := d.base.db.Exec(`UPDATE denma.support_autodraft SET fails = fails + 1, last_error = $1, last_error_at = NOW(),
		next_at = NOW() + $2 * INTERVAL '1 second'`, why, int(wait.Seconds()))
	return why, err
}

// errDenmaAutodraftUnsure is a start that may have happened.
var errDenmaAutodraftUnsure = errors.New("Anthropic didn't answer")

// denmaAutodraftPost fires the task's API trigger: its session's address, or why not and how long to wait.
func denmaAutodraftPost(client *http.Client, fireURL, token string) (string, time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	body := []byte(`{"text":"A Support request is waiting for a draft answer."}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fireURL, bytes.NewReader(body))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("anthropic-beta", "experimental-cc-routine-2026-04-01")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "listmonk-support/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, errDenmaAutodraftUnsure
	}
	defer resp.Body.Close()
	var out struct {
		SessionURL string `json:"claude_code_session_url"`
		Error      struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&out)
	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		if !strings.HasPrefix(out.SessionURL, "https://claude.ai/") {
			out.SessionURL = ""
		}
		return out.SessionURL, 0, nil
	}
	var wait time.Duration
	if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
		wait = time.Duration(s) * time.Second
	}
	msg := fmt.Sprintf("Anthropic answered %d", resp.StatusCode)
	if out.Error.Message != "" {
		msg += ": " + out.Error.Message
	}
	return "", wait, errors.New(msg)
}

// ---- The hub's MCP page ----

// DenmaSaveAutodraft sets the task's API trigger: its address and token.
func (a *App) DenmaSaveAutodraft(c echo.Context) error {
	d, err := a.hub(c)
	if err != nil {
		return err
	}
	var f struct {
		FireURL string `json:"fire_url"`
		Token   string `json:"token"`
	}
	if err := c.Bind(&f); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	f.FireURL, f.Token = strings.TrimSpace(f.FireURL), strings.TrimSpace(f.Token)
	if !denmaAutodraftURL.MatchString(f.FireURL) {
		return echo.NewHTTPError(http.StatusBadRequest, "Give the task's API trigger URL: https://api.anthropic.com/v1/claude_code/routines/trig_…/fire.")
	}
	if !denmaAutodraftToken.MatchString(f.Token) {
		return echo.NewHTTPError(http.StatusBadRequest, "Give the trigger's token, which starts with sk-ant-.")
	}
	denmaAutodraftMu.Lock()
	_, err = d.base.db.Exec(`INSERT INTO denma.support_autodraft (id, fire_url, token, token_hint, created_by) VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET token = $2, token_hint = $3, created_by = $4, created_at = NOW(),
		next_at = NOW(), fails = 0, last_error = '', last_error_at = NULL, fire_url = $1,
		fired_at = CASE WHEN support_autodraft.fire_url = $1 THEN support_autodraft.fired_at END,
		fires = CASE WHEN support_autodraft.fire_url = $1 THEN support_autodraft.fires ELSE 0 END,
		session_url = CASE WHEN support_autodraft.fire_url = $1 THEN support_autodraft.session_url ELSE '' END`,
		f.FireURL, f.Token, f.Token[len(f.Token)-4:], denmaAPIWho(c))
	denmaAutodraftMu.Unlock()
	if err != nil {
		return denmaInternal(err)
	}
	return a.autodraftResp(c, d)
}

// DenmaDeleteAutodraft forgets the trigger: the hub stops starting the task.
func (a *App) DenmaDeleteAutodraft(c echo.Context) error {
	d, err := a.hub(c)
	if err != nil {
		return err
	}
	denmaAutodraftMu.Lock()
	_, err = d.base.db.Exec(`DELETE FROM denma.support_autodraft`)
	denmaAutodraftMu.Unlock()
	if err != nil {
		return denmaInternal(err)
	}
	return c.JSON(http.StatusOK, okResp{true})
}

// DenmaStartAutodraft starts the task now, whether or not a request waits.
func (a *App) DenmaStartAutodraft(c echo.Context) error {
	d, err := a.hub(c)
	if err != nil {
		return err
	}
	var waiting int
	if err := d.base.db.Get(&waiting, `SELECT COUNT(*) FROM denma.support_requests r WHERE `+denmaSupportWantsDraft); err != nil {
		return denmaInternal(err)
	}
	denmaAutodraftMu.Lock()
	why, err := d.autodraftFire(waiting, 0)
	denmaAutodraftMu.Unlock()
	if errors.Is(err, sql.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "Set the task's API trigger first.")
	}
	if err != nil {
		return denmaInternal(err)
	}
	if why != "" {
		return echo.NewHTTPError(http.StatusBadGateway, "The task didn't start. "+why+".")
	}
	return a.autodraftResp(c, d)
}

// autodraftResp answers with the trigger as it is now.
func (a *App) autodraftResp(c echo.Context, d *denmaCenters) error {
	t, err := d.autodraft()
	if err != nil {
		return denmaInternal(err)
	}
	return c.JSON(http.StatusOK, okResp{t})
}

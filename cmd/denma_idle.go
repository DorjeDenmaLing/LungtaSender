package main

// denma: sessions end after a while without activity, which every session in the browser shares.

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/knadh/listmonk/internal/auth"
	"github.com/knadh/listmonk/models"
	"github.com/labstack/echo/v4"
)

const (
	// The hub's settings' limits, in minutes.
	denmaIdleMinMinutes = 5
	denmaIdleMaxMinutes = 24 * 60
)

func init() { auth.DenmaIdle = denmaIdleLimit }

// denmaIdleLimit is how long a session lasts unused (the hub's settings), for a superadmin or not.
func denmaIdleLimit(superadmin bool) time.Duration {
	if denmaHub == nil {
		return 0
	}
	key := "denma.idle_minutes"
	if superadmin {
		key = "denma.idle_minutes_superadmin"
	}
	m := denmaHub.current().ko.Int(key)
	if m <= 0 {
		return 0
	}
	return time.Duration(min(m, denmaIdleMaxMinutes)) * time.Minute
}

// denmaIdleSeconds is a limit in seconds for SQL: no limit is the session's own lifetime.
func denmaIdleSeconds(superadmin bool) int64 {
	if l := denmaIdleLimit(superadmin); l > 0 {
		return int64(l.Seconds())
	}
	return int64(denmaSessionTTL.Seconds())
}

// denmaCheckIdleSettings checks the hub's inactivity limits.
func denmaCheckIdleSettings(set *models.Settings) error {
	if denmaHub == nil {
		return nil
	}
	for _, m := range []int{set.DenmaIdleMinutes, set.DenmaIdleMinutesSuperadmin} {
		if m < denmaIdleMinMinutes || m > denmaIdleMaxMinutes {
			return echo.NewHTTPError(http.StatusBadRequest,
				fmt.Sprintf("Signing out after inactivity takes from %d to %d minutes.", denmaIdleMinMinutes, denmaIdleMaxMinutes))
		}
	}
	return nil
}

func initDenmaIdleHandlers(g *echo.Group, a *App) {
	if !a.ko.Bool("denma.multi_center") && a.ko.String("denma.center") == "" {
		return
	}
	g.GET("/api/denma/active", a.DenmaActive)
	g.POST("/api/denma/active", a.DenmaActive)
}

// denmaActiveOut is how long the session has left, and where to sign in again once it's over.
type denmaActiveOut struct {
	Limit     int64  `json:"limit"`     // seconds unused before it ends
	Remaining int64  `json:"remaining"` // seconds left
	SignIn    string `json:"signin"`
}

// DenmaActive tells how long the session has left; a POST records activity first, in every session of the browser.
func (a *App) DenmaActive(c echo.Context) error {
	u, ok := c.Get(auth.UserHTTPCtxKey).(auth.User)
	id := auth.GetSessionID(c)
	if !ok || id == "" || denmaHub == nil {
		return echo.NewHTTPError(http.StatusForbidden, "invalid session")
	}
	if c.Request().Method == http.MethodPost {
		denmaTouchSessions(c, a)
	}

	superadmin := u.UserRole.ID == auth.SuperAdminRoleID
	limit := denmaIdleSeconds(superadmin)
	var at sql.NullInt64
	if err := a.db.Get(&at, `SELECT (data->>'active_at')::BIGINT FROM sessions WHERE id = $1`, id); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return denmaInternal(err)
	}
	remaining := limit
	if at.Valid {
		remaining = max(0, limit-(time.Now().Unix()-at.Int64))
	}
	return c.JSON(http.StatusOK, okResp{denmaActiveOut{Limit: limit, Remaining: remaining, SignIn: a.denmaSignInAgain(superadmin)}})
}

// denmaSignInAgain is the sign-in page that brings this App's session back.
func (a *App) denmaSignInAgain(superadmin bool) string {
	slug := a.ko.String("denma.center")
	next := uriAdmin
	switch {
	case slug != "" && superadmin:
		next = uriAdmin + "/centers/" + url.PathEscape(slug) + "/open"
	case slug != "":
		next = denmaCenterPath + slug + uriAdmin
	}
	return denmaLoginPath + "?next=" + url.QueryEscape(next)
}

// denmaTouchSessions records activity now in each session this browser has that hasn't ended, in one statement.
func denmaTouchSessions(c echo.Context, a *App) {
	ss := denmaBrowserSessions(c)
	if len(ss) == 0 {
		return
	}
	args := []any{time.Now().Unix(), auth.SuperAdminRoleID, denmaIdleSeconds(true), denmaIdleSeconds(false), denmaSessionTTL.Seconds()}
	parts := make([]string, 0, len(ss))
	for i, s := range ss {
		args = append(args, s.id)
		parts = append(parts, fmt.Sprintf(`t%d AS (`, i)+denmaInSchema(`UPDATE S.sessions s
			SET created_at = NOW(), data = s.data || jsonb_build_object('active_at', $1::BIGINT)
			FROM S.users u
			WHERE s.id = $`+strconv.Itoa(len(args))+` AND s.created_at >= NOW() - make_interval(secs => $5::FLOAT8)
				AND u.id = (s.data->>'user_id')::INT
				AND COALESCE((s.data->>'active_at')::BIGINT, $1) >= $1 - CASE WHEN u.user_role_id = $2::INT THEN $3::BIGINT ELSE $4::BIGINT END`, s.schema)+`)`)
	}
	if _, err := denmaHub.base.db.Exec(`WITH `+strings.Join(parts, ", ")+` SELECT 1`, args...); err != nil {
		a.log.Printf("denma: error recording sessions' activity: %v", err)
	}
}

// denmaBrowserSession is one of the browser's session cookies: its schema and session ID.
type denmaBrowserSession struct {
	cookie, schema, id string
}

// denmaBrowserSessions are the browser's session cookies, the hub's and each running center's.
func denmaBrowserSessions(c echo.Context) []denmaBrowserSession {
	d := denmaHub
	var out []denmaBrowserSession
	for _, ck := range c.Cookies() {
		schema := ""
		if ck.Name == "session" {
			schema = d.baseSchema
		} else if slug, ok := strings.CutPrefix(ck.Name, "session_"); ok {
			if ctr := d.get(slug); ctr != nil {
				schema = ctr.Schema
			}
		}
		if schema != "" {
			out = append(out, denmaBrowserSession{cookie: ck.Name, schema: schema, id: ck.Value})
		}
	}
	return out
}

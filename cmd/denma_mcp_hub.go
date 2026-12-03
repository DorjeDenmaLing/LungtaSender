package main

// denma: a superadmin's hub key: an AI assistant reads Support's requests and saves the hub's draft answer (cmd/denma_mcp.go).

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/knadh/listmonk/internal/auth"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
)

const denmaMCPHubSQL = `
CREATE TABLE IF NOT EXISTS denma.mcp_hub_keys (
    id           SERIAL PRIMARY KEY,
    hub_user_id  INTEGER NOT NULL,     -- the superadmin it acts as
    name         TEXT NOT NULL,
    key_hash     TEXT NOT NULL UNIQUE, -- SHA-256 of the key, hex
    key_hint     TEXT NOT NULL,
    connector    BOOLEAN NOT NULL DEFAULT FALSE, -- usable from claude.ai
    expires_at   TIMESTAMP WITH TIME ZONE NULL,
    uses         INTEGER NOT NULL DEFAULT 0,
    last_used_at TIMESTAMP WITH TIME ZONE NULL,
    created_by   TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS mcp_hub_keys_connector ON denma.mcp_hub_keys (hub_user_id) WHERE connector;`

const denmaMCPHubMaxKeys = 20 // the hub's keys, all superadmins'

// denmaMCPHubKey is a superadmin's hub key.
type denmaMCPHubKey struct {
	ID         int        `db:"id" json:"id"`
	UserID     int        `db:"hub_user_id" json:"user_id"`
	Username   string     `db:"-" json:"username"` // "" unless they're a superadmin
	Name       string     `db:"name" json:"name"`
	KeyHint    string     `db:"key_hint" json:"key_hint"`
	Connector  bool       `db:"connector" json:"connector"`
	ExpiresAt  *time.Time `db:"expires_at" json:"expires_at"`
	Uses       int        `db:"uses" json:"uses"`
	LastUsedAt *time.Time `db:"last_used_at" json:"last_used_at"`
	CreatedBy  string     `db:"created_by" json:"created_by"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
	Mine       bool       `db:"-" json:"mine"`

	Key string `db:"-" json:"key,omitempty"` // only when it's made
}

const denmaMCPHubKeyCols = `id, hub_user_id, name, key_hint, connector, expires_at, uses, last_used_at, created_by, created_at`

// mcpHubKeyByHash is the hub key with this key's hash, or nil.
func (d *denmaCenters) mcpHubKeyByHash(hash string) (*denmaMCPHubKey, error) {
	var k denmaMCPHubKey
	err := d.base.db.Get(&k, `SELECT `+denmaMCPHubKeyCols+` FROM denma.mcp_hub_keys WHERE key_hash = $1`, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &k, err
}

// mcpHubKeyOfPerson is the hub key usable from claude.ai of the superadmin with this address, or nil.
func (d *denmaCenters) mcpHubKeyOfPerson(person string) (*denmaMCPHubKey, error) {
	var k denmaMCPHubKey
	err := d.base.db.Get(&k, `SELECT k.`+strings.ReplaceAll(denmaMCPHubKeyCols, ", ", ", k.")+` FROM denma.mcp_hub_keys k
		JOIN `+pq.QuoteIdentifier(d.baseSchema)+`.users hu ON hu.id = k.hub_user_id
		WHERE k.connector AND (k.expires_at IS NULL OR k.expires_at > NOW()) AND LOWER(hu.email) = $1`, person)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &k, err
}

// mcpHubUser is the hub key's user, or an error unless they're an enabled superadmin.
func (d *denmaCenters) mcpHubUser(k denmaMCPHubKey) (auth.User, error) {
	u, err := d.current().core.GetUser(k.UserID, "", "")
	if err != nil || u.Status != auth.UserStatusEnabled || u.UserRole.ID != auth.SuperAdminRoleID {
		return auth.User{}, echo.NewHTTPError(http.StatusUnauthorized, "The key's user isn't an enabled superadmin.")
	}
	return u, nil
}

// mcpHubServe serves /mcp/v1/hub/...: the key's user, and Support's requests and the hub's draft.
func (d *denmaCenters) mcpHubServe(c echo.Context, who denmaMCPCaller, rest string) error {
	k := who.hubKey
	if k == nil && who.person != "" {
		var err error
		if k, err = d.mcpHubKeyOfPerson(who.person); err != nil {
			return denmaMCPInternal(err)
		}
	}
	if k == nil {
		return echo.NewHTTPError(http.StatusForbidden, "There's no hub key: a superadmin makes one on the hub's MCP page.")
	}
	if n := denmaMCPRateOK(-k.ID); n > denmaMCPPerMinute {
		return echo.NewHTTPError(http.StatusTooManyRequests, fmt.Sprintf("At most %d requests a minute. Try again in a minute.", denmaMCPPerMinute))
	}
	u, err := d.mcpHubUser(*k)
	if err != nil {
		gone := auth.User{}
		gone.ID = k.UserID
		d.mcpHubLog(c, *k, gone, "", "Refused a request through an MCP key: the key's superadmin is disabled or gone", http.StatusUnauthorized)
		return err
	}
	if _, err := d.base.db.Exec(`UPDATE denma.mcp_hub_keys SET uses = uses + 1, last_used_at = NOW() WHERE id = $1`, k.ID); err != nil {
		lo.Printf("denma: error counting hub MCP key %d's use: %v", k.ID, err)
	}
	a := d.current()
	s := denmaSupportScope{Hub: true, SeesAll: true, User: u}
	method := c.Request().Method
	parts := strings.Split(strings.Trim(rest, "/"), "/")

	switch {
	case rest == "" || rest == "/":
		if method != http.MethodGet {
			break
		}
		return c.JSON(http.StatusOK, okResp{map[string]any{
			"user": map[string]any{"id": u.ID, "username": u.Username, "name": u.Name},
			"key":  map[string]any{"id": k.ID, "name": k.Name, "hint": k.KeyHint, "connector": k.Connector, "expires_at": k.ExpiresAt},
		}})

	case len(parts) == 1 && parts[0] == "support" && method == http.MethodGet:
		return d.mcpHubList(c, a)

	case len(parts) == 2 && parts[0] == "support" && method == http.MethodGet:
		id, err := denmaMCPHubID(parts[1])
		if err != nil {
			return err
		}
		if _, err := a.db.Exec(`UPDATE denma.support_requests SET assistant_read_at = NOW() WHERE id = $1`, id); err != nil {
			return denmaMCPInternal(err)
		}
		r, err := a.supportRequest(s, id)
		if err != nil {
			return err
		}
		draft, err := supportDraft(a.db, s, id)
		if err != nil {
			return err
		}
		d.mcpHubLog(c, *k, u, strconv.Itoa(id), fmt.Sprintf("Read support request %d", id), http.StatusOK)
		return c.JSON(http.StatusOK, okResp{map[string]any{"request": r, "draft": draft}})

	case len(parts) == 3 && parts[0] == "support" && parts[1] == "files" && method == http.MethodGet:
		id, err := denmaMCPHubID(parts[2])
		if err != nil {
			return err
		}
		var f struct {
			RequestID   int    `db:"request_id"`
			Name        string `db:"name"`
			ContentType string `db:"content_type"`
			Data        []byte `db:"data"`
		}
		if err := a.db.Get(&f, `SELECT request_id, name, content_type, data FROM denma.support_files WHERE id = $1`, id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return echo.NewHTTPError(http.StatusNotFound, "not found")
			}
			return denmaMCPInternal(err)
		}
		d.mcpHubLog(c, *k, u, strconv.Itoa(f.RequestID), fmt.Sprintf("Read a screenshot of support request %d", f.RequestID), http.StatusOK)
		h := c.Response().Header()
		h.Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", strings.ReplaceAll(f.Name, `"`, "")))
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		return c.Blob(http.StatusOK, f.ContentType, f.Data)

	case len(parts) == 3 && parts[0] == "support" && parts[2] == "draft" && method == http.MethodPut:
		id, err := denmaMCPHubID(parts[1])
		if err != nil {
			return err
		}
		if _, err := a.supportRequest(s, id); err != nil {
			return err
		}
		var f struct {
			Body    string `json:"body"`
			Version int    `json:"version"`
		}
		if err := c.Bind(&f); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Give the draft's body and version.")
		}
		body := strings.TrimSpace(strings.ReplaceAll(denmaSupportClean(f.Body, 0), "\r\n", "\n"))
		if body == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "Write the draft.")
		}
		name := fmt.Sprintf("%s's assistant (MCP key %s)", denmaSupportName(u), k.Name)
		if f.Version != 0 {
			cur, err := supportDraft(a.db, s, id)
			if err != nil {
				return err
			}
			if cur != nil && cur.Name != name {
				return echo.NewHTTPError(http.StatusConflict, fmt.Sprintf("%s saved this draft: a key changes only its own.", cur.Name))
			}
		}
		dr, err := a.supportSaveDraft(s, id, name, body, f.Version)
		if err != nil {
			return err
		}
		if _, err := a.db.Exec(`UPDATE denma.support_requests SET assistant_drafted_at = COALESCE(assistant_read_at, NOW()) WHERE id = $1`, id); err != nil {
			lo.Printf("denma: error marking support request %d drafted: %v", id, err)
		}
		d.mcpHubLog(c, *k, u, strconv.Itoa(id), fmt.Sprintf("Saved a draft answer to support request %d", id), http.StatusOK)
		dr.Body = ""
		return c.JSON(http.StatusOK, okResp{dr})
	}
	return echo.NewHTTPError(http.StatusNotFound, "A hub key only reads Support's requests and saves the hub's draft answer.")
}

// denmaMCPHubID is a request or file ID in a path, or 404.
func denmaMCPHubID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 || id > 1<<31-1 {
		return 0, echo.NewHTTPError(http.StatusNotFound, "That request doesn't exist (any more).")
	}
	return id, nil
}

// mcpHubList is Support's requests by status (?status=open|answered|closed|all) and draft (?draft=none|any), newest change first.
func (d *denmaCenters) mcpHubList(c echo.Context, a *App) error {
	status := c.QueryParam("status")
	if status == "" {
		status = "open"
	}
	cond, ok := denmaSupportStatusWhere[status]
	if !ok || status == "active" {
		return echo.NewHTTPError(http.StatusBadRequest, `Give the status: "open" (waiting for an answer), "answered", "closed" or "all".`)
	}
	switch c.QueryParam("draft") {
	case "", "any":
	case "none":
		cond += " AND NOT EXISTS (SELECT 1 FROM denma.support_drafts d WHERE d.request_id = r.id AND d.from_hub)"
	case "wanted":
		cond += " AND " + denmaSupportWantsDraft // cmd/denma_support_autodraft.go
	default:
		return echo.NewHTTPError(http.StatusBadRequest, `Give the draft filter: "none", "wanted" or "any".`)
	}
	page, _ := strconv.Atoi(c.QueryParam("page"))
	page = min(max(page, 1), 100000)
	var total int
	if err := a.db.Get(&total, `SELECT COUNT(*) FROM denma.support_requests r WHERE `+cond); err != nil {
		return denmaMCPInternal(err)
	}
	out := []denmaSupportRequest{}
	if err := a.db.Select(&out, denmaSupportRequestSQL+` WHERE `+cond+fmt.Sprintf(` ORDER BY r.updated_at DESC, r.id DESC LIMIT %d OFFSET %d`,
		denmaSupportPageSize, (page-1)*denmaSupportPageSize)); err != nil {
		return denmaMCPInternal(err)
	}
	type row struct {
		denmaSupportRequest
		HasDraft bool `json:"has_draft"`
	}
	rows := make([]row, len(out))
	for i, r := range out {
		rows[i] = row{r, r.HasDraft}
	}
	return c.JSON(http.StatusOK, okResp{map[string]any{"results": rows, "total": total, "page": page, "per_page": denmaSupportPageSize}})
}

// mcpHubLog records a request through a hub key in the hub's activity log, by number only.
func (d *denmaCenters) mcpHubLog(c echo.Context, k denmaMCPHubKey, u auth.User, target, action string, status int) {
	req := c.Request()
	details, _ := json.Marshal(map[string]any{"via": fmt.Sprintf("MCP key %q", k.Name), "mcp_hub_key_id": k.ID})
	if _, err := d.base.db.Exec(`INSERT INTO denma.audit_log (center, user_id, username, user_name, superadmin, ip, method, path, route, target, action, status, details)
		VALUES ('', $1, $2, $3, '', $4, $5, $6, $7, $8, $9, $10, $11)`,
		u.ID, u.Username, u.Name, c.RealIP(), req.Method, req.URL.Path, denmaMCPPath+"/hub/*", target, action, status, string(details)); err != nil {
		lo.Printf("denma: error recording a hub MCP request in the activity log: %v", err)
	}
}

// ---- The hub's MCP page: superadmins' hub keys ----

// hubMCPKeys is the hub's keys, with their superadmins' usernames.
func (a *App) hubMCPKeys(c echo.Context, id int) ([]denmaMCPHubKey, error) {
	keys := []denmaMCPHubKey{}
	if err := a.db.Select(&keys, `SELECT `+denmaMCPHubKeyCols+` FROM denma.mcp_hub_keys WHERE $1 = 0 OR id = $1 ORDER BY created_at`, id); err != nil {
		return nil, denmaInternal(err)
	}
	me := auth.GetUser(c).ID
	for i, k := range keys {
		if u, err := a.core.GetUser(k.UserID, "", ""); err == nil && u.UserRole.ID == auth.SuperAdminRoleID {
			keys[i].Username = u.Username
		}
		keys[i].Mine = k.UserID == me
	}
	return keys, nil
}

// DenmaCreateHubMCPKey makes a hub key for the superadmin making it; it's shown this once.
func (a *App) DenmaCreateHubMCPKey(c echo.Context) error {
	if _, err := a.hub(c); err != nil {
		return err
	}
	var f struct {
		Name      string `json:"name"`
		Connector bool   `json:"connector"`
		ExpiresOn string `json:"expires_on"`
	}
	if err := c.Bind(&f); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if f.Name = strings.TrimSpace(f.Name); !strHasLen(f.Name, 1, 200) {
		return echo.NewHTTPError(http.StatusBadRequest, "Give the key a name, such as the assistant that uses it.")
	}
	var expires *time.Time
	if f.ExpiresOn = strings.TrimSpace(f.ExpiresOn); f.ExpiresOn != "" {
		t, err := time.Parse("2006-01-02", f.ExpiresOn)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "The expiry date isn't a date.")
		}
		if t = t.Add(24*time.Hour - time.Second); !t.After(time.Now()) {
			return echo.NewHTTPError(http.StatusBadRequest, "The expiry date has to be in the future.")
		}
		expires = &t
	}
	me := auth.GetUser(c)
	var n struct {
		All   int  `db:"all_keys"`
		Taken bool `db:"taken"`
	}
	if err := a.db.Get(&n, `SELECT COUNT(*) AS all_keys, COALESCE(BOOL_OR(connector AND hub_user_id = $1), FALSE) AS taken FROM denma.mcp_hub_keys`, me.ID); err != nil {
		return denmaInternal(err)
	}
	if n.All >= denmaMCPHubMaxKeys {
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("The hub can have at most %d keys.", denmaMCPHubMaxKeys))
	}
	if f.Connector && n.Taken {
		return echo.NewHTTPError(http.StatusBadRequest, "You already have a hub key usable from claude.ai: delete it first.")
	}
	key, hash, hint, err := denmaNewMCPSecret(denmaMCPKeyPrefix)
	if err != nil {
		return denmaInternal(err)
	}
	var id int
	if err := a.db.Get(&id, `INSERT INTO denma.mcp_hub_keys (hub_user_id, name, key_hash, key_hint, connector, expires_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`, me.ID, f.Name, hash, hint, f.Connector, expires, denmaAPIWho(c)); err != nil {
		if pe, ok := err.(*pq.Error); ok && pe.Code == "23505" {
			return echo.NewHTTPError(http.StatusBadRequest, "You already have a hub key usable from claude.ai: delete it first.")
		}
		return denmaInternal(err)
	}
	keys, err := a.hubMCPKeys(c, id)
	if err != nil || len(keys) == 0 {
		return echo.NewHTTPError(http.StatusInternalServerError, "The key was made but couldn't be read back.")
	}
	keys[0].Key = key
	return c.JSON(http.StatusOK, okResp{keys[0]})
}

// DenmaDeleteHubMCPKey deletes a hub key, any superadmin's; it stops working at once.
func (a *App) DenmaDeleteHubMCPKey(c echo.Context) error {
	if _, err := a.hub(c); err != nil {
		return err
	}
	id, _ := strconv.Atoi(c.Param("id"))
	res, err := a.db.Exec(`DELETE FROM denma.mcp_hub_keys WHERE id = $1`, id)
	if err != nil {
		return denmaInternal(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "That key doesn't exist (any more).")
	}
	return c.JSON(http.StatusOK, okResp{true})
}

package main

// denma: support replies' drafts, kept on the server (cmd/denma_support.go).

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

const denmaSupportDraftsSQL = `
CREATE TABLE IF NOT EXISTS denma.support_drafts (
    id          SERIAL PRIMARY KEY,
    request_id  INTEGER NOT NULL REFERENCES denma.support_requests(id) ON DELETE CASCADE,
    from_hub    BOOLEAN NOT NULL,
    user_id     INTEGER NOT NULL DEFAULT 0, -- the center user's; 0 for the hub's
    author_name TEXT NOT NULL,              -- who saved it last
    body        TEXT NOT NULL,
    version     INTEGER NOT NULL DEFAULT 1,
    updated_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE (request_id, from_hub, user_id)
);`

// denmaSupportDraft is a reply being written: in the hub, one the superadmins share; in a center, each user's own.
type denmaSupportDraft struct {
	Body      string    `db:"body" json:"body"`
	Name      string    `db:"author_name" json:"name"`
	Version   int       `db:"version" json:"version"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// draftOwner is whose draft the scope writes: the hub's, or the center user's.
func (s denmaSupportScope) draftOwner() (bool, int) {
	if s.Hub {
		return true, 0
	}
	return false, s.User.ID
}

// supportDraft is the scope's draft of a reply to a request, or nil.
func supportDraft(q sqlx.Queryer, s denmaSupportScope, id int) (*denmaSupportDraft, error) {
	if !s.Hub && !s.Writes {
		return nil, nil
	}
	hub, uid := s.draftOwner()
	var d denmaSupportDraft
	err := sqlx.Get(q, &d, `SELECT body, author_name, version, updated_at FROM denma.support_drafts
		WHERE request_id = $1 AND from_hub = $2 AND user_id = $3`, id, hub, uid)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, denmaInternal(err)
	}
	return &d, nil
}

// supportDraftScope is the scope of a draft's change, if it can see the request and write.
func (a *App) supportDraftScope(c echo.Context) (denmaSupportScope, int, error) {
	s, err := a.supportScope(c, denmaSupportHubRoute(c))
	if err != nil {
		return s, 0, err
	}
	if !s.Hub {
		if err := denmaSupportWriter(s); err != nil {
			return s, 0, err
		}
	}
	id, err := denmaSupportID(c)
	if err != nil {
		return s, 0, err
	}
	w, args := s.where(2)
	var ok bool
	if err := a.db.Get(&ok, `SELECT EXISTS (SELECT 1 FROM denma.support_requests r WHERE r.id = $1 AND `+w+`)`, append([]any{id}, args...)...); err != nil {
		return s, 0, denmaInternal(err)
	}
	if !ok {
		return s, 0, echo.NewHTTPError(http.StatusNotFound, "That request doesn't exist (any more).")
	}
	return s, id, nil
}

// denmaSupportDraftConflict says who saved the draft since the version the editor had.
func (a *App) denmaSupportDraftConflict(s denmaSupportScope, id int) error {
	d, err := supportDraft(a.db, s, id)
	if err != nil {
		return err
	}
	if d == nil {
		return echo.NewHTTPError(http.StatusConflict, "This draft was sent or discarded since you opened it. Copy your text, then reload the page.")
	}
	return echo.NewHTTPError(http.StatusConflict, fmt.Sprintf("%s saved this draft since you opened it. Copy your text, then reload the page to see theirs.", d.Name))
}

// DenmaSupportSaveDraft saves a reply being written, unless someone saved it since the version given. An empty one is discarded.
func (a *App) DenmaSupportSaveDraft(c echo.Context) error {
	s, id, err := a.supportDraftScope(c)
	if err != nil {
		return err
	}
	var f struct {
		Body    string `json:"body"`
		Version int    `json:"version"`
	}
	if err := c.Bind(&f); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Give the draft's body and version.")
	}
	body := strings.ReplaceAll(denmaSupportClean(f.Body, 0), "\r\n", "\n")
	if strings.TrimSpace(body) == "" {
		return a.denmaSupportDiscardDraft(c, s, id, f.Version)
	}
	d, err := a.supportSaveDraft(s, id, denmaSupportName(s.User), body, f.Version)
	if err != nil {
		return err
	}
	d.Body = ""
	return c.JSON(http.StatusOK, okResp{d})
}

// supportSaveDraft saves a draft's text as name, unless someone saved it since version (0: a new draft).
func (a *App) supportSaveDraft(s denmaSupportScope, id int, name, body string, version int) (denmaSupportDraft, error) {
	var d denmaSupportDraft
	if utf8.RuneCountInString(body) > denmaSupportMaxBody {
		return d, echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Make it at most %d characters.", denmaSupportMaxBody))
	}
	hub, uid := s.draftOwner()
	var err error
	if version == 0 {
		err = a.db.Get(&d, `INSERT INTO denma.support_drafts (request_id, from_hub, user_id, author_name, body) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (request_id, from_hub, user_id) DO NOTHING RETURNING body, author_name, version, updated_at`,
			id, hub, uid, name, body)
	} else {
		err = a.db.Get(&d, `UPDATE denma.support_drafts SET body = $5, author_name = $4, version = version + 1, updated_at = NOW()
			WHERE request_id = $1 AND from_hub = $2 AND user_id = $3 AND version = $6 RETURNING body, author_name, version, updated_at`,
			id, hub, uid, name, body, version)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return d, a.denmaSupportDraftConflict(s, id)
	}
	if err != nil {
		return d, denmaInternal(err)
	}
	return d, nil
}

// DenmaSupportDeleteDraft discards a draft, unless someone saved it since the version given (?version=).
func (a *App) DenmaSupportDeleteDraft(c echo.Context) error {
	s, id, err := a.supportDraftScope(c)
	if err != nil {
		return err
	}
	v, _ := strconv.Atoi(c.QueryParam("version"))
	return a.denmaSupportDiscardDraft(c, s, id, v)
}

func (a *App) denmaSupportDiscardDraft(c echo.Context, s denmaSupportScope, id, version int) error {
	if version == 0 {
		return c.JSON(http.StatusOK, okResp{denmaSupportDraft{}})
	}
	hub, uid := s.draftOwner()
	res, err := a.db.Exec(`DELETE FROM denma.support_drafts WHERE request_id = $1 AND from_hub = $2 AND user_id = $3 AND version = $4`, id, hub, uid, version)
	if err != nil {
		return denmaInternal(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if d, err := supportDraft(a.db, s, id); err != nil || d != nil {
			return a.denmaSupportDraftConflict(s, id)
		}
	}
	return c.JSON(http.StatusOK, okResp{denmaSupportDraft{}})
}

// denmaSupportSentDraft deletes the draft of a reply being sent, in its transaction.
func denmaSupportSentDraft(tx *sqlx.Tx, s denmaSupportScope, id int) error {
	hub, uid := s.draftOwner()
	_, err := tx.Exec(`DELETE FROM denma.support_drafts WHERE request_id = $1 AND from_hub = $2 AND user_id = $3`, id, hub, uid)
	return err
}

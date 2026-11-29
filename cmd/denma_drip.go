package main

// denma: a campaign's slice: people from another list besides its own, picked in turn or at random when it starts.

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/listmonk/internal/auth"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
	null "gopkg.in/volatiletech/null.v6"
)

// denmaDripSQL adds the slice's columns, its picks and each list's turns, in a center and the hub.
const denmaDripSQL = `
ALTER TABLE campaigns ADD COLUMN IF NOT EXISTS denma_drip_list INTEGER NULL REFERENCES lists(id) ON DELETE SET NULL;
ALTER TABLE campaigns ADD COLUMN IF NOT EXISTS denma_drip_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE campaigns ADD COLUMN IF NOT EXISTS denma_drip_random BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE campaigns ADD COLUMN IF NOT EXISTS denma_drip_picked_at TIMESTAMP WITH TIME ZONE NULL;
ALTER TABLE campaigns ADD COLUMN IF NOT EXISTS denma_drip_note TEXT NOT NULL DEFAULT '';
CREATE TABLE IF NOT EXISTS denma_drip_picks (
    campaign_id   INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    subscriber_id INTEGER NOT NULL REFERENCES subscribers(id) ON DELETE CASCADE,
    PRIMARY KEY (campaign_id, subscriber_id)
);
CREATE INDEX IF NOT EXISTS denma_drip_picks_sub ON denma_drip_picks (subscriber_id);
CREATE TABLE IF NOT EXISTS denma_drip_turns (
    list_id       INTEGER NOT NULL REFERENCES lists(id) ON DELETE CASCADE,
    subscriber_id INTEGER NOT NULL REFERENCES subscribers(id) ON DELETE CASCADE,
    picked_at     TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (list_id, subscriber_id)
);
CREATE INDEX IF NOT EXISTS denma_drip_turns_sub ON denma_drip_turns (subscriber_id);
`

// denmaDripMax is the most people a slice can add.
const denmaDripMax = 100000

// denmaDripBrakeRate is the SES account complaint rate at which no slice is picked (the SES alarm's level).
const denmaDripBrakeRate = 0.0008

// denmaDripBrake is why no slice is picked now, or "": SES's account complaint rate at or over the brake.
func denmaDripBrake() string {
	if denmaHub == nil {
		return ""
	}
	s, _ := denmaHub.ses()
	if s == nil {
		return ""
	}
	read := func() (denmaSESReputation, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Reputation(ctx)
	}
	var r denmaSESReputation
	var err error
	if _, dev := s.(*denmaFakeSES); dev {
		r, err = read()
	} else {
		r, err = denmaCachedFor("ses|reputation", denmaSESReputationTTL, read)
	}
	if err != nil {
		lo.Printf("denma: error reading the SES account's complaint rate for a slice: %v", err)
		return "Amazon SES's complaint rate couldn't be read"
	}
	if r.ComplaintRate != nil && *r.ComplaintRate >= denmaDripBrakeRate {
		return fmt.Sprintf("Amazon SES's complaint rate for all centers is %.3f%%, at or over %.2f%%",
			*r.ComplaintRate*100, denmaDripBrakeRate*100)
	}
	return ""
}

// denmaDripSubscribedSQL is true when subscriber_lists row sl of list l gets campaigns.
const denmaDripSubscribedSQL = `(CASE WHEN l.optin = 'double' THEN sl.status = 'confirmed' ELSE sl.status != 'unsubscribed' END)`

// denmaDripPoolSQL is who list $1 can add to a campaign with lists $2 and tags $3, with when each was last picked from it.
const denmaDripPoolSQL = `
SELECT sl.subscriber_id AS id, t.picked_at FROM subscriber_lists sl
JOIN lists l ON l.id = sl.list_id
JOIN subscribers s ON s.id = sl.subscriber_id AND s.status != 'blocklisted'
LEFT JOIN denma_drip_turns t ON t.list_id = sl.list_id AND t.subscriber_id = sl.subscriber_id
WHERE sl.list_id = $1 AND ` + denmaDripSubscribedSQL + `
    AND NOT ('` + denmaAPIListTag + `' = ANY(COALESCE(l.tags, '{}')))
    AND NOT EXISTS (SELECT 1 FROM subscriber_lists rl JOIN lists r ON r.id = rl.list_id
        WHERE rl.subscriber_id = sl.subscriber_id AND rl.list_id = ANY($2::INT[])
        AND (CASE WHEN r.optin = 'double' THEN rl.status = 'confirmed' ELSE rl.status != 'unsubscribed' END))
    AND NOT (CARDINALITY($3::TEXT[]) > 0 AND COALESCE(s.attribs->'tags' ?| $3::TEXT[], false))`

// denmaDripPickSQL picks $5 of the pool for campaign $4, those picked longest ago first (or at random, $6).
const denmaDripPickSQL = `
WITH pool AS (` + denmaDripPoolSQL + `),
picked AS (
    INSERT INTO denma_drip_picks (campaign_id, subscriber_id)
    SELECT $4, id FROM pool
    ORDER BY (CASE WHEN $6 THEN NULL ELSE picked_at END) ASC NULLS FIRST, random()
    LIMIT $5
    RETURNING subscriber_id
),
turns AS (
    INSERT INTO denma_drip_turns (list_id, subscriber_id, picked_at)
    SELECT $1, subscriber_id, NOW() FROM picked
    ON CONFLICT (list_id, subscriber_id) DO UPDATE SET picked_at = EXCLUDED.picked_at
)
SELECT COUNT(*) FROM picked`

// denmaDripActiveSQL is true for campaign c's pick p still subscribed to the slice's list and not blocklisted.
const denmaDripActiveSQL = `EXISTS (SELECT 1 FROM subscriber_lists sl JOIN lists l ON l.id = sl.list_id
	JOIN subscribers s ON s.id = sl.subscriber_id AND s.status != 'blocklisted'
	WHERE sl.subscriber_id = p.subscriber_id AND sl.list_id = c.denma_drip_list AND ` + denmaDripSubscribedSQL + `)`

// denmaHasDrip reports whether the campaign has a slice.
func (c campReq) denmaHasDrip() bool {
	return c.DripList.Valid && c.DripCount > 0
}

// denmaCheckDrip tidies and checks a campaign's slice: a list the user manages, not one of its own.
func (a *App) denmaCheckDrip(o *campReq, c echo.Context) error {
	if !o.DripList.Valid || o.DripList.Int <= 0 || o.DripCount <= 0 {
		o.DripList, o.DripCount, o.DripRandom = null.Int{}, 0, false
		return a.denmaDripUnchangedOnceStarted(o)
	}
	if o.DripCount > denmaDripMax {
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("At most %d people can come from another list.", denmaDripMax))
	}
	id := o.DripList.Int
	for _, l := range o.ListIDs {
		if l == id {
			return echo.NewHTTPError(http.StatusBadRequest, "The other list is one of the campaign's lists: choose another, or take it off its lists.")
		}
	}
	u := auth.GetUser(c)
	var api bool
	err := a.db.Get(&api, `SELECT '`+denmaAPIListTag+`' = ANY(COALESCE(tags, '{}')) FROM lists WHERE id = $1`, id)
	if err == sql.ErrNoRows || (err == nil && len(u.FilterListsByPerm(auth.PermTypeManage, []int{id})) == 0) {
		o.DripList, o.DripCount, o.DripRandom = null.Int{}, 0, false // as lists: one that's gone, or not the user's, is left out
		return a.denmaDripUnchangedOnceStarted(o)
	}
	if err != nil {
		return denmaInternal(err)
	}
	if api {
		return echo.NewHTTPError(http.StatusBadRequest, "A sending API campaign's list can't be used here.")
	}
	return a.denmaDripUnchangedOnceStarted(o)
}

// denmaDripUnchangedOnceStarted refuses a change to the slice of a campaign that has started sending.
func (a *App) denmaDripUnchangedOnceStarted(o *campReq) error {
	if o.ID == 0 {
		return nil
	}
	var changed bool
	err := a.db.Get(&changed, `SELECT started_at IS NOT NULL AND (denma_drip_list IS DISTINCT FROM $2
		OR denma_drip_count <> $3 OR denma_drip_random <> $4) FROM campaigns WHERE id = $1`,
		o.ID, denmaDripArgs(o), o.DripCount, o.DripRandom)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return denmaInternal(err)
	}
	if changed {
		return echo.NewHTTPError(http.StatusBadRequest, "Who it also goes to from another list can't be changed once the campaign has started.")
	}
	return nil
}

// denmaDripArgs is a slice's list, or nil, for the campaign's columns.
func denmaDripArgs(o *campReq) any {
	if !o.denmaHasDrip() {
		return nil
	}
	return o.DripList.Int
}

// denmaDripPickDue picks the slices of campaigns that are starting, returning those it couldn't pick for.
func denmaDripPickDue(db *sqlx.DB) ([]int64, error) {
	var ids []int
	if err := db.Select(&ids, `SELECT id FROM campaigns WHERE denma_drip_picked_at IS NULL
		AND denma_drip_count > 0 AND denma_drip_list IS NOT NULL
		AND (status = 'running' OR (status = 'scheduled' AND NOW() >= send_at))`); err != nil {
		return nil, fmt.Errorf("finding the slices to pick: %w", err)
	}
	var failed []int64
	for _, id := range ids {
		if _, err := denmaDripPick(db, id); err != nil {
			lo.Printf("denma: error picking campaign %d's slice; it waits: %v", id, err)
			failed = append(failed, int64(id))
		}
	}
	return failed, nil
}

// denmaDripPick picks campaign id's slice once, returning how many it picked.
func denmaDripPick(db *sqlx.DB, id int) (int, error) {
	held := denmaDripBrake()
	tx, err := db.Beginx()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var c struct {
		List     null.Int       `db:"denma_drip_list"`
		Count    int            `db:"denma_drip_count"`
		Random   bool           `db:"denma_drip_random"`
		PickedAt null.Time      `db:"denma_drip_picked_at"`
		LastSub  int            `db:"last_subscriber_id"`
		Tags     pq.StringArray `db:"denma_tags"`
		Lists    pq.Int64Array  `db:"lists"`
	}
	if err := tx.Get(&c, `SELECT denma_drip_list, denma_drip_count, denma_drip_random, denma_drip_picked_at, last_subscriber_id, denma_tags,
		ARRAY(SELECT list_id FROM campaign_lists WHERE campaign_id = $1 AND list_id IS NOT NULL) AS lists
		FROM campaigns WHERE id = $1 FOR UPDATE`, id); err != nil {
		return 0, err
	}
	if c.PickedAt.Valid || !c.List.Valid || c.Count <= 0 {
		return 0, nil
	}
	if c.LastSub > 0 {
		held = "the campaign had already started sending"
	}
	if held != "" {
		if _, err := tx.Exec(`UPDATE campaigns SET denma_drip_picked_at = NOW(), denma_drip_note = $2 WHERE id = $1`, id, held); err != nil {
			return 0, err
		}
		return 0, tx.Commit()
	}
	var n int
	if err := tx.Get(&n, denmaDripPickSQL, c.List.Int, c.Lists, c.Tags, id, c.Count, c.Random); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`UPDATE campaigns SET denma_drip_picked_at = NOW(), denma_drip_note = '' WHERE id = $1`, id); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}

// denmaDripCheck is what a campaign's slice adds, for the start confirmation.
type denmaDripCheck struct {
	ListID    int       `json:"list_id"`
	ListName  string    `json:"list_name"`
	Count     int       `json:"count"`     // asked for
	Random    bool      `json:"random"`    // at random, not in turn
	Available int       `json:"available"` // on the list and not reached otherwise
	Never     int       `json:"never"`     // of those, never picked from it
	Adds      int       `json:"adds"`      // how many it adds
	PickedAt  null.Time `json:"picked_at"` // when it was picked, if it has been
	Held      string    `json:"held"`      // why no one would be picked now, if so
}

// denmaDripFigures counts what list dripList's slice of count adds to campaign id with lists and tags.
func (a *App) denmaDripFigures(id, dripList, count int, random bool, listIDs []int, tags []string) (*denmaDripCheck, error) {
	if dripList <= 0 || count <= 0 {
		return nil, nil
	}
	d := &denmaDripCheck{ListID: dripList, Count: count, Random: random}
	if err := a.db.Get(&d.ListName, `SELECT COALESCE((SELECT name FROM lists WHERE id = $1), '')`, dripList); err != nil {
		return nil, denmaInternal(err)
	}
	if err := a.db.Get(&d.PickedAt, `SELECT denma_drip_picked_at FROM campaigns WHERE id = $1`, id); err != nil {
		return nil, denmaInternal(err)
	}
	if d.PickedAt.Valid {
		err := a.db.Get(&d.Adds, `SELECT COUNT(*) FROM denma_drip_picks p JOIN campaigns c ON c.id = p.campaign_id
			WHERE p.campaign_id = $1 AND `+denmaDripActiveSQL, id)
		if err != nil {
			return nil, denmaInternal(err)
		}
		d.Available = d.Adds
		return d, nil
	}
	err := a.db.QueryRow(`SELECT COUNT(*), COUNT(*) FILTER (WHERE picked_at IS NULL) FROM (`+denmaDripPoolSQL+`) pool`,
		dripList, pq.Array(listIDs), pq.Array(tags)).Scan(&d.Available, &d.Never)
	if err != nil {
		return nil, denmaInternal(err)
	}
	d.Adds = min(count, d.Available)
	if d.Held = denmaDripBrake(); d.Held != "" {
		d.Adds = 0
	}
	return d, nil
}

// denmaDripOutcome is what a campaign's slice led to.
type denmaDripOutcome struct {
	ListID        null.Int  `db:"list_id" json:"list_id"`
	ListName      string    `db:"list_name" json:"list_name"`
	Count         int       `db:"count" json:"count"`
	Random        bool      `db:"random" json:"random"`
	PickedAt      null.Time `db:"picked_at" json:"picked_at"`
	Note          string    `db:"note" json:"note"`
	Picked        int       `db:"picked" json:"picked"`
	Sent          int       `db:"sent" json:"sent"`
	FeedbackSends int       `db:"feedback_sends" json:"feedback_sends"` // to providers that report complaints
	Opened        int       `db:"opened" json:"opened"`
	Clicked       int       `db:"clicked" json:"clicked"`
	Unsubscribed  int       `db:"unsubscribed" json:"unsubscribed"`
	Bounced       int       `db:"bounced" json:"bounced"`
	Complaints    int       `db:"complaints" json:"complaints"`
}

// denmaDripOutcomeSQL is campaign $1's slice and what it led to.
const denmaDripOutcomeSQL = `
SELECT c.denma_drip_list AS list_id, COALESCE(l.name, '') AS list_name, c.denma_drip_count AS count,
    c.denma_drip_random AS random, c.denma_drip_picked_at AS picked_at, c.denma_drip_note AS note,
    (SELECT COUNT(*) FROM denma_drip_picks p WHERE p.campaign_id = c.id) AS picked,
    (SELECT COUNT(DISTINCT m.subscriber_id) FROM denma_messages m JOIN denma_drip_picks p ON p.campaign_id = c.id AND p.subscriber_id = m.subscriber_id
        WHERE m.campaign_id = c.id AND m.kind = 'campaign' AND m.status IN ('sent', 'uncertain')) AS sent,
    (SELECT COUNT(*) FROM denma_messages m JOIN denma_drip_picks p ON p.campaign_id = c.id AND p.subscriber_id = m.subscriber_id
        WHERE m.campaign_id = c.id AND ` + denmaFeedbackSent + `) AS feedback_sends,
    (SELECT COUNT(DISTINCT v.subscriber_id) FROM campaign_views v JOIN denma_drip_picks p ON p.campaign_id = c.id AND p.subscriber_id = v.subscriber_id
        WHERE v.campaign_id = c.id) AS opened,
    (SELECT COUNT(DISTINCT k.subscriber_id) FROM link_clicks k JOIN denma_drip_picks p ON p.campaign_id = c.id AND p.subscriber_id = k.subscriber_id
        WHERE k.campaign_id = c.id) AS clicked,
    (SELECT COUNT(*) FROM denma_campaign_unsubs u WHERE u.campaign_id = c.id AND u.drip) AS unsubscribed,
    (SELECT COUNT(DISTINCT b.subscriber_id) FROM bounces b JOIN denma_drip_picks p ON p.campaign_id = c.id AND p.subscriber_id = b.subscriber_id
        WHERE b.campaign_id = c.id AND b.type <> 'complaint') AS bounced,
    (SELECT COUNT(DISTINCT b.subscriber_id) FROM bounces b JOIN denma_drip_picks p ON p.campaign_id = c.id AND p.subscriber_id = b.subscriber_id
        WHERE b.campaign_id = c.id AND b.type = 'complaint') AS complaints
FROM campaigns c LEFT JOIN lists l ON l.id = c.denma_drip_list
WHERE c.id = $1`

func initDenmaDripHandlers(g *echo.Group, a *App) {
	pm := a.auth.Perm
	g.GET("/api/denma/campaigns/:id/drip", pm(hasID(a.DenmaCampaignDrip), "campaigns:get_all", "campaigns:get"))
}

// DenmaCampaignDrip returns a campaign's slice and what it led to.
func (a *App) DenmaCampaignDrip(c echo.Context) error {
	id := getID(c)
	if err := a.checkCampaignPerm(auth.PermTypeGet, id, c); err != nil {
		return err
	}
	var out denmaDripOutcome
	if err := a.db.Get(&out, denmaDripOutcomeSQL, id); err != nil {
		if err == sql.ErrNoRows {
			return echo.NewHTTPError(http.StatusNotFound, "There's no such campaign.")
		}
		return denmaInternal(err)
	}
	return c.JSON(http.StatusOK, okResp{out})
}


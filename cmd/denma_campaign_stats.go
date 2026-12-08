package main

// denma: what each campaign led to (unsubscribes, bounces, complaints), for Campaign reports.

import (
	"fmt"
	"net/http"
	"time"

	"github.com/knadh/listmonk/internal/auth"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
)

// denmaCampaignStatsSQL makes the tables, in a center (denmaFeaturesSQL).
const denmaCampaignStatsSQL = `
CREATE TABLE IF NOT EXISTS denma_stat_starts (
    stat  TEXT PRIMARY KEY,
    since TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS denma_campaign_unsubs (
    campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE ON UPDATE CASCADE,
    created_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS denma_campaign_unsubs_campaign ON denma_campaign_unsubs (campaign_id);
ALTER TABLE denma_campaign_unsubs ADD COLUMN IF NOT EXISTS drip BOOLEAN NOT NULL DEFAULT false;
INSERT INTO denma_stat_starts (stat) VALUES ('campaign_unsubs') ON CONFLICT (stat) DO NOTHING;
CREATE INDEX IF NOT EXISTS denma_views_camp_sub ON campaign_views (campaign_id, subscriber_id, created_at);
`

// denmaCampaignUnsubSQL counts subscriber $2's opt-out for campaign $1, marked if they were in its slice.
const denmaCampaignUnsubSQL = `INSERT INTO denma_campaign_unsubs (campaign_id, drip)
	SELECT c.id, EXISTS (SELECT 1 FROM denma_drip_picks p JOIN subscribers s ON s.id = p.subscriber_id
		WHERE p.campaign_id = c.id AND s.uuid::TEXT = $2)
	FROM campaigns c WHERE c.uuid::TEXT = $1`

type denmaCampaignOutcome struct {
	CampaignID   int `db:"campaign_id" json:"campaign_id"`
	Bounces      int `db:"bounces" json:"bounces"` // hard and soft
	Complaints   int `db:"complaints" json:"complaints"`
	Unsubscribes int `db:"unsubscribes" json:"unsubscribes"`
	// E-mails sent to providers that report complaints (cmd/denma_feedback.go).
	FeedbackSends int `db:"feedback_sends" json:"feedback_sends"`
}

// DenmaCampaignOutcomes returns campaigns' bounces, complaints and unsubscribes.
func (a *App) DenmaCampaignOutcomes(c echo.Context) error {
	ids, err := parseStringIDs(c.QueryParams()["id"])
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.errorInvalidIDs", "error", err.Error()))
	}
	for _, id := range ids {
		if err := a.checkCampaignPerm(auth.PermTypeGet, id, c); err != nil {
			return err
		}
	}
	out := struct {
		UnsubsSince *time.Time `json:"unsubscribes_since"`
		// Campaigns started from then on have all their e-mails recorded.
		FeedbackFrom *time.Time `json:"feedback_from"`
		// Opens and clicks count people (DenmaCampaignPeopleStats), not every one.
		IndividualTracking bool                   `json:"individual_tracking"`
		Results            []denmaCampaignOutcome `json:"results"`
	}{IndividualTracking: a.cfg.Privacy.IndividualTracking, Results: []denmaCampaignOutcome{}}
	if err := a.db.Get(&out.UnsubsSince, `SELECT (SELECT since FROM denma_stat_starts WHERE stat = 'campaign_unsubs')`); err != nil {
		return denmaInternal(err)
	}
	if err := a.db.Get(&out.FeedbackFrom, `SELECT `+denmaFeedbackFromSQL); err != nil {
		return denmaInternal(err)
	}
	if err := a.db.Select(&out.Results, `SELECT c.id AS campaign_id,
		(SELECT COUNT(*) FROM bounces b WHERE b.campaign_id = c.id AND b.type <> 'complaint') AS bounces,
		(SELECT COUNT(*) FROM bounces b WHERE b.campaign_id = c.id AND b.type = 'complaint') AS complaints,
		(SELECT COUNT(*) FROM denma_campaign_unsubs u WHERE u.campaign_id = c.id) AS unsubscribes,
		(SELECT COUNT(*) FROM denma_messages m WHERE m.campaign_id = c.id AND `+denmaFeedbackSent+`) AS feedback_sends
		FROM campaigns c WHERE c.id = ANY($1) ORDER BY c.id`, pq.Array(ids)); err != nil {
		return denmaInternal(err)
	}
	return c.JSON(http.StatusOK, okResp{out})
}

// DenmaCampaignPeopleStats returns, for each campaign, the people who opened and clicked it.
func (a *App) DenmaCampaignPeopleStats(c echo.Context) error {
	ids, err := parseStringIDs(c.QueryParams()["id"])
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.errorInvalidIDs", "error", err.Error()))
	}
	for _, id := range ids {
		if err := a.checkCampaignPerm(auth.PermTypeGet, id, c); err != nil {
			return err
		}
	}
	from, to := c.QueryParam("from"), c.QueryParam("to")
	if !strHasLen(from, 10, 30) || !strHasLen(to, 10, 30) {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("analytics.invalidDates"))
	}
	count := "COUNT(DISTINCT subscriber_id)"
	if !a.cfg.Privacy.IndividualTracking {
		count = "COUNT(*)"
	}
	out := []struct {
		CampaignID int `db:"campaign_id" json:"campaign_id"`
		Opened     int `db:"opened" json:"opened"`
		Clicked    int `db:"clicked" json:"clicked"`
	}{}
	if err := a.db.Select(&out, fmt.Sprintf(`SELECT c.id AS campaign_id, COALESCE(v.n, 0) AS opened, COALESCE(k.n, 0) AS clicked
		FROM campaigns c
		LEFT JOIN (SELECT campaign_id, %[1]s AS n FROM campaign_views
			WHERE campaign_id = ANY($1) AND created_at >= $2::TIMESTAMP AND created_at <= $3::TIMESTAMP GROUP BY campaign_id) v ON v.campaign_id = c.id
		LEFT JOIN (SELECT campaign_id, %[1]s AS n FROM link_clicks
			WHERE campaign_id = ANY($1) AND created_at >= $2::TIMESTAMP AND created_at <= $3::TIMESTAMP GROUP BY campaign_id) k ON k.campaign_id = c.id
		WHERE c.id = ANY($1) ORDER BY c.id`, count), pq.Array(ids), from, to); err != nil {
		return denmaInternal(err)
	}
	return c.JSON(http.StatusOK, okResp{out})
}

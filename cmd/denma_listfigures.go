package main

// denma: the Lists page's Subscribed and Blocklisted figures, counted for the lists shown.

import (
	"github.com/knadh/listmonk/models"
	"github.com/lib/pq"
)

const denmaListFiguresSQL = `SELECT sl.list_id,
	COUNT(*) FILTER (WHERE s.status = 'enabled' AND sl.status <> 'unsubscribed' AND NOT (l.optin = 'double' AND sl.status = 'unconfirmed')) AS subscribed,
	COUNT(*) FILTER (WHERE s.status = 'blocklisted') AS blocklisted
	FROM subscriber_lists sl JOIN subscribers s ON s.id = sl.subscriber_id JOIN lists l ON l.id = sl.list_id
	WHERE sl.list_id = ANY($1) GROUP BY sl.list_id`

// denmaListFigures adds each list's subscribed and blocklisted contacts to its counts.
func (a *App) denmaListFigures(lists []models.List) {
	if len(lists) == 0 {
		return
	}
	ids := make([]int, len(lists))
	for i, l := range lists {
		ids[i] = l.ID
	}
	var rows []struct {
		ListID      int `db:"list_id"`
		Subscribed  int `db:"subscribed"`
		Blocklisted int `db:"blocklisted"`
	}
	if err := a.db.Select(&rows, denmaListFiguresSQL, pq.Array(ids)); err != nil {
		a.log.Printf("error counting the lists' subscribed contacts: %v", err)
		return
	}
	for _, r := range rows {
		for i := range lists {
			if lists[i].ID != r.ListID {
				continue
			}
			if lists[i].SubscriberCounts == nil {
				lists[i].SubscriberCounts = models.StringIntMap{}
			}
			lists[i].SubscriberCounts["subscribed"] = r.Subscribed
			lists[i].SubscriberCounts["blocklisted"] = r.Blocklisted
		}
	}
}

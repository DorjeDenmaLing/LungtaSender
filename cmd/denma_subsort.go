package main

import "net/url"

// denmaSubSort sorts the Contacts pages by last updated, newest first, when no sort is chosen.
func denmaSubSort(q url.Values) {
	if q.Get("order_by") == "" {
		q.Set("order_by", "updated_at")
		q.Set("order", "desc")
	}
}

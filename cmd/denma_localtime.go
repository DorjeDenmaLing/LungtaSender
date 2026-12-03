package main

// denma: the admin's dates in the reader's time zone (static/admin/assets/js/denma-localtime.js).

import (
	"html/template"
	"time"

	"gopkg.in/volatiletech/null.v6"
)

// denmaLocalTimeFuncs replaces NiceDate, and adds DenmaTime and DenmaLongDate: each a <time> the admin's script
// rewrites in the reader's time zone, in the same format; the server's text stays without scripts.
func denmaLocalTimeFuncs(funcs template.FuncMap) {
	funcs["NiceDate"] = func(t any, withTime ...bool) template.HTML {
		if len(withTime) > 0 && withTime[0] {
			return denmaLocalTime(t, "Mon, 02 Jan 2006, 15:04", "datetime")
		}
		return denmaLocalTime(t, "Mon, 02 Jan 2006", "date")
	}
	funcs["DenmaTime"] = func(t any) template.HTML { return denmaLocalTime(t, "15:04", "time") }
	funcs["DenmaLongDate"] = func(t any) template.HTML { return denmaLocalTime(t, "January 02, 2006", "long") }
}

// denmaLocalTime is t in a <time> of the given kind (date, datetime, time, long), or "" for no time.
func denmaLocalTime(t any, layout, kind string) template.HTML {
	var tm time.Time
	switch v := t.(type) {
	case time.Time:
		tm = v
	case null.Time:
		if v.Valid {
			tm = v.Time
		}
	case *time.Time:
		if v != nil {
			tm = *v
		}
	}
	if tm.IsZero() {
		return ""
	}
	return template.HTML(`<time datetime="` + tm.UTC().Format(time.RFC3339) + `" data-denma-local="` + kind + `">` +
		template.HTMLEscapeString(tm.Format(layout)) + `</time>`)
}

package main

import (
	"html/template"
	"testing"
	"time"

	"gopkg.in/volatiletech/null.v6"
)

// NiceDate writes a <time> with its moment in UTC, for the page's script; no time writes nothing.
func TestDenmaLocalTime(t *testing.T) {
	funcs := template.FuncMap{}
	denmaLocalTimeFuncs(funcs)
	nice := funcs["NiceDate"].(func(any, ...bool) template.HTML)
	at := time.Date(2026, 12, 3, 15, 1, 0, 0, time.UTC)
	for _, c := range []struct {
		got, want template.HTML
	}{
		{nice(at), `<time datetime="2026-12-03T15:01:00Z" data-denma-local="date">Thu, 03 Dec 2026</time>`},
		{nice(null.TimeFrom(at), true), `<time datetime="2026-12-03T15:01:00Z" data-denma-local="datetime">Thu, 03 Dec 2026, 15:01</time>`},
		{funcs["DenmaTime"].(func(any) template.HTML)(&at), `<time datetime="2026-12-03T15:01:00Z" data-denma-local="time">15:01</time>`},
		{funcs["DenmaLongDate"].(func(any) template.HTML)(at), `<time datetime="2026-12-03T15:01:00Z" data-denma-local="long">December 03, 2026</time>`},
		{nice(null.Time{}), ""},
		{nice(time.Time{}), ""},
		{nice("2026-12-03"), ""},
	} {
		if c.got != c.want {
			t.Errorf("got %s, want %s", c.got, c.want)
		}
	}
}

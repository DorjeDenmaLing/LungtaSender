package models

// denma: Outlook's conditional comments reach the e-mail; html/template removes comments.

import (
	"regexp"
	"strconv"
	"strings"
)

var reDenmaMSOMarker = regexp.MustCompile(`(?i)<!--\[if [^\]<>]{1,100}\]>(?:<!-->)?|(?:<!--)?<!\[endif\]-->`)

// DenmaKeepMSO writes each conditional comment marker outside template actions as {{ Safe "..." }}.
func DenmaKeepMSO(s string) string {
	if !strings.Contains(s, "<!") {
		return s
	}
	var b strings.Builder
	last := 0
	for _, loc := range reDenmaAction.FindAllStringIndex(s, -1) {
		b.WriteString(denmaSafeMSO(s[last:loc[0]]))
		b.WriteString(s[loc[0]:loc[1]])
		last = loc[1]
	}
	b.WriteString(denmaSafeMSO(s[last:]))
	return b.String()
}

func denmaSafeMSO(s string) string {
	return reDenmaMSOMarker.ReplaceAllStringFunc(s, func(m string) string {
		return `{{ Safe ` + strconv.Quote(m) + ` }}`
	})
}

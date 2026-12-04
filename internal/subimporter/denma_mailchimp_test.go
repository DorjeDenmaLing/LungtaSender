package subimporter

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"
)

// TestDenmaMailchimp: a Mailchimp export's kind from its header, and its rows as the importer's columns.
func TestDenmaMailchimp(t *testing.T) {
	sub := `"Email Address","First Name","Last Name",Address,MEMBER_RATING,OPTIN_TIME,OPTIN_IP,CONFIRM_TIME,LAST_CHANGED,LEID,EUID,TAGS,SOURCE,UNSUB_TIME,"Fav Colour!"`
	cases := map[string]string{
		sub: DenmaMailchimpSubscribed,
		`"Email Address",MEMBER_RATING,OPTIN_TIME,UNSUB_TIME,UNSUB_REASON,LEID,EUID`:  DenmaMailchimpUnsubscribed,
		`"Email Address",MEMBER_RATING,OPTIN_TIME,CLEAN_TIME,UNSUB_TIME,LEID,EUID`:    DenmaMailchimpCleaned,
		"\uFEFF\"Email Address\",MEMBER_RATING,OPTIN_TIME,LEID,EUID":                  DenmaMailchimpSubscribed,
		`email,name,attributes`:                                                       "",
		`"Email Address","First Name"`:                                                "",
	}
	for hdr, want := range cases {
		kind, r := DenmaMailchimpHeader(strings.NewReader(hdr+"\na,b\n"), ',')
		if kind != want {
			t.Errorf("%q: kind %q, want %q", hdr, kind, want)
		}
		if b, _ := io.ReadAll(r); !strings.HasPrefix(string(b), strings.TrimPrefix(hdr, "\uFEFF")) {
			t.Errorf("%q: the reader lost the header: %q", hdr, b)
		}
	}

	in := sub + "\n" +
		`a@example.com,Jane,"Mary Doe",,4,"2025-11-21 08:23:45",192.0.2.1,"2025-11-21 08:23:46","2026-01-02 03:04:05",1,e1,"""RCM"",""DCL 2026"",""A, B""","List Import",,blue` + "\n" +
		`b@example.com,,,,2,"2025-12-01 10:00:00",,,,2,e2,,,,` + "\n"
	var out bytes.Buffer
	if err := DenmaMailchimpCSV(strings.NewReader(in), &out, ','); err != nil {
		t.Fatal(err)
	}
	recs, err := csv.NewReader(&out).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(recs[0], []string{"email", "first_name", "last_name", "attributes"}) || len(recs) != 3 {
		t.Fatalf("header or rows: %q", recs)
	}
	if !reflect.DeepEqual(recs[1][:3], []string{"a@example.com", "Jane", "Mary Doe"}) {
		t.Errorf("first row: %q", recs[1][:3])
	}
	var a map[string]any
	if err := json.Unmarshal([]byte(recs[1][3]), &a); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"tags":                    []any{"RCM", "DCL 2026", "A, B"},
		"consent_at":              "2025-11-21 08:23:46",
		"consent_source":          "Mailchimp: List Import",
		"mailchimp_member_rating": "4", "mailchimp_optin_time": "2025-11-21 08:23:45", "mailchimp_optin_ip": "192.0.2.1",
		"mailchimp_confirm_time": "2025-11-21 08:23:46", "mailchimp_last_changed": "2026-01-02 03:04:05",
		"mailchimp_leid": "1", "mailchimp_euid": "e1", "mailchimp_source": "List Import", "mailchimp_fav_colour": "blue",
	}
	if !reflect.DeepEqual(a, want) {
		t.Errorf("attributes:\n got %v\nwant %v", a, want)
	}
	a = nil
	if err := json.Unmarshal([]byte(recs[2][3]), &a); err != nil {
		t.Fatal(err)
	}
	if a["consent_at"] != "2025-12-01 10:00:00" || a["consent_source"] != "Mailchimp" || a["tags"] != nil {
		t.Errorf("second row: %v", a)
	}

	for kind, col := range map[string]string{"UNSUB_REASON": "unsubscribed_at", "CLEAN_TIME": "bounced_at"} {
		in := `"Email Address",MEMBER_RATING,OPTIN_TIME,CONFIRM_TIME,UNSUB_TIME,` + kind + `,LEID,EUID` + "\n" +
			`c@example.com,2,"2025-01-01 00:00:00","2025-01-01 00:00:00","2026-08-08 02:30:38","2026-08-08 02:30:38",3,e3` + "\n"
		out.Reset()
		if err := DenmaMailchimpCSV(strings.NewReader(in), &out, ','); err != nil {
			t.Fatal(err)
		}
		recs, _ := csv.NewReader(&out).ReadAll()
		a = nil
		json.Unmarshal([]byte(recs[1][3]), &a)
		if a[col] != "2026-08-08 02:30:38" || a["consent_at"] != nil {
			t.Errorf("%s: %v", kind, a)
		}
	}
}

package main

import (
	"strings"
	"testing"
)

// A center's stock sample visual template, as its footers were edited, gets
// the fork's text and link once; one whose text was changed is left alone.
func TestDenmaSampleSwap(t *testing.T) {
	old, err := denmaSampleParts(denmaSampleOld)
	if err != nil {
		t.Fatal(err)
	}
	cur, err := denmaSampleParts(denmaSampleNew)
	if err != nil {
		t.Fatal(err)
	}
	if old.html == "" || old.text == "" || old.url == "" || cur.html == "" || cur.text == "" || cur.url == "" {
		t.Fatalf("parts not found: %+v %+v", old, cur)
	}
	b, _ := fs.Read(denmaSampleOld + ".tpl")
	s, _ := fs.Read(denmaSampleOld + ".json")
	body, _ := denmaWithAddress(string(b))
	body, _ = denmaWithContact(body)
	src, _ := denmaEditSource(string(s), denmaWithAddress)
	src, _ = denmaEditSource(src, denmaWithContact)

	nb, ns, ok := denmaSampleSwap(body, src, old, cur)
	if !ok || strings.Contains(nb, "listmonk.app") || strings.Contains(ns, "listmonk.app") ||
		!strings.Contains(nb, "{{ CenterWebsite }}") || !strings.Contains(ns, "CenterWebsite") {
		t.Errorf("not swapped (%v): %s", ok, nb)
	}
	if _, _, again := denmaSampleSwap(nb, ns, old, cur); again {
		t.Error("swapped twice")
	}
	edited := strings.Replace(src, "This is a test e-mail campaign.", "Our news.", 1)
	if _, _, ok := denmaSampleSwap(body, edited, old, cur); ok {
		t.Error("an edited sample was changed")
	}
}

package main

import (
	"testing"
	"time"

	"github.com/knadh/koanf/v2"
	"github.com/knadh/listmonk/models"
)

// The hub's limits: staff's and superadmins', from 5 minutes to a day.
func TestDenmaIdleSettings(t *testing.T) {
	old := denmaHub
	defer func() { denmaHub = old }()
	denmaHub = &denmaCenters{}
	for _, c := range []struct {
		staff, super int
		ok           bool
	}{{120, 60, true}, {5, 1440, true}, {4, 60, false}, {120, 1441, false}, {0, 60, false}} {
		err := denmaCheckIdleSettings(&models.Settings{DenmaIdleMinutes: c.staff, DenmaIdleMinutesSuperadmin: c.super})
		if (err == nil) != c.ok {
			t.Errorf("%d and %d minutes: got %v", c.staff, c.super, err)
		}
	}
}

// The limits as the hub's settings give them, for a superadmin or not.
func TestDenmaIdleLimit(t *testing.T) {
	old := denmaHub
	defer func() { denmaHub = old }()
	ko := koanf.New(".")
	_ = ko.Set("denma.idle_minutes", 120)
	_ = ko.Set("denma.idle_minutes_superadmin", 60)
	denmaHub = &denmaCenters{base: &App{ko: ko}}
	if got := denmaIdleLimit(false); got != 2*time.Hour {
		t.Errorf("staff: %v", got)
	}
	if got := denmaIdleLimit(true); got != time.Hour {
		t.Errorf("superadmins: %v", got)
	}
	_ = ko.Set("denma.idle_minutes", 0)
	if got, secs := denmaIdleLimit(false), denmaIdleSeconds(false); got != 0 || secs != int64(denmaSessionTTL.Seconds()) {
		t.Errorf("no limit: %v, %d seconds", got, secs)
	}
	denmaHub = nil
	if got := denmaIdleLimit(true); got != 0 {
		t.Errorf("no hub: %v", got)
	}
}

// Signing in again brings back the session of the hub, a superadmin's center or a person's.
func TestDenmaSignInAgain(t *testing.T) {
	hub := &App{ko: koanf.New(".")}
	ctr := &App{ko: koanf.New(".")}
	_ = ctr.ko.Set("denma.center", "ddl")
	for _, c := range []struct {
		a          *App
		superadmin bool
		want       string
	}{
		{hub, true, "/login?next=%2Fadmin"},
		{ctr, true, "/login?next=%2Fadmin%2Fcenters%2Fddl%2Fopen"},
		{ctr, false, "/login?next=%2Fc%2Fddl%2Fadmin"},
	} {
		if got := c.a.denmaSignInAgain(c.superadmin); got != c.want {
			t.Errorf("superadmin %v in %q: got %q, want %q", c.superadmin, c.a.ko.String("denma.center"), got, c.want)
		}
	}
}

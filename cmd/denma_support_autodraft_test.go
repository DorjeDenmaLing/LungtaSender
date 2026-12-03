package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestDenmaAutodraftPost: the trigger is fired with its token and Anthropic's headers; its session, refusals and Retry-After are read.
func TestDenmaAutodraftPost(t *testing.T) {
	var got *http.Request
	var body string
	answer := func(w http.ResponseWriter, r *http.Request) {}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		answer(w, r)
	}))
	defer srv.Close()

	answer = func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"type":"routine_fire","claude_code_session_id":"session_1","claude_code_session_url":"https://claude.ai/code/session_1"}`))
	}
	s, wait, err := denmaAutodraftPost(srv.Client(), srv.URL+"/fire", "sk-ant-oat01-abc")
	if err != nil || s != "https://claude.ai/code/session_1" || wait != 0 {
		t.Fatalf("fired: %q %v %v", s, wait, err)
	}
	if got.Method != http.MethodPost || got.Header.Get("Authorization") != "Bearer sk-ant-oat01-abc" ||
		got.Header.Get("anthropic-version") == "" || !strings.HasPrefix(body, `{"text":`) {
		t.Errorf("request: %s %v %s", got.Method, got.Header, body)
	}

	answer = func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"claude_code_session_url":"javascript:alert(1)"}`))
	}
	if s, _, err := denmaAutodraftPost(srv.Client(), srv.URL, "t"); err != nil || s != "" {
		t.Errorf("odd session address kept: %q %v", s, err)
	}

	answer = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"type":"error","error":{"type":"rate_limit_error","message":"Too many fires"}}`))
	}
	_, wait, err = denmaAutodraftPost(srv.Client(), srv.URL, "t")
	if err == nil || err.Error() != "Anthropic answered 429: Too many fires" || wait != 2*time.Minute {
		t.Errorf("429: %v %v", wait, err)
	}
}

// TestDenmaAutodraftForm: only Anthropic's trigger addresses and its tokens are taken.
func TestDenmaAutodraftForm(t *testing.T) {
	for _, u := range []string{
		"https://api.anthropic.com/v1/claude_code/routines/trig_01UXWohDHBgvqpQstyb7Ahin/fire",
	} {
		if !denmaAutodraftURL.MatchString(u) {
			t.Errorf("refused %s", u)
		}
	}
	for _, u := range []string{
		"http://api.anthropic.com/v1/claude_code/routines/trig_01UXWohDHBgvqpQstyb7Ahin/fire",
		"https://api.anthropic.com.evil.org/v1/claude_code/routines/trig_01UXWohDHBgvqpQstyb7Ahin/fire",
		"https://api.anthropic.com/v1/claude_code/routines/trig_01UXWohDHBgvqpQstyb7Ahin/fire?x=1",
		"https://api.anthropic.com/v1/claude_code/routines/../fire",
		"https://169.254.169.254/latest/meta-data",
	} {
		if denmaAutodraftURL.MatchString(u) {
			t.Errorf("took %s", u)
		}
	}
	if !denmaAutodraftToken.MatchString("sk-ant-oat01-" + strings.Repeat("a", 40)) {
		t.Error("refused a token")
	}
	for _, tok := range []string{"", "lmm_abc", "sk-ant-short", "sk-ant-oat01-" + strings.Repeat("a", 40) + "\nX: y"} {
		if denmaAutodraftToken.MatchString(tok) {
			t.Errorf("took %q", tok)
		}
	}
}

// TestDenmaAutodraftFire: the task starts for a new message, again while runs draft some, and hourly only a few times.
func TestDenmaAutodraftFire(t *testing.T) {
	for _, c := range []struct {
		s    denmaAutodraftState
		want bool
	}{
		{denmaAutodraftState{Due: true, Waiting: 1, New: true}, true},
		{denmaAutodraftState{Due: false, Waiting: 1, New: true}, false},
		{denmaAutodraftState{Due: true, Waiting: 0, New: true, Hourly: true}, false},
		{denmaAutodraftState{Due: true, Waiting: 12, FiredWaiting: 20}, true},
		{denmaAutodraftState{Due: true, Waiting: 12, FiredWaiting: 12}, false},
		{denmaAutodraftState{Due: true, Waiting: 1, FiredWaiting: 1, Hourly: true, Stale: 2}, true},
		{denmaAutodraftState{Due: true, Waiting: 1, FiredWaiting: 1, Hourly: true, Stale: 3}, false},
		{denmaAutodraftState{Due: true, Waiting: 1, FiredWaiting: 1, Hourly: true, Stale: 3, New: true}, true},
	} {
		if got := c.s.fire(); got != c.want {
			t.Errorf("%+v: got %v", c.s, got)
		}
	}
}

package auth

import (
	"errors"
	"testing"
	"time"
)

// A session unused longer than its user's limit is refused; one without a record of activity isn't.
func TestDenmaCheckIdle(t *testing.T) {
	old := DenmaIdle
	defer func() { DenmaIdle = old }()
	DenmaIdle = func(superadmin bool) time.Duration {
		if superadmin {
			return time.Hour
		}
		return 2 * time.Hour
	}
	ago := func(d time.Duration) map[string]any {
		return map[string]any{DenmaActiveKey: float64(time.Now().Add(-d).Unix())}
	}
	var staff, super User
	staff.UserRole.ID = 2
	super.UserRole.ID = SuperAdminRoleID
	lookup := errors.New("lookup")
	for _, c := range []struct {
		name string
		vars map[string]any
		u    User
		err  error
		want error
	}{
		{"staff, 90 minutes", ago(90 * time.Minute), staff, nil, nil},
		{"staff, 121 minutes", ago(121 * time.Minute), staff, nil, errDenmaIdle},
		{"superadmin, 59 minutes", ago(59 * time.Minute), super, nil, nil},
		{"superadmin, 61 minutes", ago(61 * time.Minute), super, nil, errDenmaIdle},
		{"no record", map[string]any{}, super, nil, nil},
		{"the lookup's error", ago(0), staff, lookup, lookup},
	} {
		if got := denmaCheckIdle(c.vars, c.u, c.err); !errors.Is(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	DenmaIdle = nil
	if err := denmaCheckIdle(ago(48*time.Hour), staff, nil); err != nil {
		t.Errorf("no limit: %v", err)
	}
}

package auth

// denma: a user the request's context already carries (cmd/denma_mcp.go), and sessions unused too long.

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

type denmaUserKey struct{}

// DenmaWithUser is ctx carrying u, for Middleware.
func DenmaWithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, denmaUserKey{}, u)
}

// denmaSetUser sets the user the request carries, if it does.
func denmaSetUser(c echo.Context) bool {
	u, ok := c.Request().Context().Value(denmaUserKey{}).(User)
	if ok {
		c.Set(UserHTTPCtxKey, u)
	}
	return ok
}

// DenmaIdle is how long a session lasts unused, for a superadmin or not; nil or 0, no limit (cmd/denma_idle.go).
var DenmaIdle func(superadmin bool) time.Duration

// DenmaActiveKey is the session's last activity, in Unix seconds.
const DenmaActiveKey = "active_at"

// errDenmaIdle is a session unused for longer than its limit.
var errDenmaIdle = echo.NewHTTPError(http.StatusForbidden, "You were signed out after a while without activity.")

// denmaCheckIdle refuses a session unused for longer than its user's limit; err is the user's lookup's.
func denmaCheckIdle(vars map[string]any, u User, err error) error {
	if err != nil || DenmaIdle == nil {
		return err
	}
	limit := DenmaIdle(u.UserRole.ID == SuperAdminRoleID)
	at, ok := vars[DenmaActiveKey].(float64)
	if limit <= 0 || !ok {
		return nil
	}
	if time.Since(time.Unix(int64(at), 0)) > limit {
		return errDenmaIdle
	}
	return nil
}

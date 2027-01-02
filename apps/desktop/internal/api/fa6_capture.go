package api

import (
	"context"
	"net/http"
)

// Fa6PowerPath takes the native app's power feed
// (server-patches/fa6-power-host.patch): the idle time and window focus
// for the phone push's at-the-desk check, and the lock / unlock / suspend /
// resume events for the activity recorder.
const Fa6PowerPath = "/api/native-power"

// Fa6Power posts one update: any of idleSeconds (float64), focused (bool),
// event (string).
func (c *Client) Fa6Power(ctx context.Context, update map[string]any) error {
	return c.do(ctx, http.MethodPost, Fa6PowerPath, update, nil)
}

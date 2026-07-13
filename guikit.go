package moderation

import (
	"net/http"

	"github.com/0TrustCloud/guikit"
)

// RequireModerator wraps a GUIKit handler with moderator authorization.
func RequireModerator(staff Staff, currentUser func(c *guikit.Context) string, next func(c *guikit.Context)) func(c *guikit.Context) {
	return func(c *guikit.Context) {
		user := currentUser(c)
		if !staff.IsModerator(user) {
			http.Error(c.W, "moderator access required", http.StatusForbidden)
			return
		}
		c.Data["IsModerator"] = true
		next(c)
	}
}
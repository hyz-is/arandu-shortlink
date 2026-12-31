package shortlink

import "github.com/arandu-io/framework/security"

// The actions of this package. No signed-in person holds one: the application
// decides under its own policy who may put a page on the air or take it off,
// and hands the Grant of the action to the Service.
const (
	// ActionIssue gives a target its short link.
	ActionIssue security.Action = "shortlink.issue"
	// ActionRetire ends a link for good.
	ActionRetire security.Action = "shortlink.retire"
	// ActionOpen reads the link of a target and opens one. A link is public, so
	// only the Service issues it, for Config.Tenant.
	ActionOpen security.Action = "shortlink.open"
)

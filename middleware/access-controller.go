package middleware

import "net/http"

type Permission string

const (
	// Public endpoints are available to everyone, including anonymous users.
	Public Permission = "__public__"
	// AuthOnly endpoints require a signed-in user.
	AuthOnly Permission = "__private__"
	// AdminOnly endpoints require an authenticated user that also passes the
	// authorized check.
	AdminOnly Permission = "__protected__"

	// Deprecated: use Public. Unauthenticated reads as "anonymous only" to
	// many developers, but it actually means "no access check".
	Unauthenticated = Public
	// Deprecated: use AuthOnly.
	Authenticated = AuthOnly
	// Deprecated: use AdminOnly.
	Authorized = AdminOnly
)

type AccessCheck func(r *http.Request) bool

var (
	AuthenticatedCheck AccessCheck = func(r *http.Request) bool { return false }
	AuthorizedCheck    AccessCheck = func(r *http.Request) bool { return false }
)

func AccessController(permission Permission, r *http.Request) bool {
	switch permission {
	case "", Public:
		return true
	case AuthOnly:
		return AuthenticatedCheck != nil && AuthenticatedCheck(r)
	case AdminOnly:
		return AuthenticatedCheck != nil && AuthorizedCheck != nil && AuthenticatedCheck(r) && AuthorizedCheck(r)
	default:
		return false
	}
}

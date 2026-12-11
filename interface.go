package constellation

import (
	"net/http"
	"sync"

	"github.com/RyannKim327/constellation/middleware"
)

type (
	HandlerWeb     func(r *Request) string
	HandlerApi     func(r *Request, w Response)
	MethodType     string
	PermissionType = middleware.Permission
	Request        http.Request
	Response       http.ResponseWriter
	APIResponse    map[string]any
)

type HandlerSetup struct {
	Web HandlerWeb
	Api HandlerApi
}

type ErrorPages struct {
	NotFound  HandlerWeb
	Forbidden HandlerWeb
}

const (
	GET    MethodType = "GET"
	POST   MethodType = "POST"
	PUT    MethodType = "PUT"
	PATCH  MethodType = "PATCH"
	DELETE MethodType = "DELETE"
)

const (
	// Public endpoints are available to everyone, including anonymous users.
	Public = middleware.Public
	// AuthOnly endpoints require a signed-in user.
	AuthOnly = middleware.AuthOnly
	// AdminOnly endpoints require an authenticated and authorized user.
	AdminOnly = middleware.AdminOnly

	// Deprecated: use Public.
	Unauthenticated = middleware.Unauthenticated
	// Deprecated: use AuthOnly.
	Authenticated = middleware.Authenticated
	// Deprecated: use AdminOnly.
	Authorized = middleware.Authorized
)

// RawHTML marks a string as trusted HTML that should be inserted without
// escaping. Only use it for markup you generated yourself. Untrusted data
// belongs in WebComponent.Text.
type RawHTML string

type WebComponent struct {
	Class      string
	Attributes map[string]string
	Children   []any
	Text       string
}

type Endpoint struct {
	Path       string
	Method     MethodType
	Handler    HandlerSetup
	Permission PermissionType
	Title      string
	Meta       []middleware.Metadata
}

var (
	stateMu sync.RWMutex

	Endpoints  []Endpoint
	errorPages ErrorPages
)

func SetErrorPages(pages ErrorPages) {
	stateMu.Lock()
	errorPages = pages
	stateMu.Unlock()
}

func snapshotErrorPages() ErrorPages {
	stateMu.RLock()
	defer stateMu.RUnlock()
	return errorPages
}

func snapshotEndpoints() []Endpoint {
	stateMu.RLock()
	defer stateMu.RUnlock()
	return append([]Endpoint(nil), Endpoints...)
}

func AddEndpoint(endpoint Endpoint) {
	if endpoint.Path == "" {
		endpoint.Path = "/"
	}

	if endpoint.Method == "" {
		endpoint.Method = GET
	}

	if endpoint.Permission == "" {
		endpoint.Permission = Public
	}

	stateMu.Lock()
	Endpoints = append(Endpoints, endpoint)
	stateMu.Unlock()
}

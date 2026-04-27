package middleware

import (
	"net/http"

	"github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
	zhttp "github.com/zitadel/zitadel-go/v3/pkg/http/middleware"
)

// AuthMiddleware adapts the Zitadel SDK's HTTP interceptor to go-zero's
// rest.Middleware signature: func(next http.HandlerFunc) http.HandlerFunc.
type AuthMiddleware struct {
	interceptor *zhttp.Interceptor[*oauth.IntrospectionContext]
}

// NewAuthMiddleware wraps a Zitadel SDK interceptor for use with go-zero.
func NewAuthMiddleware(interceptor *zhttp.Interceptor[*oauth.IntrospectionContext]) *AuthMiddleware {
	return &AuthMiddleware{interceptor: interceptor}
}

// Handle is the go-zero middleware function. It requires a valid Zitadel token.
func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	// The SDK's RequireAuthorization returns func(http.Handler) http.Handler.
	// We adapt it to go-zero's func(http.HandlerFunc) http.HandlerFunc.
	sdkMiddleware := m.interceptor.RequireAuthorization()
	wrapped := sdkMiddleware(next)

	return func(w http.ResponseWriter, r *http.Request) {
		wrapped.ServeHTTP(w, r)
	}
}

// HandleWithRole returns a go-zero middleware that requires a specific Zitadel project role.
func (m *AuthMiddleware) HandleWithRole(roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	opts := make([]authorization.CheckOption, len(roles))
	for i, role := range roles {
		opts[i] = authorization.WithRole(role)
	}
	sdkMiddleware := m.interceptor.RequireAuthorization(opts...)

	return func(next http.HandlerFunc) http.HandlerFunc {
		wrapped := sdkMiddleware(next)
		return func(w http.ResponseWriter, r *http.Request) {
			wrapped.ServeHTTP(w, r)
		}
	}
}

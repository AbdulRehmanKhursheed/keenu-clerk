package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

// Kind identifies which Clerk application a JWT was issued by.
const (
	KindAdmin      = "admin"
	KindMerchant   = "merchant"
	KindStorefront = "storefront"
)

// ClerkApp is one of the three Clerk applications that front Keenu.
type ClerkApp struct {
	Kind           string
	PublishableKey string
	SecretKey      string
	Issuer         string
}

// Identity is what the middleware attaches to the request context after a
// successful JWT verification.
type Identity struct {
	Kind      string // admin | merchant | storefront
	UserID    string // Clerk user id (sub)
	SessionID string // Clerk session id (sid)
	OrgID     string // active org (merchant only)
	OrgSlug   string
	OrgRole   string // e.g. org:admin, org:cashier

	// AdminRole is the custom role we stamp into public_metadata on
	// keenu-admin users and surface in the JWT via a session-token template
	// (claim name "role"). Values: "super_admin" | "admin". Empty on the
	// merchant/storefront apps.
	AdminRole string
}

type identityCtxKey struct{}

func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(identityCtxKey{}).(Identity)
	return id, ok
}

// IssuerFromPublishableKey decodes a Clerk publishable key into its frontend
// API URL, which doubles as the JWT issuer.
//
// A publishable key has the shape `pk_<env>_<base64("<domain>$")>`.
func IssuerFromPublishableKey(pk string) string {
	if pk == "" {
		return ""
	}
	parts := strings.SplitN(pk, "_", 3)
	if len(parts) != 3 {
		return ""
	}
	raw, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		// Some keys are padded-base64; try the standard decoder too.
		raw, err = base64.StdEncoding.DecodeString(parts[2])
		if err != nil {
			return ""
		}
	}
	domain := strings.TrimSuffix(string(raw), "$")
	if domain == "" {
		return ""
	}
	return "https://" + domain
}

// ClerkAuth returns a go-zero middleware that verifies any JWT issued by one
// of the three configured Clerk applications, attaches an Identity to the
// request context, and rejects anything else.
func ClerkAuth(apps ...ClerkApp) rest.Middleware {
	type resolver struct {
		kind string
		kf   jwt.Keyfunc
	}

	resolvers := make(map[string]resolver)
	for _, app := range apps {
		if app.Issuer == "" {
			logx.Infof("clerk: skipping %q — no issuer (publishable key unset?)", app.Kind)
			continue
		}
		jwks, err := keyfunc.Get(app.Issuer+"/.well-known/jwks.json", keyfunc.Options{
			RefreshErrorHandler: func(err error) {
				logx.Errorf("clerk: jwks refresh error (%s): %v", app.Kind, err)
			},
		})
		if err != nil {
			logx.Errorf("clerk: jwks init failed for %s (%s): %v", app.Kind, app.Issuer, err)
			continue
		}
		resolvers[app.Issuer] = resolver{kind: app.Kind, kf: jwks.Keyfunc}
		logx.Infof("clerk: armed %q issuer=%s", app.Kind, app.Issuer)
	}

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			raw, err := bearerToken(r)
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, err.Error())
				return
			}

			// Peek at the issuer without verifying the signature so we know
			// which JWKS to use.
			var unverified jwt.MapClaims
			if _, _, err := jwt.NewParser().ParseUnverified(raw, &unverified); err != nil {
				writeAuthError(w, http.StatusUnauthorized, "malformed token")
				return
			}
			iss, _ := unverified["iss"].(string)
			res, ok := resolvers[iss]
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "unknown issuer")
				return
			}

			token, err := jwt.Parse(raw, res.kf, jwt.WithIssuer(iss), jwt.WithValidMethods([]string{"RS256"}))
			if err != nil || !token.Valid {
				writeAuthError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			claims, _ := token.Claims.(jwt.MapClaims)
			identity := Identity{
				Kind:      res.kind,
				UserID:    str(claims, "sub"),
				SessionID: str(claims, "sid"),
				OrgID:     str(claims, "org_id"),
				OrgSlug:   str(claims, "org_slug"),
				OrgRole:   str(claims, "org_role"),
				AdminRole: str(claims, "role"),
			}

			ctx := context.WithValue(r.Context(), identityCtxKey{}, identity)
			next(w, r.WithContext(ctx))
		}
	}
}

// RequireKind rejects requests whose Identity.Kind is not in the allow list.
// Use this to fence off admin-only or merchant-only endpoints.
func RequireKind(kinds ...string) rest.Middleware {
	allowed := make(map[string]struct{}, len(kinds))
	for _, k := range kinds {
		allowed[k] = struct{}{}
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, ok := FromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "no identity")
				return
			}
			if _, allow := allowed[id.Kind]; !allow {
				writeAuthError(w, http.StatusForbidden, "forbidden for kind="+id.Kind)
				return
			}
			next(w, r)
		}
	}
}

// RequireAdminRole gates an endpoint to specific admin-tier roles
// (e.g. "super_admin"). Relies on the `role` claim being added to the JWT via
// Clerk's session-token customization on the keenu-admin app. If the claim
// is missing, access is denied — callers can seed new admins with
// `publicMetadata.role = "admin"` and Saad with `"super_admin"`.
func RequireAdminRole(roles ...string) rest.Middleware {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, ok := FromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "no identity")
				return
			}
			if id.Kind != KindAdmin {
				writeAuthError(w, http.StatusForbidden, "admin app required")
				return
			}
			if _, allow := allowed[id.AdminRole]; !allow {
				writeAuthError(w, http.StatusForbidden, "requires adminRole in "+joinKeys(allowed)+"; got "+id.AdminRole)
				return
			}
			next(w, r)
		}
	}
}

// RequireOrgRole gates an endpoint to specific Clerk organization roles
// (e.g. "org:admin"). Used on the merchant app to restrict staff-invite and
// similar privileged actions to owners.
func RequireOrgRole(orgRoles ...string) rest.Middleware {
	allowed := make(map[string]struct{}, len(orgRoles))
	for _, r := range orgRoles {
		allowed[r] = struct{}{}
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, ok := FromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "no identity")
				return
			}
			if id.OrgID == "" {
				writeAuthError(w, http.StatusForbidden, "no active organization")
				return
			}
			if _, allow := allowed[id.OrgRole]; !allow {
				writeAuthError(w, http.StatusForbidden, "requires orgRole in "+joinKeys(allowed)+"; got "+id.OrgRole)
				return
			}
			next(w, r)
		}
	}
}

func joinKeys(m map[string]struct{}) string {
	out := ""
	for k := range m {
		if out != "" {
			out += ","
		}
		out += k
	}
	return "[" + out + "]"
}

func bearerToken(r *http.Request) (string, error) {
	h := r.Header.Get("Authorization")
	if h == "" {
		// Fallback: Clerk's `__session` cookie (set on the same domain).
		if c, err := r.Cookie("__session"); err == nil && c.Value != "" {
			return c.Value, nil
		}
		return "", errors.New("missing bearer token")
	}
	if !strings.HasPrefix(h, "Bearer ") {
		return "", errors.New("invalid Authorization header")
	}
	return strings.TrimPrefix(h, "Bearer "), nil
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func str(m jwt.MapClaims, k string) string {
	v, _ := m[k].(string)
	return v
}

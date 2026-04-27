package identity

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
	"github.com/zitadel/zitadel-go/v3/pkg/client"
	management "github.com/zitadel/zitadel-go/v3/pkg/client/zitadel/management"
	zhttp "github.com/zitadel/zitadel-go/v3/pkg/http/middleware"
	"github.com/zitadel/zitadel-go/v3/pkg/zitadel"
	grpcmetadata "google.golang.org/grpc/metadata"

	"github.com/keenu-one/k-one/backend/internal/config"
)

// Instance holds the Zitadel SDK clients for a single instance.
type Instance struct {
	Domain              string
	ProjectID           string
	serviceAccountKeyPath string
	Authorizer          *authorization.Authorizer[*oauth.IntrospectionContext]
	Middleware          *zhttp.Interceptor[*oauth.IntrospectionContext]
	Client              *client.Client
}

// NewInstance creates authorization + management SDK clients for a Zitadel instance.
func NewInstance(ctx context.Context, cfg config.ZitadelConfig) (*Instance, error) {
	z := zitadel.New(cfg.Domain)

	// Authorization: validates incoming tokens via introspection
	// Uses the API application key (not service user key)
	authZ, err := authorization.New(ctx, z, oauth.DefaultAuthorization(cfg.ApiKeyPath))
	if err != nil {
		return nil, fmt.Errorf("init authorization for %s: %w", cfg.Domain, err)
	}

	// HTTP middleware wrapping the authorizer
	mw := zhttp.New(authZ)

	// Management API client (gRPC) — uses service user key
	authOption := client.DefaultServiceUserAuthentication(
		cfg.KeyPath,
		oidc.ScopeOpenID,
		client.ScopeZitadelAPI(),
	)
	mgmt, err := client.New(ctx, z, client.WithAuth(authOption))
	if err != nil {
		return nil, fmt.Errorf("init management client for %s: %w", cfg.Domain, err)
	}

	return &Instance{
		Domain:                cfg.Domain,
		ProjectID:             cfg.ProjectID,
		serviceAccountKeyPath: cfg.KeyPath,
		Authorizer:            authZ,
		Middleware:             mw,
		Client:                mgmt,
	}, nil
}

// ServiceAccountUserID reads the service account user ID from the key file.
func (i *Instance) ServiceAccountUserID() string {
	data, err := os.ReadFile(i.serviceAccountKeyPath)
	if err != nil {
		return ""
	}
	var key struct {
		UserID string `json:"userId"`
	}
	if err := json.Unmarshal(data, &key); err != nil {
		return ""
	}
	return key.UserID
}

// AuthContext extracts the authorization context from an HTTP request context.
func AuthContext(ctx context.Context) *oauth.IntrospectionContext {
	return authorization.Context[*oauth.IntrospectionContext](ctx)
}

// UserRole extracts the first role name from the introspection context's role claims.
func UserRole(authCtx *oauth.IntrospectionContext) string {
	roles, ok := authCtx.Claims["urn:zitadel:iam:org:project:roles"].(map[string]any)
	if !ok {
		return ""
	}
	for role := range roles {
		return role
	}
	return ""
}

// UserPermissions extracts the permissions claim injected by the Zitadel Action.
// Falls back to empty if no Action is configured.
func UserPermissions(authCtx *oauth.IntrospectionContext) []string {
	perms, ok := authCtx.Claims["permissions"].([]any)
	if !ok {
		return nil
	}
	result := make([]string, 0, len(perms))
	for _, p := range perms {
		if s, ok := p.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

// ResolvePermissions reads role permissions from Zitadel org metadata server-side.
// This replaces the Action-based approach when Actions don't inject claims.
func ResolvePermissions(ctx context.Context, inst *Instance, orgID, role string) []string {
	if role == "" || orgID == "" {
		return nil
	}

	mdCtx := grpcmetadata.AppendToOutgoingContext(ctx, "x-zitadel-orgid", orgID)
	metaResp, err := inst.Client.ManagementService().ListOrgMetadata(mdCtx, &management.ListOrgMetadataRequest{})
	if err != nil {
		return nil
	}

	key := "role_perms_" + role
	for _, m := range metaResp.Result {
		if m.Key == key {
			var perms []string
			if err := json.Unmarshal(m.Value, &perms); err == nil {
				return perms
			}
		}
	}
	return nil
}

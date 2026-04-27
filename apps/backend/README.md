# keenu backend (go-zero)

Single go-zero API that serves the three Keenu frontends. Verifies JWTs issued
by any of the three Clerk applications (`admin`, `merchant`, `storefront`) and
attaches an `Identity{Kind, UserID, OrgID, OrgRole, …}` to each request.

## Run

```bash
cp .env.example .env       # fill in Clerk keys
go mod tidy
go run .
```

Listens on `:8888` by default.

## Routes

| Path          | Auth         | Allowed kinds             |
|---------------|--------------|---------------------------|
| GET /health   | public       | —                         |
| GET /api/whoami | Clerk JWT  | admin, merchant, storefront |

## Adding a kind-scoped route

```go
server.AddRoutes(
    rest.WithMiddlewares(
        []rest.Middleware{clerkAuth, auth.RequireKind(auth.KindAdmin)},
        rest.Route{Method: http.MethodPost, Path: "/api/admin/merchants", Handler: handler.CreateMerchant()},
    ),
)
```

## How issuer routing works

At startup, we:
1. Decode each Clerk publishable key → frontend API domain → JWT issuer.
2. Fetch JWKS from `<issuer>/.well-known/jwks.json` (auto-refreshed).
3. Build a map `issuer → (kind, keyfunc)`.

On each request, we peek at the incoming token's `iss` claim, look up the
matching keyfunc, verify, and tag the request with the resolved `kind`. That
means a single middleware handles all three apps without per-route branching.

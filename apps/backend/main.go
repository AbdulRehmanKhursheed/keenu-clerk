package main

import (
	"flag"
	"fmt"
	"net/http"

	"github.com/bazaartech/keenu-identity/backend/internal/auth"
	"github.com/bazaartech/keenu-identity/backend/internal/config"
	"github.com/bazaartech/keenu-identity/backend/internal/handler"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/keenu.yaml", "config file")

func main() {
	flag.Parse()
	cfg := config.Load(*configFile)

	server := rest.MustNewServer(cfg.RestConf, rest.WithCors(cfg.AllowedOrigins...))
	defer server.Stop()

	// Public routes (no auth).
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/health", Handler: handler.Health()})

	clerkAuth := auth.ClerkAuth(cfg.Clerk.Admin, cfg.Clerk.Merchant, cfg.Clerk.Storefront)

	// Authenticated routes — any of the three Clerk apps works.
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{clerkAuth},
			rest.Route{Method: http.MethodGet, Path: "/api/whoami", Handler: handler.Whoami()},
		),
	)

	// Admin-only routes (any keenu-admin user).
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{clerkAuth, auth.RequireKind(auth.KindAdmin)},
			rest.Route{Method: http.MethodPost, Path: "/api/admin/merchants", Handler: handler.CreateMerchant(cfg.Clerk.Merchant, cfg.AppURLs.Merchant)},
			rest.Route{Method: http.MethodGet, Path: "/api/admin/merchants", Handler: handler.ListMerchants(cfg.Clerk.Merchant)},
		),
	)

	// Super-admin routes — only Saad's tier can create other admins.
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{clerkAuth, auth.RequireAdminRole("super_admin")},
			rest.Route{Method: http.MethodPost, Path: "/api/admin/admins", Handler: handler.CreateAdmin(cfg.Clerk.Admin, cfg.AppURLs.Admin)},
			rest.Route{Method: http.MethodGet, Path: "/api/admin/admins", Handler: handler.ListAdmins(cfg.Clerk.Admin)},
		),
	)

	// Merchant-owner routes — only org:admin within the merchant app can
	// invite and manage staff.
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{clerkAuth, auth.RequireKind(auth.KindMerchant), auth.RequireOrgRole("org:admin")},
			rest.Route{Method: http.MethodPost, Path: "/api/merchant/staff", Handler: handler.InviteStaff(cfg.Clerk.Merchant)},
			rest.Route{Method: http.MethodGet, Path: "/api/merchant/staff", Handler: handler.ListStaff(cfg.Clerk.Merchant)},
		),
	)

	logx.Infof("keenu backend listening on %s:%d", cfg.Host, cfg.Port)
	fmt.Printf("→ http://%s:%d/health\n", cfg.Host, cfg.Port)
	server.Start()
}

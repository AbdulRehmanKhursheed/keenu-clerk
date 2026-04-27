package config

import (
	"os"
	"strings"

	"github.com/bazaartech/keenu-identity/backend/internal/auth"
	"github.com/joho/godotenv"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf

	Clerk          ClerkConfig `json:",optional"`
	AllowedOrigins []string    `json:",optional"`

	// AppURLs are the browser-facing base URLs where each Next.js app is
	// reachable. Used to construct in-app sign-in-ticket URLs so Clerk's
	// hosted accounts.dev redirect is bypassed — the Clerk Next.js SDK
	// consumes __clerk_ticket directly on the app's own /sign-in page.
	AppURLs AppURLs `json:",optional"`
}

type AppURLs struct {
	Admin      string
	Merchant   string
	Storefront string
}

type ClerkConfig struct {
	Admin      auth.ClerkApp `json:",optional"`
	Merchant   auth.ClerkApp `json:",optional"`
	Storefront auth.ClerkApp `json:",optional"`
}

func Load(path string) *Config {
	_ = godotenv.Load()

	var c Config
	conf.MustLoad(path, &c)

	c.Clerk.Admin = loadClerkApp("ADMIN", auth.KindAdmin)
	c.Clerk.Merchant = loadClerkApp("MERCHANT", auth.KindMerchant)
	c.Clerk.Storefront = loadClerkApp("STOREFRONT", auth.KindStorefront)

	c.AppURLs.Admin = envOr("ADMIN_WEB_URL", "http://localhost:3001")
	c.AppURLs.Merchant = envOr("MERCHANT_WEB_URL", "http://localhost:3002")
	c.AppURLs.Storefront = envOr("STOREFRONT_WEB_URL", "http://localhost:3003")

	if origins := os.Getenv("ALLOWED_ORIGINS"); origins != "" {
		for _, o := range strings.Split(origins, ",") {
			c.AllowedOrigins = append(c.AllowedOrigins, strings.TrimSpace(o))
		}
	}
	if len(c.AllowedOrigins) == 0 {
		c.AllowedOrigins = []string{
			"http://localhost:3001",
			"http://localhost:3002",
			"http://localhost:3003",
		}
	}

	return &c
}

func loadClerkApp(prefix, kind string) auth.ClerkApp {
	pk := os.Getenv("CLERK_" + prefix + "_PUBLISHABLE_KEY")
	sk := os.Getenv("CLERK_" + prefix + "_SECRET_KEY")
	return auth.ClerkApp{
		Kind:           kind,
		PublishableKey: pk,
		SecretKey:      sk,
		Issuer:         auth.IssuerFromPublishableKey(pk),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

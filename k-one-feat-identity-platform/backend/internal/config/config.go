package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf

	DataSource string

	ZitadelMerchant ZitadelConfig
	ZitadelConsumer ZitadelConfig
}

type ZitadelConfig struct {
	Domain         string
	Port           int    `json:",default=443"`
	KeyPath        string // Service user key — for Management API
	ApiKeyPath     string // API application key — for token introspection
	ProjectID      string
	AppClientID    string
}

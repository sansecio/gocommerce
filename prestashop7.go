package gocommerce

import (
	"context"
	"path/filepath"
	"strconv"

	"github.com/sansecio/gocommerce/phpcfg"
)

type Prestashop7 struct {
	basePlatform
}

func (p *Prestashop7) ParseConfig(cfgPath string) (*StoreConfig, error) {
	cm, err := phpcfg.ParsePath(cfgPath)
	if err != nil {
		return nil, err
	}

	port := 3306
	if dbPort := cm["root.parameters.database_port"]; dbPort != "" {
		if pi, err := strconv.Atoi(dbPort); err == nil {
			port = pi
		}
	}

	return &StoreConfig{
		DB: &DBConfig{
			Host:   cm["root.parameters.database_host"],
			User:   cm["root.parameters.database_user"],
			Pass:   cm["root.parameters.database_password"],
			Name:   cm["root.parameters.database_name"],
			Prefix: cm["root.parameters.database_prefix"],
			Port:   port,
		},
	}, nil
}

func (p *Prestashop7) BaseURLs(ctx context.Context, docroot string) ([]string, error) {
	return prestashopBaseURLs(ctx, p.storeConfig(docroot))
}

func (p *Prestashop7) Version(ctx context.Context, docroot string) (string, error) {
	return prestashopVersion(ctx, p.storeConfig(docroot))
}

func (p *Prestashop7) storeConfig(docroot string) func() (*StoreConfig, error) {
	return func() (*StoreConfig, error) {
		return p.ParseConfig(filepath.Join(docroot, p.ConfigPath()))
	}
}
